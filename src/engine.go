package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

var local = &http.Client{Transport: &http.Transport{}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func token() string { var v [24]byte; rand.Read(v[:]); return hex.EncodeToString(v[:]) }
func command(ctx context.Context, dev string, args ...string) *exec.Cmd {
	exe := filepath.Join(root, "engine", "llama-server.exe")
	if runtime.GOOS == "linux" {
		exe = filepath.Join(root, "engine", "llama-server")
	}
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = filepath.Dir(exe)
	options(cmd)
	cmd.Env = engineEnv(os.Environ(), cmd.Dir, dev)
	return cmd
}

type engine struct {
	url, key string
	done     chan struct{}
	cancel   context.CancelFunc
}

func (e *engine) stop() { e.cancel(); <-e.done }
func (e *engine) healthy(ctx context.Context) bool {
	c, end := context.WithTimeout(ctx, 2*time.Second)
	defer end()
	req, _ := http.NewRequestWithContext(c, "GET", e.url+"/v1/models", nil)
	req.Header.Set("Authorization", "Bearer "+e.key)
	r, err := local.Do(req)
	if err != nil {
		return false
	}
	defer r.Body.Close()
	var result struct{ Data []struct{ ID string } }
	return r.StatusCode == 200 && json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&result) == nil && len(result.Data) > 0 && result.Data[0].ID == "chatai"
}
func launch(ctx context.Context, m model, dev string) (*engine, error) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, errors.New("Không mở được cổng cục bộ.")
	}
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	ln.Close()
	running, cancel := context.WithCancel(ctx)
	e := &engine{"http://127.0.0.1:" + port, token(), make(chan struct{}), cancel}
	args := []string{"-m", m.Files[0].path(), "--alias", "chatai", "--host", "127.0.0.1", "--port", port, "--api-key", e.key, "--no-ui", "--no-ui-mcp-proxy", "--no-slots", "--offline", "--reasoning", "off", "--cors-origins", base, "-np", "1", "-t", strconv.Itoa(max(1, min(8, runtime.NumCPU()/2))), "-c", strconv.Itoa(contextTokens), "-b", "512", "-ub", "256", "--cache-ram", "0", "--log-disable"}
	if m.Vision {
		args = append(args, "--mmproj", m.Files[1].path(), "--image-max-tokens", "1024")
	}
	args = append(args, deviceArgs(m, dev)...)
	cmd := command(running, dev, args...)
	if err = cmd.Start(); err != nil {
		cancel()
		return nil, errors.New("Không chạy được llama-server. Kiểm tra thư mục engine và Visual C++ x64.")
	}
	releaseJob := supervise(cmd)
	go func() { cmd.Wait(); releaseJob(); close(e.done) }()
	timeout := time.NewTimer(200 * time.Second)
	defer timeout.Stop()
	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			e.stop()
			return nil, ctx.Err()
		case <-timeout.C:
			e.stop()
			return nil, errors.New("Nạp quá lâu. Hãy thử Mini hoặc đóng bớt ứng dụng.")
		case <-e.done:
			cancel()
			return nil, fmt.Errorf("Bộ chạy đã dừng (mã %d). Kiểm tra Visual C++ x64 và RAM hoặc thử Mini.", cmd.ProcessState.ExitCode())
		case <-ticker.C:
			if e.healthy(running) {
				return e, nil
			}
		}
	}
}
func (a *app) run(ctx context.Context, m model, auto bool, setup func(context.Context, model, func(string, float64)) error) {
	step := func(note string, p float64) { a.mu.Lock(); a.s.Note = note; a.s.P = p; a.mu.Unlock() }
	step("Đang kiểm tra bộ chạy…", 0)
	if err := verifyEngine(ctx, false); err != nil {
		a.finish(ctx, err)
		return
	}
	preflight, cancel := context.WithTimeout(ctx, 20*time.Second)
	err := command(preflight, "", "--version").Run()
	cancel()
	if err != nil {
		a.finish(ctx, errors.New("Không chạy được bộ AI. Hãy kiểm tra Microsoft Visual C++ x64 và giải nén đủ thư mục engine."))
		return
	}
	if err := setup(ctx, m, step); err != nil {
		a.finish(ctx, err)
		return
	}
	dev, notice := "", ""
	if auto {
		step("Đang kiểm tra GPU…", 1)
		dev = nextDevice(ctx, "", detectDevice)
		if dev == "" {
			notice = "Không tìm thấy GPU CUDA hoặc Vulkan khả dụng. Đã dùng CPU."
		}
	}
	for ctx.Err() == nil {
		mode := "CPU"
		if dev != "" {
			mode = "GPU · " + dev
		}
		step("Đang nạp "+m.Name+" trên "+mode+"…", 1)
		e, err := launch(ctx, m, dev)
		if err == nil {
			a.mu.Lock()
			a.engine = e
			a.s.Phase = "ready"
			a.s.Device = mode
			a.s.Note = notice
			a.mu.Unlock()
			<-e.done
			e.cancel()
			a.mu.Lock()
			a.engine = nil
			a.s.Phase = "loading"
			a.mu.Unlock()
			err = errors.New("Mô hình đã dừng. Hãy mở lại hoặc thử bản nhẹ hơn.")
		}
		if ctx.Err() != nil {
			break
		}
		if dev == "" {
			a.finish(ctx, err)
			return
		}
		dev = nextDevice(ctx, dev, detectDevice)
		if dev != "" {
			notice = "CUDA chưa hoạt động. ChatAI đã chuyển sang Vulkan."
			step("Đang thử GPU Vulkan…", 1)
		} else {
			notice = "Phiên GPU gặp lỗi. ChatAI đã chuyển sang CPU."
			step("GPU chưa hoạt động. Đang chuyển sang CPU…", 1)
		}
	}
	a.finish(ctx, ctx.Err())
}
