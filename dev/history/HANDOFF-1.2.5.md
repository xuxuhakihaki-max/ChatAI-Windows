# ChatAI Windows 1.2.5 · Bước 2

**Đã hoàn thành bản dựng và kiểm thử Bước 2** · 30/12/2026

Nâng cấp từ ChatAI-Windows-1.2.4-Final.zip. Giữ định dạng lưu trữ và địa chỉ http://127.0.0.1:18186/. Giải nén vào thư mục mới, chép `models` cạnh `ChatAI.exe`, dùng lại đúng hồ sơ trình duyệt. Xem [README.md](README.md) để bắt đầu.

## Đã triển khai

- **Chế độ giọng nói** mở từ nút sóng âm. Quả cầu phản ứng theo âm lượng, có phụ đề, tắt micro, rảnh tay, X và Esc. Gửi qua luồng chat hiện có, giữ bản nháp. Câu trả lời đầy đủ và các nguồn vẫn nằm trong lịch sử chat thường.
- **Whisper tiếng Việt** chạy CPU, tách khỏi bộ chạy chat dùng CUDA tùy chọn, Vulkan hoặc CPU. Đã kèm bộ chạy whisper.cpp b5907, chưa kèm trọng số. Tải Small Q5 hoặc Base Q5 một lần, hoặc chép tệp đã có. Âm thanh truyền qua bộ nhớ tới tiến trình cục bộ. Nếu thiếu giọng Việt cục bộ, chỉ hiển thị phụ đề.
- **Mở nhanh** dùng cùng bộ xử lý cho văn bản và giọng nói. Máy chủ kiểm tra phiên, nguồn gửi và đích cho phép. Windows tìm Chrome, Zalo ở các vị trí cài đặt thông dụng. Liên kết Google và YouTube mã hóa từ khóa, ưu tiên Chrome rồi trình duyệt mặc định. Chỉ thực hiện ở lượt yêu cầu mới. Không chạy lệnh do mô hình sinh hoặc tự chạy lại khi mở lịch sử.

## Đã xác minh trên Linux x64 và Chromium

[Nhật ký 1.2.5](dev/results/final125/) · [Lệnh kiểm thử](dev/work/core125/README.md)

| Hạng mục | Kết quả |
| --- | --- |
| JavaScript | 86/86 bài cũ và 5/5 bài mới |
| Go với kiểm tra tranh chấp dữ liệu | 35/35 bài mặc định, gồm 30 bài cũ. Kiểm tra tĩnh đích Windows x64 đạt |
| Voice Mode | Qua bài giao diện với âm thanh mô phỏng, hai chế độ sáng tối, micro bị từ chối, dừng thu, tự nghe tiếp, hủy giữa lượt, tải lại lịch sử và giữ nháp |
| Whisper | Tải và kiểm SHA-256 Base Q5 thành công. Small Q5 thực sự chạy trên CPU, nhận ra câu hỏi thời tiết Hà Nội từ luồng âm thanh tổng hợp qua Chromium và máy chủ Go. Phản hồi web và AI của bài này được mô phỏng |
| Lệnh nói | Hai mẫu “Mở ứng dụng Zalo” và “Mở YouTube” được Whisper chuyển thành chữ và khớp đúng đích. Không khởi chạy ứng dụng ngoài trong bài thử |
| Auto Web Search | Hai bài giao diện đạt, ba truy vấn Internet thực trả về bốn nguồn mỗi truy vấn |
| Chat và bảng | 1.600 cặp hỏi đáp mô phỏng, CSV và TSV mỗi tệp 110.000 dòng, giữ nháp và xử lý ngắt luồng đều đạt |
| Bản dựng | Go 1.27.5, Windows x64 GUI. Kiểm tra 25 tệp bộ chạy chat, 13 tệp nhị phân Whisper và 5 cấu hình tiếng Việt. Thử trình khởi động Linux không có mô hình đạt |

## Giới hạn còn lại

- Chưa trực tiếp chạy EXE trên Windows 11, RTX 3060 12 GB, RAM 32 GB, chưa thử micro vật lý, giọng đọc Windows, mở ứng dụng thật hoặc chuyển sang trình duyệt mặc định. EXE chưa ký số.
- Một số mẫu nói rất ngắn, đặc biệt “Mở Zalo”, bị nhận sai trong thử nghiệm tổng hợp. Hãy nói rõ “Mở ứng dụng Zalo” hoặc gõ lệnh. Kết quả hai câu mẫu không đại diện cho tỷ lệ nhận đúng của mọi giọng nói.
- Đổi mô hình chat thật 5/5 là kết quả từ 1.2.4 trên CPU Linux, chưa chạy lại vì gói tách mô hình. Không thay đổi mã hoặc cấu hình GPU cho chat.

Bản bàn giao trước ở [dev/history](dev/history/). Mã xử lý lệnh trong src/quick*.go, ghi âm và giao diện trong src/ui/voice*, dịch vụ nhận giọng nói ở src/voice.go. Giữ lõi app/app.js, tránh chạy tập lệnh phục hồi 1.1 cũ.
