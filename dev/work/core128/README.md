# Dựng và kiểm tra 1.2.8

Làm việc trên bản sao. Hướng dẫn sử dụng ở [README](../../../README.md). Đã giữ toàn bộ mã cũ của giọng Hoài My, lệnh mở và đóng, Auto Web Search. Lõi app/app.js được sửa trực tiếp. Không chạy dev/work/patch.py.

## Phần thay đổi

- src/lan.go và src/main.go giữ HTTP loopback trên 127.0.0.1:18186. Khi bật LAN, chỉ địa chỉ IPv4 riêng đã chọn có listener HTTPS cùng cổng. Kiểm tra IP nguồn, mạng con, IP đích, Host, TLS, Origin và phiên. Không có chế độ hạ xuống HTTP. PIN, đổi mã và thu hồi phiên giữ nguyên. Cookie có tiền tố __Host-, Secure, HttpOnly và SameSite=Strict.
- src/lan_tls.go tạo CA tự ký ECDSA P-256 và chứng chỉ máy chủ riêng, mỗi chứng chỉ mang một IP SAN. Khóa ký của CA chỉ dùng khi phát hành. Windows bảo vệ khóa máy chủ và cặp chứng chỉ bằng DPAPI của người dùng, lưu theo địa chỉ IP trong %LOCALAPPDATA%\ChatAI\lan-tls. Nếu không lưu được, giữ trong bộ nhớ. Máy thử Linux chỉ dùng bộ nhớ. Đổi IP hoặc hết hiệu lực cần kiểm tra chứng chỉ mới. PC có thể xuất duy nhất CA công khai qua /api/lan/certificate khi LAN đang bật. Không phân phối khóa hoặc chứng chỉ phát sinh trên máy thử.
- src/ui/connect.js và app/lan.css tạo liên kết HTTPS và QR tại chỗ. app/app.js, src/ui/voice-audio.js và src/ui/voice.jsx ưu tiên getUserMedia và AudioWorklet cho điện thoại. PCM mono 16 kHz đi qua HTTPS để nhận dạng trên PC. Rảnh tay dùng lại luồng thu. Tắt micro, ẩn trang hoặc đóng Voice Mode giải phóng thiết bị. Chế độ gửi bản ghi vẫn có khi cần.

## Chạy từ gốc ChatAI với Linux x64

~~~sh
npm ci
npm run build:ui
node --check app/app.js
node --check app/join.js
node --check app/connect.js
node --test dev/work/*.test.cjs dev/work/check123/*.test.cjs dev/work/pc123/*.test.cjs dev/work/core124/*.test.cjs dev/work/core125/*.test.cjs dev/work/core126/*.test.cjs dev/work/core127/*.test.cjs
cd src
go test -race -mod=vendor -count=1 -buildvcs=false -v ./...
go vet -mod=vendor -buildvcs=false ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet -mod=vendor -buildvcs=false ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go test -c -mod=vendor -buildvcs=false -o ../../tests-win.exe .
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -mod=vendor -buildvcs=false -trimpath -ldflags="-H windowsgui -s -w" -o ../ChatAI.exe .
cd ..
python dev/work/core124/launcher_empty.py
~~~

## Kịch bản Chromium

Cần Python 3.12, playwright, httpx, pillow, zxing-cpp, edge-tts 7.4.3 và Chromium. Có thể đặt TEST_CHROMIUM. Tắt máy chủ thử khác trên cổng 18186. Câu mẫu dùng Internet để tạo MP3, có thể thay bằng đoạn đọc 2–3 giây có sẵn.

~~~sh
echo 'Đã mở ứng dụng cho bạn.' | python src/tts_reader.py > ../voice-sample.mp3
export QA_MP3="$(pwd)/../voice-sample.mp3"
python dev/work/core127/run_ui.py --out ../results128 voice126_ui voice_ui web_final web_layout composer stream_ui table_csv_large table_large extended_chat:1500:100
cd src
CHATAI_LAN_UI=1 go test -race -mod=vendor -count=1 -buildvcs=false -v -run TestLANBrowserOptIn
cd ..
~~~


## Diễn giải kết quả

Máy chủ thật trên 127.0.0.1 và 127.0.0.2 mô phỏng IP mạng riêng trong tệp Go _test. Kiểm tra chuỗi chứng chỉ, IP SAN và dấu vân tay bằng TLS client độc lập. Chromium chỉ chấp nhận khóa thử đã ghim bằng SPKI trong tiến trình kiểm thử. Không cài CA hay thay đổi cài đặt của người dùng. Dùng thiết bị thu ảo, tiếp theo là tín hiệu Web Audio kiểm tra ngắt lời, quyền bị từ chối và ngừng thu. Lệnh tới trình xử lý Linux. Mô hình và bản chép lời kiểm thử giao diện dùng dữ liệu mẫu, MP3 được giải mã thật.

Để kiểm tra thêm nhận giọng thật, đặt CHATAI_TEST_BROWSER_SPEECH là đường dẫn tuyệt đối đến thư mục thử riêng gồm app/ của bản này, engine/whisper với runtime Linux, models có Whisper Small Q5, input.pcm tiếng Việt mono 16 kHz signed 16-bit little-endian có từ “thời tiết” và “Hà Nội”. Chạy lại TestLANBrowserOptIn. Xem [1.2.5](../core125/README.md) để chuẩn bị mẫu giọng và [1.2.6](../core126/README.md) cho các thử nghiệm trực tuyến.

~~~sh
(cd src && CHATAI_NAV_LIVE=1 CHATAI_TTS_LIVE=1 CHATAI_LIVE_WEB=1 go test -mod=vendor -count=1 -buildvcs=false -v -run '^(TestReadoutLiveOptIn|TestNavigationLiveOptIn|TestWebLive)$' .)
python dev/work/core128/check_release.py --no-models
~~~

Kiểm tra cuối trên mạng nhà bằng Chrome Android và Safari iPhone. Thử QR, PIN, quyền micro, nói chen khi đang đọc, chuyển ứng dụng, đổi mã, đổi IP và tắt LAN. Khởi động lại bằng cùng tài khoản Windows và cùng IPv4 để so sánh dấu vân tay. Xác nhận tường lửa, Windows DPAPI, micro, loa, CUDA/Vulkan và đóng mềm cửa sổ thật. Máy thử Linux không thay thế được các bước này.
