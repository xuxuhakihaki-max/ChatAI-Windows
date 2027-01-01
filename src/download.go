package main

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

//go:embed models.json
var modelsJSON []byte

//go:embed engine.json
var engineJSON []byte

type asset struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Sha  string `json:"sha"`
	Size int64  `json:"size"`
}
type model struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Model  string  `json:"model"`
	Vision bool    `json:"vision"`
	Files  []asset `json:"files"`
}

var catalog []model
var sums map[string]string

func init() {
	if json.Unmarshal(modelsJSON, &catalog) != nil || json.Unmarshal(engineJSON, &sums) != nil {
		panic("manifest")
	}
}
func (a asset) path() string { return filepath.Join(root, "models", a.Name) }
func size(p string) int64 {
	info, e := os.Stat(p)
	if e != nil || !info.Mode().IsRegular() {
		return 0
	}
	return info.Size()
}
func check(ctx context.Context, p, sha string) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	b := make([]byte, 2<<20)
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		n, e := f.Read(b)
		h.Write(b[:n])
		if e == io.EOF {
			break
		}
		if e != nil {
			return e
		}
	}
	if hex.EncodeToString(h.Sum(nil)) != sha {
		return errors.New("SHA-256")
	}
	return nil
}
func verifyEngine(ctx context.Context, gpu bool) error {
	for name, sha := range sums {
		if (name == "gpu/ggml-vulkan.dll") != gpu {
			continue
		}
		if check(ctx, filepath.Join(root, "engine", name), sha) != nil {
			return fmt.Errorf("Thiếu hoặc sai phiên bản %s. Hãy giải nén lại bộ cài.", name)
		}
	}
	return nil
}

var remote = &http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, ResponseHeaderTimeout: 55 * time.Second, TLSHandshakeTimeout: 25 * time.Second, DisableCompression: true},
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 8 {
			return errors.New("redirect")
		}
		return nil
	}}

func transfer(ctx context.Context, a asset, progress func(int64), replay func(int64, int64)) error {
	p := a.path() + ".part"
	start := size(p)
	if start > a.Size {
		return fmt.Errorf("Tệp %s.part quá lớn. Hãy chuyển tệp này ra ngoài thư mục models.", a.Name)
	}
	if start == a.Size {
		return nil
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", a.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "ChatAI-Windows/1.2.3")
	req.Header.Set("Accept-Encoding", "identity")
	if start != 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", start))
	}
	resp, err := remote.Do(req)
	if err != nil {
		return errors.New("Không kết nối được với Hugging Face. Kiểm tra mạng rồi bấm tải tiếp.")
	}
	defer resp.Body.Close()
	// When Range is ignored, keep the original file intact until the
	// response has caught up with it. A second disconnect must never turn
	// a nearly complete download back into a tiny partial file.
	kept := start
	switch resp.StatusCode {
	case 200:
		start = 0
	case 206:
		if resp.Header.Get("Content-Range") != fmt.Sprintf("bytes %d-%d/%d", start, a.Size-1, a.Size) {
			return errors.New("Máy chủ trả sai đoạn tệp. Hãy thử lại.")
		}
	default:
		return fmt.Errorf("Máy chủ tải báo lỗi %d. Có thể tải thủ công theo hướng dẫn.", resp.StatusCode)
	}
	if resp.ContentLength >= 0 && resp.ContentLength != a.Size-start {
		return errors.New("Dung lượng tệp trên máy chủ không khớp.")
	}
	mode := os.O_CREATE | os.O_WRONLY | os.O_APPEND
	f, err := os.OpenFile(p, mode, 0600)
	if err != nil {
		return errors.New("Không thể ghi vào models. Hãy đặt thư mục ChatAI ở nơi có quyền ghi.")
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil || info.Size() != kept {
		return errors.New("Tệp tải dở đã thay đổi. Hãy thử tải tiếp.")
	}
	timer := time.AfterFunc(100*time.Second, cancel)
	defer timer.Stop()
	b := make([]byte, 256<<10)
	for {
		n, e := resp.Body.Read(b)
		if n > 0 {
			timer.Reset(100 * time.Second)
			if start+int64(n) > a.Size {
				return errors.New("Tệp vượt dung lượng dự kiến.")
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			skip := min(int64(n), max(int64(0), kept-start))
			if skip < int64(n) {
				if _, err = f.Write(b[skip:n]); err != nil {
					return errors.New("Không thể lưu mô hình. Hãy kiểm tra dung lượng trống.")
				}
			}
			start += int64(n)
			if start < kept {
				replay(start, kept)
			} else {
				progress(start)
			}
		}
		if e != nil {
			if e == io.EOF && start == a.Size {
				return f.Sync()
			}
			return errors.New("Tải bị gián đoạn. Hãy kiểm tra mạng và bấm tải tiếp.")
		}
	}
}
func prepare(ctx context.Context, m model, step func(string, float64)) error {
	if os.MkdirAll(filepath.Join(root, "models"), 0755) != nil {
		return errors.New("Không tạo được thư mục models. Hãy kiểm tra quyền ghi.")
	}
	var total, done, need int64
	for _, a := range m.Files {
		total += a.Size
		if size(a.path()) == 0 {
			need += max(0, a.Size-size(a.path()+".part"))
		}
	}
	if need > 0 && freeSpace(root) < need+30_000_000 {
		return fmt.Errorf("Ổ đĩa cần trống ít nhất %.2f GB.", float64(need+30_000_000)/1e9)
	}
	for _, a := range m.Files {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		p := a.path()
		progress := func(n int64) {
			step(fmt.Sprintf("Đang tải %s · %.0f / %.0f MB", m.Name, float64(done+n)/1e6, float64(total)/1e6), float64(done+n)/float64(total))
		}
		_, err := os.Stat(p)
		fresh := os.IsNotExist(err)
		if fresh {
			progress(size(p + ".part"))
			replay := func(at, kept int64) {
				step(fmt.Sprintf("Máy chủ gửi lại từ đầu. Đã giữ %.0f MB, đang đọc lại %.0f MB.", float64(kept)/1e6, float64(at)/1e6), float64(done+kept)/float64(total))
			}
			if err := transfer(ctx, a, progress, replay); err != nil {
				return err
			}
			p += ".part"
		}
		step("Đang kiểm tra "+a.Name, float64(done+a.Size)/float64(total))
		if size(p) != a.Size || check(ctx, p, a.Sha) != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if fresh {
				os.Rename(p, fmt.Sprintf("%s.invalid-%d", p, time.Now().Unix()))
				return errors.New("Tệp tải sai mã kiểm tra. Hãy tải lại.")
			}
			return fmt.Errorf("Tệp %s không đúng. Hãy chuyển tệp ra khỏi models rồi thử lại.", a.Name)
		}
		if fresh {
			if err := os.Rename(p, a.path()); err != nil {
				return errors.New("Chưa đổi được tên tệp đã tải. Hãy kiểm tra quyền ghi.")
			}
		}
		done += a.Size
	}
	return nil
}
