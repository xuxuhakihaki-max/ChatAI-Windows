# ChatAI 1.3.0 WIP · 01/01/2027

Bản lưu tạm nâng từ 1.2.9. Dùng tài liệu này để tiếp tục. Giải nén toàn bộ, chép thư mục `models` cũ cạnh `ChatAI.exe`. Agent dùng Ollama tại `localhost:11434`, cần `qwen3:8b` và `minicpm-v:latest` cho Auto.

## Đã làm

- Đã biên dịch EXE Windows x64. Giữ chat llama.cpp, HTTPS LAN, Voice Mode, Whisper, Hoài My và lệnh web/tab. Đã tích hợp vòng Agent 15 bước, 4 công cụ, nhật ký, xác nhận trên PC, dừng qua Esc, nút đỏ và giọng nói. Có điều phối Ollama và yêu cầu xả mô hình khi đổi.
- Kết quả trước khi dừng gồm 94/94 Go mặc định với `-race`, 111/111 JS và 9/9 kịch bản giao diện cũ. Đổi mô hình Ollama dùng máy chủ mô phỏng. Chưa xác minh trên Windows 11 và RTX 3060 thật.

## Điểm dừng

- Đã nạp và đo Mini 0.6B trên CPU Linux, chuyển sang Vision 8B. Người dùng yêu cầu dừng khi Vision đang đo. Chưa có kết quả cuối về nhả bộ nhớ. Tiếp tục từ `TestProbeReal` trong `src/check_test.go` với `CHATAI_CHECK_ROOT` trỏ tới bộ chạy và mô hình thử riêng.
- Lần chạy mới nhất của `TestAgentBrowserOptIn` bị timeout khi nút chưa khả dụng. Kiểm tra lại chuỗi dừng rồi gửi lệnh tiếp theo giữa PC và điện thoại trong `dev/work/core130/agent_browser.py`. Voice Mode có thể ngắt khi phát hiện tiếng nói, kể cả khi Whisper nghe sai.
- Gói giữ nguyên mã và EXE hiện có. Chưa kiểm thử hay biên dịch lại khi đóng gói WIP. Phiên sau xem `README.md` và `src/BUILD.txt`. Không chạy script vá giao diện cũ.
