package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func checkHTTP(a *app, path, body string) *httptest.ResponseRecorder {
	method := "POST"
	if body == "" {
		method = "GET"
	}
	req := httptest.NewRequest(method, base+path, strings.NewReader(body))
	req.Header.Set("Origin", base)
	req.Header.Set("Content-Type", "application/json")
	out := httptest.NewRecorder()
	a.ServeHTTP(out, req)
	return out
}
func TestProbeVRAM(t *testing.T) {
	sampler := newCardSampler()
	before := parseVRAM("0, NVIDIA GeForce RTX 3060, 512, 12288\r\n1, NVIDIA GeForce GTX, 0, 4096\r\n")
	if len(before) != 2 {
		t.Fatal("two cards expected")
	}
	for _, reading := range before {
		sampler.add(reading, "before")
	}
	for _, reading := range parseVRAM("0, NVIDIA GeForce RTX 3060, 6211, 12288\n1, NVIDIA GeForce GTX, N/A, 4096\n2, other, 10000, 9000\n3, -, -1, 20\nwrong\n") {
		sampler.add(reading, "loaded")
	}
	for _, reading := range parseVRAM("0, NVIDIA GeForce RTX 3060, 6555, 12288\n0, NVIDIA GeForce RTX 3060, 6400, 12288\n0, new card, 9000, 12288\n") {
		sampler.add(reading, "running")
	}
	cards := sampler.summary()
	if len(cards) != 2 || *cards[0].BeforeMiB != 512 || *cards[0].LoadedMiB != 6211 || *cards[0].SampleMaxMiB != 6555 || cards[0].Samples != 3 || *cards[1].BeforeMiB != 0 || cards[1].LoadedMiB != nil || cards[1].SampleMaxMiB != nil {
		t.Fatal(cards)
	}
}

func TestProbeInference(t *testing.T) {
	for _, c := range []struct {
		name, data     string
		code, expected int
		rate           float64
	}{
		{"valid", "@choices@:[{@message@:{@content@:@Chào bạn@}}],@usage@:{@completion_tokens@:55},@timings@:{@predicted_per_second@:24.756}", 200, 55, 24.76},
		{"no-timings", "@choices@:[{@message@:{@content@:@Chào@}}],@usage@:{@completion_tokens@:12}", 200, 12, 0},
		{"no-usage", "@choices@:[{@message@:{@content@:@Chào@}}],@timings@:{@predicted_n@:13,@predicted_per_second@:22}", 200, 13, 22},
		{"empty", "@choices@:[{@message@:{@content@:@ @}}],@usage@:{@completion_tokens@:6}", 200, 0, 0},
		{"no-count", "@choices@:[{@message@:{@content@:@Chào@}}]", 200, 0, 0},
		{"bad-json", "not JSON", 200, 0, 0},
		{"unavailable", "", 503, 0, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				input, _ := io.ReadAll(r.Body)
				if r.Method != "POST" || r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-only" || string(input) != probeBody || !json.Valid(input) {
					t.Error("wrong request")
				}
				w.WriteHeader(c.code)
				io.WriteString(w, "{"+strings.ReplaceAll(c.data, "@", "\"")+"}")
			}))
			defer srv.Close()
			row := modelCheck{}
			err := measure(context.Background(), &engine{url: srv.URL, key: "test-only"}, &row)
			if (err != nil) != (c.expected == 0) || row.CompletionTokens != c.expected || row.GenerationTPS != c.rate || (c.expected > 0 && row.EndToEndTPS <= 0) {
				t.Fatalf("%+v err=%v", row, err)
			}
			data, _ := json.Marshal(row)
			if strings.Contains(string(data), "Chào") || strings.Contains(string(data), "test-only") {
				t.Fatal("private content in report")
			}
		})
	}
}
func TestProbeLocalFiles(t *testing.T) {
	testDir(t)
	data := []byte("local")
	f := asset{Name: "demo.gguf", Size: int64(len(data)), Sha: fmt.Sprintf("%x", sha256.Sum256(data))}
	m := model{Files: []asset{f}}
	verify := func() error { return localOnly(context.Background(), m, func(string, float64) {}) }
	if verify() == nil {
		t.Fatal("missing accepted")
	}
	if err := os.WriteFile(f.path()+".part", data, 0600); err != nil {
		t.Fatal(err)
	}
	if verify() == nil {
		t.Fatal("partial accepted")
	}
	if err := os.WriteFile(f.path(), []byte("other"), 0600); err != nil {
		t.Fatal(err)
	}
	if verify() == nil {
		t.Fatal("bad checksum accepted")
	}
	if err := os.WriteFile(f.path(), data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := verify(); err != nil {
		t.Fatal(err)
	}
	if size(f.path()+".part") != f.Size {
		t.Fatal("altered partial")
	}
}
func TestProbeMissing(t *testing.T) {
	testDir(t)
	a := &app{}
	if checkHTTP(a, "/api/check", "{\"ID\":\"nova\"}").Code != 400 {
		t.Fatal("unexpected model")
	}
	if checkHTTP(a, "/api/check", "{\"ID\":\"both\"}").Code != 200 {
		t.Fatal("start failed")
	}
	select {
	case <-a.probe.done:
	case <-time.After(2 * time.Second):
		t.Fatal("missing triggered download")
	}
	report := a.probe.snapshot()
	if report.Phase != "partial" || len(report.Rows) != 2 || report.Rows[0].ID != "mini" || report.Rows[1].ID != "pro" {
		t.Fatal(report)
	}
	for _, row := range report.Rows {
		if row.Phase != "missing" || row.Problem == "" {
			t.Fatal(row)
		}
	}
	files, _ := os.ReadDir(filepath.Join(root, "models"))
	if len(files) != 0 {
		t.Fatal("check wrote files")
	}
}
func TestProbeIsolation(t *testing.T) {
	testDir(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	request := "{\"ID\":\"mini\"}"
	a := &app{cancel: cancel}
	if checkHTTP(a, "/api/check", request).Code != 409 {
		t.Fatal("interrupted user model")
	}
	a.cancel = nil
	job := &probeJob{done: make(chan struct{}), cancel: cancel, report: probeReport{RunID: "test", Phase: "running", Rows: []modelCheck{{Phase: "queued"}, {Phase: "queued"}}}}
	a.probe = job
	entered := make(chan struct{})
	go a.checkSequence(ctx, job, checkPlan("both"), func(ctx context.Context, m model, update func(modelCheck, string)) modelCheck {
		current := modelCheck{ID: m.ID, Phase: "measuring"}
		update(current, "measuring")
		close(entered)
		<-ctx.Done()
		return current
	})
	<-entered
	if checkHTTP(a, "/api/start", request).Code != 409 || checkHTTP(a, "/api/check", request).Code != 409 {
		t.Fatal("competing model in probe")
	}
	if checkHTTP(a, "/api/check/cancel", "{\"RunID\":\"old\"}").Code != 409 {
		t.Fatal("stale cancel")
	}
	if checkHTTP(a, "/api/stop", "{}").Code != 409 {
		t.Fatal("stale stop interrupted a check")
	}
	if checkHTTP(a, "/api/status", "").Code != 200 {
		t.Fatal("status")
	}
	saved := job.snapshot()
	if checkHTTP(a, "/api/check/cancel", "{\"RunID\":\"test\"}").Code != 200 {
		t.Fatal("cancel failed")
	}
	select {
	case <-job.done:
	case <-time.After(time.Second):
		t.Fatal("didn't release")
	}
	r := job.snapshot()
	if saved.Rows[0].Phase != "measuring" || r.Phase != "cancelled" || r.Rows[1].Phase != "cancelled" || r.Rows[0].Phase != "cancelled" || a.checking() {
		t.Fatal(r)
	}
}
func TestProbeReal(t *testing.T) {
	dir := os.Getenv("CHATAI_CHECK_ROOT")
	if dir == "" {
		t.Skip("opt-in only")
	}
	if !filepath.IsAbs(dir) {
		t.Fatal("provide an absolute local directory")
	}
	saved := root
	root = dir
	defer func() { root = saved }()
	a := &app{}
	defer a.stop()
	if resp := checkHTTP(a, "/api/check", "{\"ID\":\"both\"}"); resp.Code != 200 {
		t.Fatal(resp.Body.String())
	}
	progress := time.NewTicker(time.Second)
	defer progress.Stop()
	previous := ""
	for {
		select {
		case <-progress.C:
			var now struct{ Check probeReport }
			if err := json.Unmarshal(checkHTTP(a, "/api/status", "").Body.Bytes(), &now); err != nil {
				t.Fatal(err)
			}
			if now.Check.Message != previous {
				previous = now.Check.Message
				t.Log(previous)
			}
		case <-a.probe.done:
			r := a.probe.snapshot()
			r.RunID = ""
			data, _ := json.Marshal(r)
			t.Logf("RESULT %s", data)
			if r.Phase != "complete" || len(r.Rows) != 2 || r.Rows[0].ID != "mini" || r.Rows[1].ID != "pro" {
				t.Fatal("incomplete run")
			}
			for _, row := range r.Rows {
				if row.Phase != "ok" || row.Device == "" || !row.Released || row.EndToEndTPS <= 0 || row.CompletionTokens <= 0 || row.RequestMS <= 0 || row.ReadyMS <= 0 {
					t.Fatal(row)
				}
			}
			return
		}
	}
}
