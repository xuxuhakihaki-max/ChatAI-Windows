package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

//go:embed tts.json
var ttsFiles []byte

//go:embed tts_reader.py
var speechScript string

// No browser-provided file paths, voices, URLs or Python arguments. Each
// utterance has a separate short-lived process, stopped on disconnect.
var speechSlot = make(chan struct{}, 1)
var unavailable = errors.New("speech unavailable")

func verifySpeech(ctx context.Context, dir string) error {
	var files map[string]string
	if json.Unmarshal(ttsFiles, &files) != nil || files["python.exe"] == "" || files["python313._pth"] == "" {
		return unavailable
	}
	buf := make([]byte, 64*1024)
	h := sha256.New()
	for name, digest := range files {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		f, err := os.Open(filepath.Join(dir, filepath.FromSlash(name)))
		if err != nil {
			return unavailable
		}
		h.Reset()
		_, err = io.CopyBuffer(h, f, buf)
		f.Close()
		if err != nil || hex.EncodeToString(h.Sum(nil)) != digest {
			return unavailable
		}
	}
	return nil
}

func edgeAudio(ctx context.Context, text string) ([]byte, error) {
	dir := filepath.Join(root, "engine", "tts")
	if err := verifySpeech(ctx, dir); err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "python.exe"), "-I", "-B", "-c", speechScript)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(text)
	options(cmd)
	var b bytes.Buffer
	cmd.Stdout = &b
	err := cmd.Run()
	if err != nil {
		return nil, unavailable
	}
	return b.Bytes(), nil
}
func serveSpeech(w http.ResponseWriter, r *http.Request, read func(context.Context, string) ([]byte, error)) {
	var in struct{ Text string }
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	if d.Decode(&in) != nil || d.Decode(&struct{}{}) != io.EOF || strings.TrimSpace(in.Text) == "" || utf8.RuneCountInString(in.Text) > 480 || strings.IndexFunc(in.Text, unicode.IsControl) >= 0 {
		http.Error(w, "Phụ đề không hợp lệ.", 400)
		return
	}
	// Do not upload typical sensitive strings. The UI uses its offline voice.
	if privateText.MatchString(in.Text) {
		w.WriteHeader(204)
		return
	}
	select {
	case speechSlot <- struct{}{}:
		defer func() { <-speechSlot }()
	default:
		w.WriteHeader(204)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	if ctx.Err() != nil {
		return
	}
	data, err := read(ctx, in.Text)
	if err != nil || ctx.Err() != nil || len(data) < 128 || len(data) > 2<<20 || !(bytes.HasPrefix(data, []byte("ID3")) || data[0] == 0xff && data[1]&0xe0 == 0xe0) {
		w.WriteHeader(204)
		return
	}
	w.Header().Set("Content-Type", "audio/mpeg")
	w.Write(data)
}
