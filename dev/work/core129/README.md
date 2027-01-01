# Dựng và kiểm tra 1.2.9

Giữ app/app.js ở dạng đã tích hợp trong bản ZIP. Không chạy dev/work/patch.py cũ. Xem [phần HTTPS](../core128/README.md) và [hướng dẫn](../../../README.md).

## Các tệp chính

- src/intents.go, navigation.go và ui/voice.jsx nhận lệnh gõ hoặc nói, URL HTTPS, tên trang, tìm kiếm, phân biệt tab và cửa sổ. API quick chỉ nhận văn bản. src/voice.go và browser_speech.go giới hạn lượt nhận dạng bổ sung vào câu ngắn chưa rõ. Không áp dụng quy tắc sửa âm cho tin nhắn gõ.
- src/web_launch.go và app/web-launch.js gắn tiêu đề tạm trên loopback 127.0.0.1 cho một lần mở. Đích HTTPS do Go quyết định, không nhận từ chuỗi truy vấn. Liên kết tạm hết hiệu lực sau khi dùng hoặc sau một phút. Không cấp quyền cho LAN truy cập đường dẫn này.
- src/quick_windows.go, browser_tabs.go và browser_uia_windows.go lưu đích trong bộ nhớ dưới quickGate. Kiểm tra HWND, PID, lớp cửa sổ và đường dẫn. Dùng mã runtime của thẻ nếu có. Cây UI Automation lọc TabItem và Document để tránh đi vào nội dung trang. src/foreground_windows.go kiểm tra lại tiêu điểm trước SendInput và chỉ gửi WM_CLOSE cho một cửa sổ.
- Kiểm thử Go dùng browserOps mô phỏng, kiểm thử Chromium dùng máy chủ Go và điều hướng chặn tại trang đích giả. Các bài này không gửi phím thật vào cửa sổ người dùng.

## Dữ liệu giọng nói tùy chọn

Chuẩn bị bộ thử Linux như hướng dẫn 1.2.5 với Whisper Small Q5, các tệp .rsp gốc và bản sao app. Tạo mẫu bằng src/tts_reader.py rồi đổi sang mono 16 kHz PCM s16le. Dùng web.pcm, tab.pcm, chrome.pcm, page.pcm, full.pcm và msedge.pcm tương ứng “Đóng web.”, “Đóng tab vừa mở.”, “Đóng Chrome.”, “Đóng trang web.”, “Tắt hẳn trình duyệt.” và “Đóng Microsoft Edge.”. Đặt CHATAI_TEST_BROWSER_COMMANDS bằng đường dẫn tuyệt đối đến thư mục thử rồi chạy go test -mod=vendor -count=1 -run TestSpokenBrowserOptIn -v trong src. Không đưa tệp âm thanh vào bản phát hành.

## Chạy từ gốc ChatAI với Linux x64

~~~sh
npm ci
npm run build:ui
node --check app/app.js
node --check app/join.js
node --check app/connect.js
node --test dev/work/*.test.cjs dev/work/check123/*.test.cjs dev/work/pc123/*.test.cjs dev/work/core124/*.test.cjs dev/work/core125/*.test.cjs dev/work/core126/*.test.cjs dev/work/core127/*.test.cjs dev/work/core129/*.test.cjs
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
python dev/work/core127/run_ui.py --out ../results129 voice126_ui voice_ui web_final web_layout composer stream_ui table_csv_large table_large extended_chat:1500:100
cd src
CHATAI_LAN_UI=1 go test -race -mod=vendor -count=1 -buildvcs=false -v -run TestLANBrowserOptIn
cd ..
~~~


## Diễn giải kết quả

Máy chủ thật trên 127.0.0.1 và 127.0.0.2 mô phỏng IP mạng riêng trong tệp Go _test. Kiểm tra chuỗi chứng chỉ, IP SAN và dấu vân tay bằng TLS client độc lập. Chromium chỉ chấp nhận khóa thử đã ghim bằng SPKI trong tiến trình kiểm thử. Không cài CA hay thay đổi cài đặt của người dùng. Dùng thiết bị thu ảo, tiếp theo là tín hiệu Web Audio kiểm tra ngắt lời, quyền bị từ chối và ngừng thu. Lệnh tới trình xử lý Linux. Mô hình và bản chép lời kiểm thử giao diện dùng dữ liệu mẫu, MP3 được giải mã thật.

Để kiểm tra thêm nhận giọng thật, đặt CHATAI_TEST_BROWSER_SPEECH là đường dẫn tuyệt đối đến thư mục thử riêng gồm app/ của bản này, engine/whisper với runtime Linux, models có Whisper Small Q5, input.pcm tiếng Việt mono 16 kHz signed 16-bit little-endian có từ “thời tiết” và “Hà Nội”. Chạy lại TestLANBrowserOptIn. Xem [1.2.5](../core125/README.md) để chuẩn bị mẫu giọng và [1.2.6](../core126/README.md) cho các thử nghiệm trực tuyến.

~~~sh
(cd src && CHATAI_NAV_LIVE=1 CHATAI_TTS_LIVE=1 CHATAI_LIVE_WEB=1 go test -mod=vendor -count=1 -buildvcs=false -v -run '^(TestReadoutLiveOptIn|TestNavigationLiveOptIn|TestWebLive)$' .)
python dev/work/core129/check_release.py --no-models
~~~

Kiểm tra cuối trên mạng nhà bằng Chrome Android và Safari iPhone. Thử QR, PIN, quyền micro, nói chen khi đang đọc, chuyển ứng dụng, đổi mã, đổi IP và tắt LAN. Khởi động lại bằng cùng tài khoản Windows và cùng IPv4 để so sánh dấu vân tay. Xác nhận tường lửa, Windows DPAPI, micro, loa, CUDA/Vulkan và đóng mềm cửa sổ thật. Máy thử Linux không thay thế được các bước này.
