# ChatAI 1.2.4 · Windows 11 x64

**ĐÃ HOÀN THÀNH DỰ ÁN** · 30/12/2026 · Gói tách mô hình

## Chạy lần đầu

1. Thoát phiên ChatAI cũ. Giải nén **toàn bộ** ZIP vào một thư mục mới có quyền ghi.
2. Chép thư mục `models` đã giữ lại vào cạnh `ChatAI.exe`. Ví dụ đường dẫn đúng là `ChatAI\models\Qwen3-0.6B-Q4_K_M.gguf`. Giữ nguyên cả tệp `mmproj` nếu dùng mô hình ảnh.
3. Mở **ChatAI.exe**, chọn **Tự động**, chọn mô hình đã chép rồi bấm **Mở**. Nếu thiếu mô hình, bấm **Tải và mở** khi có Internet. Chat cục bộ không cần khóa API hay cài Python.
4. Để dùng lại lịch sử và bản thảo, mở [ChatAI trên máy](http://127.0.0.1:18186/) bằng đúng trình duyệt và hồ sơ cũ. Giữ nguyên dữ liệu trang.

## Thử tìm kiếm web

Hỏi “Thời tiết Đồng Nai hôm nay thế nào?”. Bấm **Đã tìm kiếm trên web** để xem truy vấn. Rê chuột lên thẻ trích dẫn để xem tiêu đề, bấm thẻ để mở bài trong tab mới. Bấm **Nguồn** để xem danh sách và **Esc** để đóng. Nếu mất mạng, câu trả lời cục bộ có nhãn riêng. Thêm “không tra web” để giữ câu hỏi trên máy.

## Kiểm tra máy

CPU và Vulkan đã có sẵn. Nếu muốn dùng CUDA, thoát ứng dụng và chạy `Them-CUDA.cmd` khi có Internet. Vào **Kiểm tra máy** để xem bộ xử lý thực tế và tốc độ. EXE chưa ký số.

Bản này đã biên dịch cho Windows x64. JavaScript đạt 86/86, Go đạt 30/30 và tìm web thật đạt 3/3. Chưa chạy trực tiếp trên Windows 11 với RTX 3060 12 GB, RAM 32 GB. Xem [HANDOFF.md](HANDOFF.md) để biết phạm vi kiểm thử và [HUONG-DAN.txt](HUONG-DAN.txt) để tra cứu thêm.
