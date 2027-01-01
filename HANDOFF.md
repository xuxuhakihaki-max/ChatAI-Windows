# ChatAI 1.3.0 · Windows x64 · 01/01/2027

Bản phát hành từ ChatAI-Windows-1.3.0-WIP.zip. Tài liệu gốc nằm trong [dev/history](dev/history/HANDOFF-1.3.0-WIP.md).

## Mở trên máy Windows 11

1. Đóng ChatAI cũ, giải nén ZIP vào thư mục mới và chép thư mục `models` cũ cạnh `ChatAI.exe`. Giữ cả tệp `mmproj` cho Vision và các tệp Whisper đang dùng. Không cần cài Python hay nhập khóa API.
2. Mở EXE bằng tài khoản thường, chọn Mini để thử. Dùng lại đúng hồ sơ trình duyệt và địa chỉ `http://127.0.0.1:18186/` để đọc lịch sử và bản thảo. Dùng nguyên bộ EXE và giao diện của bản này.
3. Agent Auto cần Ollama trên PC tại `localhost:11434` và hai mô hình riêng `qwen3:8b`, `minicpm-v:latest`. Xem [README](README.md) để cài nếu thiếu.

## Đã chốt

- Agent chờ kết thúc tác vụ cũ khi bấm Dừng. Đã kiểm tra dừng rồi gửi tiếp cả từ PC lẫn điện thoại. Voice Mode có thể ngắt khi phát hiện người nói, kể cả khi Whisper nghe sai.
- Khi đã bật Agent, lỗi phân loại sẽ chặn thao tác. Lệnh nhanh thông thường gắn với đúng lượt, đúng nội dung, hiệu lực một lần tối đa 15 giây. Dừng hoặc đổi chế độ sẽ thu hồi quyền. Bước nhạy cảm vẫn cần người dùng trên PC duyệt, có kiểm tra hạn 90 giây khi nhận xác nhận.
- Chặn điều khiển khi ChatAI chạy với quyền nâng cao hoặc không xác minh được quyền. Không chụp khi thiếu thông tin xác minh ô nhập. Chặn ký tự điều khiển đổi hướng chữ trong đích và nội dung thao tác.
- Khi hủy, ChatAI dùng yêu cầu độc lập với tác vụ vừa dừng để gửi `keep_alive: 0` và kiểm tra `/api/ps`. Nếu chưa xác nhận nhả mô hình cũ, không chuyển sang mô hình Agent khác. Thoát ứng dụng có thời gian chờ dọn dẹp hữu hạn. Dừng Agent không tự tắt mô hình chat đang dùng.

## Bằng chứng kiểm thử

| Phép thử | Kết quả |
| --- | --- |
| Go mặc định với `-race` | 101/101 đạt. Có 7 bài mới. Các bài cần môi trường riêng tách khỏi tổng này. |
| JavaScript | 113/113 đạt, gồm 2 bài mới. |
| Chromium và HTTPS LAN mô phỏng | Đạt bài Agent với giao diện PC, điện thoại, phê duyệt, Esc, Dừng hai chiều, lệnh nhanh và ngắt bằng âm thanh tổng hợp. |
| Mini 0.6B → Vision 8B thật | Cả hai trả đủ 64 token, `Released=true`. Đỉnh RSS lấy mẫu lần lượt 2.001,3 MiB và 6.645,1 MiB. Không thấy chạy chồng nhau khi lấy mẫu mỗi 50 ms. Cuối bài còn 0 tiến trình mô hình. |
| Hủy khi Vision 8B đang đo | Đạt với `-race`. Tiến trình thoát sau 169 ms trong lượt đo này. Không còn `llama-server`. |
| Ollama mô phỏng | Đạt các tình huống đổi mô hình, hủy yêu cầu, chờ nhả khi thoát và chặn tái sử dụng khi chưa xác minh. |
| Windows | Biên dịch chéo EXE GUI PE32+ x64 và bộ test Windows. `go vet` đạt trên đích Linux và Windows amd64. |

Các phép đo mô hình dùng Linux x64, CPU, llama.cpp b13731 và GGUF đã đối chiếu SHA-256. RSS là RAM của tiến trình. Chưa đo VRAM trên RTX 3060, chưa chạy EXE và thao tác cửa sổ thật trên Windows 11 hoặc thử Ollama thật. Giữ kết quả Whisper 6/6 và các kịch bản cũ từ bản bàn giao, không chạy lại các phần đó.

Xem [nhật ký](dev/results/core130/) và [cách chạy lại bài thử](dev/work/core130/README.md). Trên máy thật, có thể theo dõi `ollama ps` và `nvidia-smi` trước và sau khi bấm Dừng. GPU còn có thể được dùng bởi phiên chat, Windows hoặc ứng dụng khác.
