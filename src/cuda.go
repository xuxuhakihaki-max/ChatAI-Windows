package main

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Opt-in only. The Vulkan bundle already contains the same server, ggml,
// CPU, mtmd and llama libraries as the b13731 Windows CUDA 12.4 build.
// Only these four additional DLLs may be installed into engine/cuda.
type cudaArchive struct {
	name, digest string
	bytes        int64
	files        map[string]string
}

var cudaPackages = []cudaArchive{
	{"cudart-llama-bin-win-cuda-12.4-x64.zip", "8c79a9b226de4b3cacfd1f83d24f962d0773be79f1e7b75c6af4ded7e32ae1d6", 391443627, map[string]string{
		"cublas64_12.dll":   "e40202fe4223c1cd2d2dce7beec59e1ed61c7801bd827309183be9b50e358f4c",
		"cublasLt64_12.dll": "2a896460bef60ed57ef32b0875812f355a6984e671d638bb632f5e8c1d7a831f",
		"cudart64_12.dll":   "d28e42265da7462162a54da6b7a99ea4fa2caf8139d862bb500db875d0b32dfc",
	}},
	{"llama-b13731-bin-win-cuda-12.4-x64.zip", "fc090533096551e597aec8947f83932a5a1ffe227f75972a5061d6e8798f442c", 392403892, map[string]string{
		"ggml-cuda.dll": "f4438537f40795059c73ba012b15699f35999b1ecf2ea0f157323402623ee40f",
	}},
}

func verifyCUDA(ctx context.Context, dir string, packages []cudaArchive) bool {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return false
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	count := 0
	for _, pkg := range packages {
		count += len(pkg.files)
	}
	if len(entries) != count {
		return false
	}
	for _, pkg := range packages {
		for name, sha := range pkg.files {
			path := filepath.Join(dir, name)
			f, err := os.Lstat(path)
			if err != nil || !f.Mode().IsRegular() || check(ctx, path, sha) != nil {
				return false
			}
		}
	}
	return true
}
func cudaReady(ctx context.Context) bool {
	return verifyCUDA(ctx, filepath.Join(root, "engine", "cuda"), cudaPackages)
}

type cancellableReader struct {
	ctx context.Context
	r   io.Reader
}

func (r cancellableReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}
func fetchCUDA(ctx context.Context, dir string, pkg cudaArchive, client *http.Client) error {
	const origin = "https://github.com/ggml-org/llama.cpp/releases/download/b13731/"
	req, err := http.NewRequestWithContext(ctx, "GET", origin+pkg.name, nil)
	if err != nil {
		return err
	}
	res, err := client.Do(req)
	if err != nil {
		return errors.New("Không kết nối được GitHub. Kiểm tra mạng rồi thử lại.")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub trả về HTTP %d.", res.StatusCode)
	}
	path := filepath.Join(dir, pkg.name)
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer os.Remove(path)
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, h), io.LimitReader(cancellableReader{ctx, res.Body}, pkg.bytes+1))
	closed := out.Close()
	if err != nil || closed != nil || n != pkg.bytes || hex.EncodeToString(h.Sum(nil)) != pkg.digest {
		return errors.New("Tệp tải về không đầy đủ hoặc không đúng SHA-256.")
	}
	z, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer z.Close()
	for name := range pkg.files {
		if filepath.Base(name) != name {
			return errors.New("Tên DLL không hợp lệ.")
		}
		src, err := z.Open(name)
		if err != nil {
			return err
		}
		dst, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			src.Close()
			return err
		}
		_, err = io.Copy(dst, cancellableReader{ctx, src})
		closed = dst.Close()
		src.Close()
		if err != nil {
			return err
		}
		if closed != nil {
			return closed
		}
	}
	return nil
}

func installCUDA(ctx context.Context, engineDir string, packages []cudaArchive, client *http.Client) error {
	target := filepath.Join(engineDir, "cuda")
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		if verifyCUDA(ctx, target, packages) {
			return nil
		}
		return errors.New("Thư mục engine\\cuda đã có dữ liệu khác. Hãy chuyển thư mục đó ra ngoài rồi thử lại.")
	}
	temp, err := os.MkdirTemp(engineDir, ".cuda-stage-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	for _, pkg := range packages {
		if err := fetchCUDA(ctx, temp, pkg, client); err != nil {
			return err
		}
	}
	if !verifyCUDA(ctx, temp, packages) {
		return errors.New("Bộ DLL CUDA không khớp bản phát hành.")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return os.Rename(temp, target)
}
func installCUDACommand() {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Minute)
	defer cancel()
	if !cudaReady(ctx) && freeSpace(root) < 2000000000 {
		alert("Cần ít nhất 2 GB trống để thêm CUDA.")
		return
	}
	if err := installCUDA(ctx, filepath.Join(root, "engine"), cudaPackages, remote); err != nil {
		alert("Chưa cài được CUDA. " + err.Error() + " ChatAI vẫn có thể dùng Vulkan hoặc CPU.")
		return
	}
	alert("Đã xác minh bộ CUDA 12.4 cho ChatAI. Mở ChatAI.exe, chọn Tự động và Kiểm tra máy để xem GPU thực sự được dùng.")
}
