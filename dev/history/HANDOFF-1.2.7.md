# ChatAI Windows 1.2.7 · 31/12/2026

Dựng từ [1.2.6](dev/history/HANDOFF-1.2.6.md). Giải nén toàn bộ, chép thư mục *models* cũ cạnh *ChatAI.exe*. Mở mô hình chat trên PC, bấm biểu tượng điện thoại, bật LAN rồi quét QR. [Hướng dẫn sử dụng](README.md) · [Mã và cách kiểm thử](dev/work/core127/README.md) · [Nhật ký](dev/results/core127/).

## Thay đổi

- LAN mặc định tắt. Bật từ trình chọn mô hình hoặc thanh công cụ. Dùng cổng 18186, lọc IPv4 riêng và card ảo. QR tạo tại chỗ, có nút sao chép link. PIN 4 số tùy chọn. Tắt PIN vẫn cần QR hoặc link bí mật.
- Phiên điện thoại gắn với IP và hết hạn sau 8 giờ. Đổi mã hoặc tắt LAN thu hồi phiên và ngắt yêu cầu đang chạy. Chỉ PC được quản trị. HTTP không mã hóa, chỉ dùng mạng riêng tin cậy.
- Giao diện dọc, phụ đề và loa trên điện thoại. Khi bật loa, chữ cần đọc được gửi tới Microsoft cho Hoài My, có dự phòng giọng Việt cục bộ. Với HTTP, ghi hoặc chọn tệp từng lượt để Whisper trên PC nhận giọng. Không nghe rảnh tay liên tục qua HTTP nội bộ. Lịch sử từng thiết bị lưu riêng.
- Lệnh vẫn chạy trên PC. Thêm cách nói “mở YouTube phát bài …”. Giữ cơ chế kiểm tra cửa sổ và đóng mềm của 1.2.6.

## Kết quả

| Hạng mục | Đã kiểm tra |
| --- | --- |
| JavaScript | 101/101, gồm 96 bài cũ |
| Go | 55/55 mặc định với -race, gồm 46 bài cũ. go vet Linux và Windows x64 đạt |
| LAN | Chuyển listener và trả về loopback, chặn sai nguồn, khóa PIN, thu hồi khi đang chat. Chromium giải mã QR, ghép đôi hai phiên, kiểm tra màn hình 320–430 px, gửi lệnh và phát MP3 |
| Giao diện cũ | 9/9 kịch bản và khởi động không mô hình. Hội thoại mô phỏng 1.600 cặp, CSV và TSV mỗi tệp 110.000 dòng |
| Mạng thật | Hoài My trả MP3, lấy link video học Python, tìm NVIDIA và Speedtest. Auto Web Search trả 4 nguồn cho mỗi truy vấn trong 3 truy vấn |
| Windows | Go 1.27.5, EXE GUI x64 chưa ký số. Bộ chat, Whisper và TTS đi kèm, không có trọng số. Xem SHA256SUMS.txt |

## Còn phải thử trên máy thật

Môi trường Linux dùng IP điện thoại giả lập, mô hình và bản chép lời giả lập, mẫu MP3 thật. Chưa chạy EXE trên Windows 11, thử Firewall, RTX 3060, Wi-Fi, micro, loa Android/iPhone hay mở và đóng cửa sổ thật. Ưu tiên xác minh các phần đó trong phiên sau.

Mã chính ở src/lan.go, src/main.go, src/ui/connect.js, src/ui/phone.js, src/ui/voice*, app/join.*, app/lan.css và app/app.js. Giữ app/app.js khi dựng. Không chạy dev/work/patch.py cũ.
