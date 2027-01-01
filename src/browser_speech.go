package main

import (
	"regexp"
	"strings"
)

// Spoken Microsoft Edge is often split into Vietnamese syllables. Require
// the whole product name in BOTH decodes. Never infer Edge from "X" alone.
var spokenMicrosoftEdge = regexp.MustCompile(`^(?:microsoft|mai (?:co|cua) ro{1,2} ?s(?:o|a)p) (?:edge|et|ech|x)$`)

func speechObject(s string) string {
	if spokenMicrosoftEdge.MatchString(folded(s)) {
		return "microsoft edge"
	}
	return s
}

// Only try a second decode for a short, isolated browser-shaped utterance.
// Never apply phonetic substitutions to typed messages, prose, or partial
// command strings. In particular, "quét" alone never means "web".
func refineBrowserSpeech(text string, retry func() (string, error)) string {
	if q, ok := parseQuick(text); ok && closeBrowserIntent(q) {
		return text
	}
	if strings.ContainsAny(text, "\r\n\x00") {
		return text
	}
	parts := func(s string) (string, string) {
		value := strings.TrimRight(strings.ToLower(strings.TrimSpace(s)), ".!?… ")
		verb, rest, _ := strings.Cut(value, " ")
		return verb, speechObject(strings.TrimSpace(rest))
	}
	action, object := parts(text)
	var verb string
	switch action {
	case "đóng", "đống", "đông", "dong":
		verb = "Đóng"
	case "tắc":
		if object != "hẳng trình yệt" && object != "hẳn trình duyệt" {
			return text
		}
		verb = "Tắt"
	case "tắt", "tát", "tat":
		verb = "Tắt"
	default:
		return text
	}
	var target string
	switch object {
	case "quét", "web", "uép", "web site":
		target = "web"
	case "trang web", "trang quét":
		target = "trang web"
	case "táp", "tab":
		target = "tab"
	case "táp vừa mở", "tab vừa mở":
		target = "tab vừa mở"
	case "cơ rồn", "cờ rồn", "cờ rôm", "cờ rung", "crôm", "chrome":
		target = "Chrome"
	case "edge", "microsoft edge":
		target = "Edge"
	case "trình yệt", "trình duyệt":
		target = "trình duyệt"
	case "hẳng trình yệt", "hẵng trình yệt", "hẳn trình yệt", "hẵng trình duyệt", "hẳn trình duyệt":
		target = "hẳn trình duyệt"
	default:
		return text
	}
	next, err := retry()
	if err != nil || strings.ContainsAny(next, "\r\n\x00") {
		return text
	}
	action2, obj2 := parts(next)
	if folded(action2) != folded(verb) {
		return text
	}
	if target == "tab vừa mở" && obj2 == "táp vừa mở" {
		obj2 = "tab vừa mở"
	}
	if target == "Chrome" {
		switch obj2 {
		case "cơ rồn", "cờ rồn", "cờ rôm", "cờ rung", "crôm", "google chrome":
			obj2 = "chrome"
		}
	}
	if target == "Edge" && obj2 == "microsoft edge" {
		obj2 = "edge"
	}
	if folded(obj2) != folded(target) {
		return text
	}
	return verb + " " + target + "."
}
