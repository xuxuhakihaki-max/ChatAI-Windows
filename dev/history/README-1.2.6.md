# ChatAI 1.2.6 cho Windows 11 x64

**Giọng nói tiếng Việt và điều khiển Windows** · 31/12/2026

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
- **Loa** bật hoặc tắt giọng đọc, độc lập với micro. ChatAI ghi nhớ lựa chọn. Khi micro mở, nói chen để ngắt lời hoặc bấm quả cầu. Dùng tai nghe nếu loa bị vọng. Chuyển khỏi thẻ có thể khiến micro tự tắt.
- Phụ đề hiện khi trả lời xong. Khi bật loa và có mạng, ChatAI gửi từng đoạn chữ cần đọc cho Microsoft qua edge-tts, dùng giọng **Hoài My**. Không cần khóa API. Tắt loa trước khi hỏi về nội dung riêng tư nếu muốn tránh gửi phần chữ này.
- Khi mất mạng hoặc dịch vụ lỗi, trình duyệt dùng giọng Việt cục bộ của Windows nếu có. Nếu không có giọng phù hợp, vẫn xem được phụ đề. Toàn bộ phản hồi, mã và nguồn ở trong chat.

## Lệnh bằng chữ hoặc giọng nói

| Ví dụ | ChatAI thực hiện |
| --- | --- |
| Mở Zalo · Mở Visual Studio Code | Tìm lối tắt của ứng dụng trên máy trước |
| Mở web Facebook · Mở abc.com | Mở trực tiếp bằng Chrome hoặc trình duyệt mặc định |
| Mở trang chủ NVIDIA · Mở web kiểm tra tốc độ mạng | Tìm với DuckDuckGo rồi mở kết quả HTTPS phù hợp đầu tiên |
| Phát học Python trên YouTube · Bật học Go YouTube | Mở thẳng video đầu tiên. Nếu không lấy được link, mở kết quả |
| Tìm trên YouTube học Python · Tìm trên Google thời tiết | Chỉ mở danh sách kết quả |
| Đóng tab này · Tắt tab hiện tại | Đưa cửa sổ trình duyệt phù hợp gần nhất lên trước rồi gửi Ctrl+W |
| Tắt Zalo · Đóng Chrome | Gửi yêu cầu đóng một cửa sổ đúng ứng dụng. Hãy lưu tài liệu khi được hỏi |

Gửi **một lệnh mỗi lượt**, không kèm tệp. Tên riêng có thể bị Whisper nghe sai. Hãy nói đủ tên hiển thị trong Start Menu hoặc gõ lại. Mở lịch sử, sửa câu hỏi và thử lại không tự chạy lệnh. Chỉ nhập yêu cầu mở hoặc đóng khi bạn muốn thực hiện thao tác đó.

ChatAI quét lối tắt .lnk trong Start Menu của người dùng và toàn máy. Một số ứng dụng Store, công cụ hệ thống, lối tắt chạy tập lệnh hoặc tên trùng nhau có thể bị bỏ qua. Khi không tìm thấy ứng dụng, ChatAI dùng bản web quen thuộc hoặc gửi từ khóa tới DuckDuckGo. Thêm “web” trước tên để ưu tiên trang web. Kiểm tra tên miền trước khi đăng nhập vì kết quả đầu tiên có thể thay đổi.

Khi mở web, Chrome được yêu cầu mở cửa sổ riêng. Trình duyệt quyết định có tự phát video hay cần bấm phát. Windows có thể từ chối chuyển tiêu điểm. ChatAI bỏ qua cửa sổ đang hiển thị thẻ ChatAI khi đóng, không gửi phím nếu không xác định đúng đích và không ép dừng tiến trình. Nếu chỉ còn cửa sổ ChatAI, hãy chuyển sang thẻ muốn đóng và dùng Ctrl+W.

## Dữ liệu và phần cứng

Whisper chạy CPU để dành VRAM cho mô hình chat. Chat ưu tiên CUDA tùy chọn, Vulkan rồi CPU. Mở **Kiểm tra máy** để xem thiết bị thực tế. Chưa chạy trực tiếp bản này trên Windows 11, RTX 3060 12 GB và RAM 32 GB. EXE chưa ký số.

Chế độ giọng nói chỉ xử lý âm thanh trên máy. Văn bản được lưu như chat thường trừ khi đang chat tạm thời. Auto Web Search và lệnh tìm kiếm có thể gửi từ khóa ra mạng. Nút micro nhập liệu cũ của chat chữ dùng cơ chế riêng của trình duyệt, có hộp thoại xác nhận.

Xem [HANDOFF.md](HANDOFF.md) để tra kết quả kiểm thử và [HUONG-DAN.txt](HUONG-DAN.txt) để xử lý lỗi tệp, DLL hoặc mô hình.
