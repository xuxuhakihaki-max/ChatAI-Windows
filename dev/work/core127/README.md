# Dựng và kiểm tra 1.2.7

Thực hiện trong bản sao mã nguồn. Người dùng bản ZIP chỉ cần làm theo README ở thư mục gốc. Xem thêm [1.2.6](../core126/README.md) để phục dựng TTS và chạy các thử nghiệm trực tuyến tùy chọn.

## Mã và cơ chế kết nối

- src/lan.go quản lý listener và ghép đôi. PC dùng loopback cổng 18186, đổi sang 0.0.0.0 cùng cổng khi bật. Chỉ nhận thiết bị trong mạng con của IPv4 riêng đã chọn. Kiểm tra cả địa chỉ máy nhận, địa chỉ nguồn, Host và Origin. Tắt LAN, đổi card, đổi mã hoặc mất card làm mất hiệu lực quyền cũ. Các lệnh đã chuyển tới Windows có thể đã được thực hiện trước lúc thu hồi.
- src/ui/connect.js tạo QR tại chỗ bằng qrcode-generator và gọi API quản lý chỉ dành cho PC. Mã trong fragment được trang ghép đôi xóa khỏi thanh địa chỉ. Với HTTP, không có bảo mật đường truyền. Chỉ dùng khi tin cậy thiết bị cùng mạng. PIN hoặc QR là hai cách đăng nhập độc lập. Tắt PIN vẫn bắt buộc link đầy đủ.
- app/join.html và app/join.js kiểm tra phiên, chờ PC mở mô hình rồi chuyển sang cùng app/chatai.html. Không cho điện thoại gọi API quản trị, cài Whisper hay mở hoặc dừng mô hình.
- src/ui/phone.js, voice.jsx và voice-audio.js giải mã âm thanh bằng trình duyệt. Chỉ PCM 16 kHz mono được gửi để Whisper trên PC nhận giọng. Voice Mode và chat chữ phát âm thanh ở thiết bị gửi câu hỏi. Khi phát trực tuyến, văn bản cần đọc được gửi tới Microsoft. HTTP trên LAN thường không có getUserMedia và AudioWorklet. Dùng bản ghi từng lượt. Lịch sử và bản nháp trong IndexedDB tách theo origin và thiết bị.
- app/app.js là lõi dạng bundle đã chỉnh trực tiếp. Giữ nguyên khi dựng lại các mô-đun. Không chạy dev/work/patch.py.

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
python dev/work/core127/run_ui.py --out ../results127 voice126_ui voice_ui web_final web_layout composer stream_ui table_csv_large table_large extended_chat:1500:100
cd src
CHATAI_LAN_UI=1 go test -race -mod=vendor -count=1 -buildvcs=false -v -run TestLANBrowserOptIn
cd ..
~~~

Bài LAN dùng máy chủ Go, hai trình duyệt điện thoại giả lập và một phiên PC. Địa chỉ LAN được mô phỏng trên loopback trong tệp _test.go. Mô hình, nhận giọng và phản hồi TTS được mô phỏng, giải mã QR và phát MP3 dùng thư viện thật. Lệnh tới trình xử lý Linux nên không mở ứng dụng Windows. Bài mặc định TestLANLiveBindAndRestore kiểm tra chuyển listener thật trên cổng tạm. Bài TestLANCancelLiveChat kiểm tra hủy luồng khi đổi mã.

Kiểm tra bản phân phối sạch, không có node_modules và models, bằng lệnh sau.

~~~sh
python dev/work/core127/check_release.py --no-models
~~~

## Kiểm tra thủ công còn lại

Dùng mạng nhà riêng với Windows 11, RTX 3060 và điện thoại Android hoặc iPhone. Xác nhận IP, quyền mạng riêng trong Firewall, quét QR, PIN, mất Wi-Fi, đổi mã, tắt LAN. Kiểm tra bàn phím ảo, bộ ghi âm và codec từng máy, giọng Việt cục bộ khi mất mạng. Thử mở Zalo, mở video học Python, đóng tab thử và đóng ứng dụng có bản nháp để xác nhận đúng cửa sổ và hộp thoại lưu.
