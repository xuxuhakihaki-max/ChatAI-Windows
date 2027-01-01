package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDevicePriority(t *testing.T) {
	const text = "Available devices:\r\n Vulkan0: Intel UHD (4096 MiB)\r\n Vulkan1: NVIDIA GeForce RTX 3060 (12288 MiB, 11000 MiB free)\r\n CUDA0: NVIDIA GeForce RTX 3060 (12288 MiB, 11000 MiB free)\r\n"
	for _, tc := range []struct{ input, backend, want string }{
		{text, "CUDA", "CUDA0"}, {text, "Vulkan", "Vulkan1"},
		{"  Vulkan0: AMD Radeon", "Vulkan", "Vulkan0"},
		{"   Vulkan7: llvmpipe (LLVM 20)", "Vulkan", ""},
		{"CUDA99 --port 9: Fake\n  CUDA0: other", "Vulkan", ""},
		{"no backends", "CUDA", ""},
		{"GPU0: RTX\n ggml_vulkan: 0 = NVIDIA\n CUDA0 --flag: RTX", "CUDA", ""},
	} {
		if got := selectDevice(tc.input, tc.backend); got != tc.want {
			t.Fatalf("%s got %q want %q", tc.backend, got, tc.want)
		}
	}
}
func TestBackendFallback(t *testing.T) {
	for _, tc := range []struct {
		hasCUDA, hasVk bool
		want           string
	}{
		{true, true, "CUDA0 Vulkan1 CPU"}, {false, true, "Vulkan1 CPU"}, {true, false, "CUDA0 CPU"}, {false, false, "CPU"},
	} {
		var trace []string
		probe := func(ctx context.Context, kind string) string {
			if kind == "CUDA" && tc.hasCUDA {
				return "CUDA0"
			}
			if kind == "Vulkan" && tc.hasVk {
				return "Vulkan1"
			}
			return ""
		}
		dev := ""
		for range 3 {
			dev = nextDevice(context.Background(), dev, probe)
			if dev == "" {
				trace = append(trace, "CPU")
				break
			}
			trace = append(trace, dev)
		}
		if strings.Join(trace, " ") != tc.want {
			t.Fatal(trace, tc)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	nextDevice(ctx, "CUDA0", func(context.Context, string) string { t.Fatal("canceled launch retried"); return "" })
}
func TestDeviceArgs(t *testing.T) {
	for _, mid := range []string{"mini", "four", "pro", "nova"} {
		for _, dev := range []string{"CUDA0", "Vulkan1", ""} {
			args := deviceArgs(model{ID: mid}, dev)
			s := strings.Join(args, " ")
			if dev == "" {
				if !strings.HasPrefix(s, "--device none -ngl 0 --no-mmproj-offload") || slices.Contains(args, "--fit") || slices.Contains(args, "--no-repack") != (mid == "pro" || mid == "nova") {
					t.Fatal(mid, s)
				}
			} else if s != "--device "+dev+" -ngl auto --fit on --fit-target 1536 -fa auto" {
				t.Fatal(mid, s)
			}
		}
	}
}
func TestEngineIsolation(t *testing.T) {
	env := []string{"PATH=other", "LLAMA_ARG_CTX_SIZE=1", "ggml_backend_path=bad", "KEEP=1"}
	for _, dev := range []string{"CUDA2", "Vulkan1", ""} {
		got := engineEnv(env, "folder", dev)
		str := strings.Join(got, "\n")
		if strings.Contains(str, "bad") || strings.Contains(str, "LLAMA_ARG") || !slices.Contains(got, "KEEP=1") || !strings.Contains(str, "other") {
			t.Fatal(got)
		}
		if strings.Contains(str, "ggml-vulkan.dll") != (dev == "Vulkan1") || strings.Contains(str, "ggml-cuda.dll") != (dev == "CUDA2") {
			t.Fatal(got)
		}
		if dev == "CUDA2" && !slices.Contains(got, "PATH="+filepath.Join("folder", "cuda")+string(os.PathListSeparator)+"other") {
			t.Fatal(got)
		}
	}
}

type cudaTransport func(*http.Request) (*http.Response, error)

func (f cudaTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func cudaFixture(t *testing.T) ([]cudaArchive, *http.Client) {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, name := range []string{"checked.dll", "../escape.dll", "ignore.exe"} {
		stream, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = io.WriteString(stream, "abc"); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	sum := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	packages := []cudaArchive{{"test.zip", sum(buf.Bytes()), int64(buf.Len()), map[string]string{"checked.dll": sum([]byte("abc"))}}}
	return packages, &http.Client{Transport: cudaTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Scheme != "https" || r.URL.Hostname() != "github.com" || r.Method != "GET" {
			t.Fatal("untrusted origin")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(buf.Bytes()))}, nil
	})}
}
func TestCUDAInstaller(t *testing.T) {
	pkgs, client := cudaFixture(t)
	ctx, dir := context.Background(), t.TempDir()
	target := filepath.Join(dir, "cuda")
	if err := installCUDA(ctx, dir, pkgs, client); err != nil {
		t.Fatal(err)
	}
	if !verifyCUDA(ctx, target, pkgs) || size(filepath.Join(dir, "escape.dll")) != 0 || size(filepath.Join(target, "ignore.exe")) != 0 {
		t.Fatal("unexpected files")
	}
	if err := installCUDA(ctx, dir, pkgs, nil); err != nil {
		t.Fatal("reinstallation should not download", err)
	}
	if err := os.WriteFile(filepath.Join(target, "extra.dll"), []byte("unknown"), 0600); err != nil {
		t.Fatal(err)
	}
	if verifyCUDA(ctx, target, pkgs) || installCUDA(ctx, dir, pkgs, client) == nil {
		t.Fatal("unexpected library accepted")
	}
	if size(filepath.Join(target, "extra.dll")) != 7 {
		t.Fatal("modified existing installation")
	}
}
func TestCUDARejectPartial(t *testing.T) {
	for _, reason := range []string{"length", "zip", "dll", "cancel", "network"} {
		pkgs, client := cudaFixture(t)
		ctx, cancel := context.WithCancel(context.Background())
		dir := t.TempDir()
		switch reason {
		case "length":
			pkgs[0].bytes--
		case "zip":
			pkgs[0].digest = "wrong"
		case "dll":
			pkgs[0].files["checked.dll"] = "wrong"
		case "cancel":
			cancel()
		case "network":
			client.Transport = cudaTransport(func(*http.Request) (*http.Response, error) { return nil, io.ErrUnexpectedEOF })
		}
		err := installCUDA(ctx, dir, pkgs, client)
		cancel()
		files, readErr := os.ReadDir(dir)
		if err == nil || readErr != nil || len(files) != 0 {
			t.Fatal(reason, err, readErr, files)
		}
	}
}

// Opt-in test of both pinned archives in a disposable directory. No DLL is loaded.
func TestCUDAReleaseOptIn(t *testing.T) {
	if os.Getenv("CHATAI_TEST_CUDA_DOWNLOAD") != "1" {
		t.Skip("opt-in official CUDA archives")
	}
	dir := t.TempDir()
	if err := installCUDA(t.Context(), dir, cudaPackages, remote); err != nil {
		t.Fatal(err)
	}
	if !verifyCUDA(t.Context(), filepath.Join(dir, "cuda"), cudaPackages) {
		t.Fatal("invalid installed backend")
	}
}

func TestCoreProbePlan(t *testing.T) {
	testDir(t)
	plan := checkPlan("core")
	ids := []string{"mini", "four", "pro", "nova"}
	if len(plan) != 4 {
		t.Fatal("four expected")
	}
	for i, m := range plan {
		if m.ID != ids[i] {
			t.Fatal(i, m.ID)
		}
	}
	a := &app{}
	if checkHTTP(a, "/api/check", "{\"ID\":\"core\"}").Code != 200 {
		t.Fatal("core probe start")
	}
	<-a.probe.done
	report := a.probe.snapshot()
	if len(report.Rows) != 4 || report.Phase != "partial" {
		t.Fatal(report)
	}
	for i, row := range report.Rows {
		if row.ID != ids[i] || row.Phase != "missing" {
			t.Fatal(row)
		}
	}
	if files, err := os.ReadDir(filepath.Join(root, "models")); err != nil || len(files) != 0 {
		t.Fatal("probe touched models")
	}
}
