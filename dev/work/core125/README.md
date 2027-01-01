# Kiểm tra ChatAI 1.2.5

Dùng bản sao tách biệt, Node 24, Go 1.27.5 và các công cụ kiểm thử đã mô tả trong [core124](../core124/README.md). Chạy từ thư mục ChatAI.

~~~sh
npm ci
npm run ui:plus
node --test dev/work/*.test.cjs dev/work/check123/*.test.cjs dev/work/pc123/*.test.cjs dev/work/core124/*.test.cjs
node --test dev/work/core125/*.test.cjs
cd src
go test -race -mod=vendor -count=1 -buildvcs=false -v ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet -mod=vendor -buildvcs=false ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -mod=vendor -buildvcs=false -trimpath -ldflags="-H windowsgui -s -w" -o ../ChatAI.exe .
cd ..
python dev/work/core125/check_release.py --no-models
python dev/work/core125/run_ui.py --out ../results125 voice_ui web_final web_layout composer stream_ui table_csv_large table_large extended_chat:1500:100
~~~

voice_ui dùng Chromium, AudioWorklet và tín hiệu tổng hợp. Dịch vụ đọc, chuyển giọng nói thành chữ và thao tác mở ứng dụng được mô phỏng. Có thể đặt TEST_CHROMIUM nếu dùng Chromium riêng.

## Tích hợp tùy chọn trên Linux

- Từ src, đặt CHATAI_LIVE_WEB=1 để chạy TestWebLive và CHATAI_TEST_WHISPER_DOWNLOAD=1 để thử TestWhisperInstallOptIn. Hai bài này dùng Internet. Bài thứ hai tải Base Q5 vào thư mục thử tạm.
- Bài nhận giọng nói cần một thư mục thử biệt lập có app, engine/whisper với đủ các tệp Windows và cấu hình .rsp, thêm whisper-cli Linux b5907 cùng DLL tương đương dạng .so, models/ggml-small-q5_1.bin và âm thanh thử. Tệp âm thanh PCM 16 kHz mono signed 16 bit little-endian. input.pcm là câu hỏi thời tiết Hà Nội, zalo.pcm và youtube.pcm là lệnh mở ứng dụng tương ứng. Không đưa các mẫu hoặc trọng số vào ZIP.
- CHATAI_TEST_SPEECH trỏ tới thư mục trên để chạy TestVoiceRealOptIn và TestSpokenCommandsOptIn. CHATAI_TEST_BROWSER_SPEECH trỏ tới cùng thư mục để chạy TestVoiceBrowserOptIn trên cổng 18186 khi không mở ứng dụng. Bài này dùng máy chủ Go và Whisper thật, giả lập phản hồi web và mô hình chat.
- Thử thủ công trên Windows bằng Chrome hoặc Edge. Kiểm tra microphone, Tắt micro, Rảnh tay, X và Esc. Thử “mở Chrome”, “mở ứng dụng Zalo” và “tìm YouTube học Python”. Kiểm tra trình duyệt mặc định trên máy thiếu Chrome. Chọn Kiểm tra máy để xem phần cứng thực dùng.
