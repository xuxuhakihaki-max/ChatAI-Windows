package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"
	"unicode/utf8"
)

const contextTokens = 12288

// Only text history explicitly marked by the chat composer is adjustable.
// Both the system prompt and all turns from the current question onwards
// (including the second review pass) must survive byte-for-byte in content.
type contextTurn struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (e *engine) promptRPC(ctx context.Context, path string, in, out any) bool {
	b, err := json.Marshal(in)
	if err != nil {
		return false
	}
	req, err := http.NewRequestWithContext(ctx, "POST", e.url+path, bytes.NewReader(b))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.key)
	res, err := local.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == 200 && json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(out) == nil
}

func (e *engine) promptTokens(ctx context.Context, messages []contextTurn, kwargs json.RawMessage) int {
	in := map[string]any{"messages": messages}
	if len(kwargs) > 0 {
		in["chat_template_kwargs"] = kwargs
	}
	var rendered struct{ Prompt string }
	if !e.promptRPC(ctx, "/apply-template", in, &rendered) || rendered.Prompt == "" {
		return 0
	}
	var enc struct{ Tokens []int }
	if !e.promptRPC(ctx, "/tokenize", map[string]any{"content": rendered.Prompt, "add_special": true, "parse_special": true}, &enc) {
		return 0
	}
	return len(enc.Tokens)
}

func shorten(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	head := limit * 3 / 5
	return string(runes[:head]) + " … " + string(runes[len(runes)-limit+head+3:])
}

// For ordinary short prompts do zero extra work. Only ask the local, private
// engine for exact token counts when text could be close to the window.
// Existing OpenAI-compatible clients, files and online search never opt in.
func (e *engine) fitHistory(parent context.Context, body []byte, header string) []byte {
	if header == "" || len(body) < 9600 || len(body) > 256<<10 {
		return body
	}
	pairs, err := strconv.Atoi(header)
	if err != nil || pairs < 1 || pairs > 11 {
		return body
	}
	var envelope map[string]json.RawMessage
	var turns []contextTurn
	var output int
	if json.Unmarshal(body, &envelope) != nil || json.Unmarshal(envelope["messages"], &turns) != nil ||
		json.Unmarshal(envelope["max_tokens"], &output) != nil || output < 1 || output > 2048 {
		return body
	}
	question := pairs*2 + 1
	if (len(turns) != question+1 && len(turns) != question+3) || turns[0].Role != "system" {
		return body
	}
	// Avoid rewriting anything except the app's basic role/content format.
	var fields []map[string]json.RawMessage
	if json.Unmarshal(envelope["messages"], &fields) != nil {
		return body
	}
	for i, t := range turns {
		if len(fields[i]) != 2 || fields[i]["content"] == nil || fields[i]["role"] == nil {
			return body
		}
		if i > 0 && ((i%2 == 1 && t.Role != "user") || (i%2 == 0 && t.Role != "assistant")) {
			return body
		}
	}
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	budget := contextTokens - output - 128
	before := e.promptTokens(ctx, turns, envelope["chat_template_kwargs"])
	if before <= budget {
		return body
	}
	// Recount after each reduction. Short messages, IDs and facts survive
	// unchanged. These are local copies, never written back to IndexedDB.
	original := append([]contextTurn(nil), turns...)
	// Prefer a proportional reduction before imposing a tighter bound.
	// A numeric block may need only a small trim, even when it dominates
	// the window. Measure exact tokens after each attempt.
	for _, limit := range []int{0, 1400, 420, 96} {
		if parent.Err() != nil {
			return body
		}
		changed := false
		for i := 1; i < question; i++ {
			capChars := limit
			if capChars == 0 {
				size := utf8.RuneCountInString(original[i].Content)
				capChars = max(200, size*(budget-400)/before)
			} else {
				capChars = min(capChars, utf8.RuneCountInString(turns[i].Content))
			}
			text := shorten(original[i].Content, capChars)
			if text != turns[i].Content {
				changed = true
				turns[i].Content = text
			}
		}
		if !changed {
			continue
		}
		if n := e.promptTokens(ctx, turns, envelope["chat_template_kwargs"]); n > 0 && n <= budget {
			break
		}
	}
	encoded, err := json.Marshal(turns)
	if err != nil {
		return body
	}
	envelope["messages"] = encoded
	fitted, err := json.Marshal(envelope)
	if err != nil {
		return body
	}
	return fitted
}
