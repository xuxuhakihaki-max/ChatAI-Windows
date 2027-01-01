# Kiểm thử 1.3.0

Chạy trong bản sao mã nguồn. Kết quả của lần đóng gói nằm tại [dev/results/core130](../../results/core130/). Không chạy lại các tập lệnh vá giao diện của phiên bản cũ. Tài nguyên phát hành không cần các công cụ phát triển bên dưới.

## Kiểm tra mặc định

Từ gốc ChatAI trên Linux, dùng Go 1.27.5, Node 24 và các gói trong package-lock.json. Biến môi trường kiểm thử tùy chọn phải để trống khi chạy bộ mặc định.

```bash
npm ci
npm run ui:plus
node --check app/app.js
node --check app/plus.js
node --disable-warning=MODULE_TYPELESS_PACKAGE_JSON --test dev/work/*.test.cjs dev/work/check123/*.test.cjs dev/work/pc123/*.test.cjs dev/work/core124/*.test.cjs dev/work/core125/*.test.cjs dev/work/core126/*.test.cjs dev/work/core127/*.test.cjs dev/work/core129/*.test.cjs dev/work/core130/*.test.cjs
cd src
go test -mod=vendor -buildvcs=false -race -count=1 -v ./...
go vet -mod=vendor -buildvcs=false ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet -mod=vendor -buildvcs=false ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -mod=vendor -buildvcs=false -trimpath -ldflags="-H windowsgui -s -w" -o ../ChatAI.exe .
cd ..
python dev/work/core130/check_release.py --no-models
```

## Kiểm tra riêng

- `TestAgentBrowserOptIn` chạy Chromium với hai trang và máy chủ thử LAN TLS trên loopback cổng 18186. Cần Python Playwright, đường dẫn Chromium trong `TEST_CHROMIUM` và tệp MP3 thử trong `QA_MP3`. Từ src chạy `CHATAI_AGENT_UI=1 go test -mod=vendor -race -run '^TestAgentBrowserOptIn$' -count=1 -v .`. Bộ lập kế hoạch, desktop, giọng và nhận diện được mô phỏng. Lệnh nhanh dùng nhánh Linux an toàn.
- `TestProbeReal` dùng thư mục riêng. Đặt `CHATAI_CHECK_ROOT` bằng đường dẫn tuyệt đối tới thư mục có bản sao engine Windows để xác minh manifest, kèm llama-server Linux x64 b13731 và các thư viện đi cùng trong engine. Thêm models với hai GGUF Mini và Vision cùng mmproj Vision khớp src/models.json. Từ gốc ChatAI chạy `python dev/work/core130/probe_memory.py` với Python 3.12 trên Linux. Trình theo dõi ghi nhận các tiến trình nạp trọng số, bỏ qua lần gọi kiểm tra phiên bản.
- Để hủy riêng Vision, từ src chạy `LD_LIBRARY_PATH="$CHATAI_CHECK_ROOT/engine" CHATAI_CANCEL_MODEL=pro go test -mod=vendor -race -count=1 -v -run '^TestProbeCancelLive$' -timeout=10m .`. Đợi kết thúc bài trước rồi mới chạy bài này.
- Trên Windows với bộ công cụ Go, đặt `$env:CHATAI_CHECK_ROOT` trỏ đến bản sao ChatAI đã có models và `$env:CHATAI_CANCEL_MODEL='pro'`. Từ src chạy `go test -mod=vendor -count=1 -v -run '^TestProbeCancelLive$' -timeout=10m .`. Nếu có nvidia-smi, bài thử in thêm dung lượng GPU toàn thiết bị sau khi dừng. Đối chiếu trước và sau trong điều kiện những ứng dụng khác giữ nguyên.
