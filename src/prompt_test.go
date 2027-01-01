package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func promptBody(turns []contextTurn) []byte {
	b, _ := json.Marshal(map[string]any{"messages": turns, "model": "chatai", "stream": true, "max_tokens": 1400, "temperature": 0.38, "chat_template_kwargs": map[string]any{"enable_thinking": false}})
	return b
}
func denseInput() []contextTurn {
	return []contextTurn{
		{"system", "Thiết lập mẫu."},
		{"user", "Mã nhóm đỏ là HA-415."}, {"assistant", "Đã ghi nhận."},
		{"user", strings.Repeat("1234567890", 600)}, {"assistant", strings.Repeat("1234567890", 800)},
		{"user", "Mã của nhóm đỏ là gì?"},
	}
}
func TestContextBudget(t *testing.T) {
	start := denseInput()
	start = append(start, contextTurn{"assistant", "Nội dung bản nháp"}, contextTurn{"user", "Kiểm tra câu trả lời vừa tạo."})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer local" || r.Method != "POST" {
			t.Error("unauthorized probe")
		}
		if r.URL.Path == "/apply-template" {
			var in struct{ Messages []contextTurn }
			json.NewDecoder(r.Body).Decode(&in)
			var b strings.Builder
			for _, v := range in.Messages {
				b.WriteString(v.Content)
			}
			json.NewEncoder(w).Encode(map[string]string{"prompt": b.String()})
		} else if r.URL.Path == "/tokenize" {
			var in struct{ Content string }
			json.NewDecoder(r.Body).Decode(&in)
			json.NewEncoder(w).Encode(map[string][]int{"tokens": make([]int, len(in.Content))})
		} else {
			t.Error("unknown probe")
		}
	}))
	defer srv.Close()
	eng := &engine{url: srv.URL, key: "local"}
	body := promptBody(start)
	got := eng.fitHistory(t.Context(), body, "2")
	var result struct {
		Messages    []contextTurn
		Stream      bool
		Model       string
		Temperature float64
	}
	if json.Unmarshal(got, &result) != nil || !result.Stream || result.Model != "chatai" || result.Temperature != 0.38 || len(result.Messages) != len(start) {
		t.Fatal("body options lost")
	}
	for i, v := range start {
		if i == 3 || i == 4 {
			if len(result.Messages[i].Content) >= len(v.Content) || !strings.HasSuffix(result.Messages[i].Content, "7890") {
				t.Fatal("bad excerpt")
			}
		} else if result.Messages[i] != v {
			t.Fatal("important message changed", i)
		}
	}
	if !bytes.Equal(body, promptBody(start)) {
		t.Fatal("mutated caller's buffer")
	}
}
func TestContextIsolation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Unexpected local inference RPC")
		http.Error(w, "unexpected", 500)
	}))
	defer srv.Close()
	eng := &engine{url: srv.URL}
	b := promptBody(denseInput())
	for _, header := range []string{"", "0", "-1", "12", "3", "text"} {
		if !bytes.Equal(b, eng.fitHistory(t.Context(), b, header)) {
			t.Fatal(header)
		}
	}
	if b := promptBody(denseInput()[:3]); !bytes.Equal(b, eng.fitHistory(t.Context(), b, "1")) {
		t.Fatal("short changed")
	}
	var obj map[string]any
	json.Unmarshal(b, &obj)
	data := obj["messages"].([]any)
	data[3].(map[string]any)["content"] = []string{strings.Repeat("123", 6000)}
	b, _ = json.Marshal(obj)
	if !bytes.Equal(b, eng.fitHistory(t.Context(), b, "2")) {
		t.Fatal("multimodal changed")
	}
}
func TestCounterUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "invalid") }))
	defer srv.Close()
	eng := &engine{url: srv.URL}
	b := promptBody(denseInput())
	if !bytes.Equal(b, eng.fitHistory(t.Context(), b, "2")) {
		t.Fatal("counter failure changed prompt")
	}
}
func TestRealTokenizerOptIn(t *testing.T) {
	dir := os.Getenv("CHATAI_REAL_TOKENIZER_DIR")
	if !filepath.IsAbs(dir) {
		t.Skip("optional local Mini tokenizer")
	}
	old := root
	root = dir
	defer func() { root = old }()
	m := checkPlan("mini")[0]
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	if err := localOnly(ctx, m, func(string, float64) {}); err != nil {
		t.Fatal(err)
	}
	e, err := launch(ctx, m, "")
	if err != nil {
		t.Fatal(err)
	}
	defer e.stop()
	args := json.RawMessage("{\"enable_thinking\":false}")
	for _, dense := range []bool{true, false} {
		input := denseInput()
		if !dense {
			input[3].Content = strings.Repeat("Em muốn ôn kiến thức về vòng lặp. ", 160)
			input[4].Content = strings.Repeat("Dùng danh sách trong ví dụ này. ", 210)
		}
		before := e.promptTokens(ctx, input, args)
		start := time.Now()
		body := e.fitHistory(ctx, promptBody(input), "2")
		elapsed := time.Since(start)
		var result struct{ Messages []contextTurn }
		if json.Unmarshal(body, &result) != nil {
			t.Fatal("JSON")
		}
		after := e.promptTokens(ctx, result.Messages, args)
		t.Logf("dense=%v tokens %d -> %d, fit time %v", dense, before, after, elapsed)
		if before <= 0 || after <= 0 || after > contextTokens-1400-128 ||
			(dense && before < contextTokens) || (!dense && !reflect.DeepEqual(input, result.Messages)) ||
			len(result.Messages) != len(input) || input[5] != result.Messages[5] || input[1] != result.Messages[1] {
			t.Fatal("context guard failed")
		}
	}
}
