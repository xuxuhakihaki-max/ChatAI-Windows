# Kiểm thử ChatAI 1.2.6

Dùng một bản sao riêng. Các lệnh sau chạy trên Linux x64 với Node 24, Go 1.27.5, Python 3.12 và Playwright Chromium. Xem thêm hướng dẫn của [1.2.5](../core125/README.md). Bản phát hành đã có EXE, runtime và giao diện dựng sẵn.

~~~sh
npm ci
npm run build:ui
node --check app/app.js
node --test dev/work/*.test.cjs dev/work/check123/*.test.cjs dev/work/pc123/*.test.cjs dev/work/core124/*.test.cjs dev/work/core125/*.test.cjs dev/work/core126/*.test.cjs
cd src
go test -race -mod=vendor -count=1 -buildvcs=false -v ./...
go vet -mod=vendor -buildvcs=false ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet -mod=vendor -buildvcs=false ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go test -c -mod=vendor -buildvcs=false -o ../../test-win.exe .
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -mod=vendor -buildvcs=false -trimpath -ldflags="-H windowsgui -s -w" -o ../ChatAI.exe .
cd ..
python dev/work/core124/launcher_empty.py
~~~

Trong bản phát hành sạch, trước khi tạo ZIP và khi chưa chép models hoặc cài node_modules, chạy lệnh sau.

~~~sh
python dev/work/core126/check_release.py --no-models
~~~

## Kiểm thử mạng và giao diện

Các bài trực tuyến gửi truy vấn thử và một câu tổng hợp. Không truyền bản thu thật. Trên Linux, cài edge-tts 7.4.3 trong môi trường Python thử nghiệm. Trên Windows, TestReadoutLiveOptIn dùng trực tiếp engine/tts. Có thể đặt TEST_CHROMIUM để chọn trình duyệt. Cần thêm httpx và playwright cho các bài giao diện.

~~~sh
cd src
CHATAI_LIVE_WEB=1 go test -mod=vendor -v -count=1 -run TestWebLive
CHATAI_NAV_LIVE=1 go test -mod=vendor -v -count=1 -run TestNavigationLiveOptIn
CHATAI_TTS_LIVE=1 go test -mod=vendor -v -count=1 -run TestReadoutLiveOptIn
cd ..
echo 'Đã mở ứng dụng cho bạn.' | python src/tts_reader.py > ../voice-sample.mp3
QA_MP3="$(pwd)/../voice-sample.mp3" python dev/work/core126/run_ui.py --out ../results126 voice126_ui voice_ui web_final web_layout composer stream_ui table_csv_large table_large extended_chat:1500:100
~~~

voice126_ui dùng tín hiệu micro tổng hợp cùng bộ giải mã MP3 thật. Dịch vụ nhận dạng, lệnh, mô hình chat và giọng cục bộ được mô phỏng. Bài voice_ui là bài gốc 1.2.5. Thông báo cũ về không dùng TTS mạng trong nhật ký của nó chỉ áp dụng cho máy chủ thử. Xem voice126_ui, tts-live và navigation-live để kiểm tra riêng từng lớp. TestNavigationLiveOptIn chỉ đọc HTML và ghi kết quả trực tiếp hoặc dự phòng, không mở trình duyệt.

## Dựng bộ đọc khi cần

Gói đã có engine/tts. Không cần tải lại nếu không đổi phiên bản. Tệp tts_inputs.json chứa SHA-256 của Python Windows 3.13.12 embeddable amd64 và các wheel dành cho CPython 3.13 Windows x64. Nếu cần phục dựng, lấy đúng tệp ZIP từ python.org và các wheel từ PyPI với đúng tên trong danh sách. Đặt ZIP ở gốc thư mục đầu vào, wheel trong thư mục con wheels, rồi chạy lệnh sau trên bản sao chưa có engine/tts.

~~~sh
python dev/work/core126/tts_runtime.py /path/to/inputs
~~~

Biên dịch lại Go sau khi thay đổi src/tts.json, src/tts_reader.py hoặc runtime. Bản Python chạy bằng -I -B, chỉ dùng các đường dẫn trong python313._pth. Không dùng thư mục models. Thông báo giấy phép trong engine/tts/LICENSE.txt và các thư mục dist-info/licenses.

## Kiểm tra trực tiếp trên Windows 11

1. Dùng đúng hồ sơ Chrome, mở một mô hình và thử đọc tiếng Việt, ngắt lời, tắt loa, thoát bằng Esc. Ngắt Internet và thử giọng Việt cục bộ.
2. Thử mở Zalo và một ứng dụng khác có shortcut trong từng Start Menu, cả khi cửa sổ đã thu nhỏ. Kiểm tra nhiều màn hình và quyền ứng dụng.
3. Thử mở web từ Zalo, thử tìm và phát video học Python, kiểm tra Chrome rồi trình duyệt mặc định khi không có Chrome.
4. Dùng cửa sổ thử không chứa dữ liệu cần giữ. Thử đóng một tab web, thử khi chỉ còn ChatAI và khi đang giữ phím bổ trợ. Thử đóng trình soạn thảo có bản nháp để xác nhận hộp thoại lưu.
5. Chạy Kiểm tra máy trên RTX 3060 và xem backend thực dùng, VRAM, chuyển mô hình và độ trễ khi mở Voice Mode.
