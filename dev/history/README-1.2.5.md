# ChatAI 1.2.5 cho Windows 11 x64

**Bước 2 · Giọng nói tiếng Việt và mở nhanh ứng dụng** · 30/12/2026

## Mở ứng dụng

1. Thoát bản cũ. Giải nén **toàn bộ** ZIP vào thư mục mới có quyền ghi.
2. Chép thư mục `models` cũ vào cạnh `ChatAI.exe`. Tệp phải nằm trực tiếp trong thư mục đó, ví dụ `ChatAI\models\Qwen3-0.6B-Q4_K_M.gguf`. Giữ các tệp `mmproj` nếu dùng mô hình ảnh.
3. Chạy **ChatAI.exe**, chọn **Tự động** và mở mô hình chat. Dùng lại đúng trình duyệt và hồ sơ cũ ở [127.0.0.1:18186](http://127.0.0.1:18186/) để giữ lịch sử và bản thảo.
4. Nếu chưa có mô hình chat, chọn **Tải và mở**. Không cần cài Python hay nhập khóa API.

## Nói chuyện rảnh tay

Bấm **biểu tượng sóng âm** cạnh nút gửi. Lần đầu, tải **Whisper Small** (190 MB, ưu tiên độ chính xác) hoặc **Base** (60 MB, nhẹ hơn). Nếu đã chép tệp Whisper vào `models`, ứng dụng tự nhận. Máy không có mạng có thể dùng tệp [Small Q5](https://huggingface.co/ggerganov/whisper.cpp/resolve/5359861c739e955e79d9a303bcbc70fb988958b1/ggml-small-q5_1.bin) hoặc [Base Q5](https://huggingface.co/ggerganov/whisper.cpp/resolve/5359861c739e955e79d9a303bcbc70fb988958b1/ggml-base-q5_1.bin) tải trước trên máy khác. Giữ nguyên tên tệp.

Cho phép micro, nói một câu rồi ngừng khoảng một giây. Có thể bấm quả cầu để gửi sớm. Mỗi lượt thu tối đa khoảng 29 giây.

- **Rảnh tay** tự nghe tiếp sau câu trả lời. Khi chờ quá lâu mà không có tiếng nói, bấm quả cầu để bắt đầu lại.
- **Micro** bật hoặc tắt thu âm. **X** hoặc **Esc** quay lại chat chữ.
- Giọng đọc ưu tiên tiếng Việt đã cài trên máy. Nếu trình duyệt không cung cấp giọng Việt cục bộ, ứng dụng hiện phụ đề. Xem câu trả lời đầy đủ và các nguồn trong lịch sử chat.

## Lệnh dùng được bằng chữ và giọng nói

| Câu ví dụ | Thao tác |
| --- | --- |
| Mở YouTube | Mở trang YouTube |
| Mở Chrome | Chạy Chrome. Nếu không có, mở Google bằng trình duyệt mặc định |
| Mở ứng dụng Zalo | Mở Zalo PC nếu tìm thấy ở thư mục cài đặt thông dụng |
| Tìm trên Google cách trồng cà phê | Mở kết quả Google với từ khóa đã nói hoặc gõ |
| Tìm YouTube học Python cơ bản | Mở kết quả tìm kiếm YouTube |

Dùng mỗi lệnh trong một lượt riêng, không kèm tệp. Tên riêng và câu quá ngắn có thể bị nhận sai. Hãy thử “Mở ứng dụng Zalo” hoặc gõ lại lệnh. ChatAI chỉ mở đích khớp danh sách cho phép. Chức năng mở trang ưu tiên Chrome.

## Dữ liệu và phần cứng

Whisper chạy CPU để dành VRAM cho mô hình chat. Chat ưu tiên CUDA tùy chọn, Vulkan rồi CPU. Mở **Kiểm tra máy** để xem thiết bị thực tế. Chưa chạy trực tiếp bản này trên Windows 11, RTX 3060 12 GB và RAM 32 GB. EXE chưa ký số.

Chế độ giọng nói chỉ xử lý âm thanh trên máy. Văn bản được lưu như chat thường trừ khi đang chat tạm thời. Auto Web Search và lệnh tìm kiếm có thể gửi từ khóa ra mạng. Nút micro nhập liệu cũ của chat chữ dùng cơ chế riêng của trình duyệt, có hộp thoại xác nhận.

Xem [HANDOFF.md](HANDOFF.md) để tra kết quả kiểm thử và [HUONG-DAN.txt](HUONG-DAN.txt) để xử lý lỗi tệp, DLL hoặc mô hình.
