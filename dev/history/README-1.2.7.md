# ChatAI 1.2.7 cho Windows 11 x64

**Kết nối điện thoại qua Wi-Fi LAN** · 31/12/2026

## Mở ứng dụng

1. Thoát bản cũ. Giải nén **toàn bộ** ZIP vào thư mục mới có quyền ghi.
2. Chép thư mục `models` cũ vào cạnh `ChatAI.exe`. Tệp phải nằm trực tiếp trong thư mục đó, ví dụ `ChatAI\models\Qwen3-0.6B-Q4_K_M.gguf`. Giữ các tệp `mmproj` nếu dùng mô hình ảnh.
3. Chạy **ChatAI.exe**, chọn **Tự động** và mở mô hình chat. Dùng lại đúng trình duyệt và hồ sơ cũ ở [127.0.0.1:18186](http://127.0.0.1:18186/) để giữ lịch sử và bản thảo.
4. Nếu chưa có mô hình chat, chọn **Tải và mở**. Không cần cài Python hay nhập khóa API.

## Kết nối điện thoại

1. Kết nối điện thoại với cùng mạng riêng của PC. PC có thể cắm cáp mạng vào cùng bộ phát Wi-Fi. Mở một mô hình chat trên PC.
2. Trên màn hình chọn mô hình hoặc thanh công cụ trong chat, bấm **biểu tượng điện thoại**. Bật **Cho phép điện thoại kết nối (Wi-Fi LAN)**. Nếu Windows Firewall hỏi, chỉ chọn **Private networks** và bấm **Allow** trên mạng bạn tin cậy.
3. Quét QR để mở thẳng ChatAI. Hoặc mở địa chỉ hiển thị trên PC, ví dụ `http://192.168.1.25:18186/`, rồi nhập PIN 4 số. Nút **Sao chép** lấy toàn bộ link ghép đôi, bao gồm mã bí mật. Khi tắt PIN, chỉ QR và link đầy đủ còn hiệu lực để ghép đôi.
4. Điện thoại dùng mô hình đang mở trên PC. Gõ hoặc nói “mở Zalo”, “mở YouTube phát bài …”, “đóng tab” hoặc “tắt Chrome”. Thao tác diễn ra trên PC. Giọng đọc phát ở điện thoại. Bấm loa trên thanh công cụ để bật hoặc tắt.
5. Trên điện thoại, bấm tên mô hình để ngắt kết nối hoặc mở lại sau khi đổi mô hình trên PC. Trên PC, **Đổi mã và ngắt các thiết bị** thu hồi tất cả các phiên cũ. Tắt LAN để chỉ còn truy cập nội bộ trên PC. Khi khởi động lại, LAN luôn tắt.

**Micro trên điện thoại.** Cài Whisper một lần trong Voice Mode trên PC. Trình duyệt thường chặn micro trực tiếp trên địa chỉ HTTP nội bộ. Khi đó, nút micro dùng bản ghi để nhập chữ có thể sửa trước khi gửi. Trong Voice Mode, bấm **Ghi âm** hoặc **Chọn tệp** để gửi câu nói. Tùy điện thoại, trình chọn có thể chỉ cho chọn tệp sẵn có. Dùng MP3, WAV hoặc M4A mà trình duyệt đọc được, dài 0,25–30 giây và tối đa 12 MB. Có thể dùng micro trên bàn phím điện thoại. Màn hình HTTP không hỗ trợ nghe liên tục. Nếu trình duyệt chặn tự phát, chạm nút đọc dưới câu trả lời.

**Quyền truy cập.** Chỉ dùng Wi-Fi riêng tin cậy. HTTP không mã hóa dữ liệu. Không chia sẻ link, QR hoặc PIN và không chuyển tiếp cổng 18186 ra Internet. Người được ghép đôi có thể điều khiển ứng dụng trên PC. Tối đa 12 phiên, mỗi phiên tối đa 8 giờ, gắn với IP thiết bị. Sau 5 lần nhập sai trên một IP hoặc 10 lần tổng cộng, hãy đổi mã hoặc quét QR. Đổi PIN, đổi card mạng hoặc tắt LAN sẽ ngắt phiên cũ.

**Nếu không kết nối được.** Kiểm tra điện thoại không dùng mạng khách, 4G hoặc VPN. Chọn đúng card mạng trong cửa sổ LAN nếu PC có nhiều địa chỉ. Kiểm tra quyền mạng riêng của ChatAI trong Windows Firewall. Không cần tắt tường lửa. Nếu IP thay đổi, bật lại LAN và quét mã mới.

**Dữ liệu.** Lịch sử và bản nháp lưu riêng theo trình duyệt và địa chỉ truy cập. Điện thoại không tự sao chép lịch sử PC. Chat và nhận dạng Whisper chạy trên PC. Khi bật loa, chữ cần đọc được gửi đến Microsoft qua edge-tts. Nếu dịch vụ không khả dụng, trình duyệt trên thiết bị đang dùng thử giọng Việt cục bộ rồi hiển thị chữ.

## Nói chuyện rảnh tay

Bấm **biểu tượng sóng âm** cạnh nút gửi. Lần đầu, tải **Whisper Small** (190 MB, ưu tiên độ chính xác) hoặc **Base** (60 MB, nhẹ hơn). Nếu đã chép tệp Whisper vào `models`, ứng dụng tự nhận. Máy không có mạng có thể dùng tệp [Small Q5](https://huggingface.co/ggerganov/whisper.cpp/resolve/5359861c739e955e79d9a303bcbc70fb988958b1/ggml-small-q5_1.bin) hoặc [Base Q5](https://huggingface.co/ggerganov/whisper.cpp/resolve/5359861c739e955e79d9a303bcbc70fb988958b1/ggml-base-q5_1.bin) tải trước trên máy khác. Giữ nguyên tên tệp.

Cho phép micro, nói một câu rồi ngừng khoảng một giây. Có thể bấm quả cầu để gửi sớm. Mỗi lượt thu tối đa khoảng 29 giây.

- **Rảnh tay** tự nghe tiếp sau câu trả lời. Khi chờ quá lâu mà không có tiếng nói, bấm quả cầu để bắt đầu lại.
- **Micro** bật hoặc tắt thu âm. **X** hoặc **Esc** quay lại chat chữ.
- **Loa** bật hoặc tắt giọng đọc, độc lập với micro. ChatAI ghi nhớ lựa chọn. Khi micro mở, nói chen để ngắt lời hoặc bấm quả cầu. Dùng tai nghe nếu loa bị vọng. Chuyển khỏi thẻ có thể khiến micro tự tắt.
- Phụ đề hiện khi trả lời xong. Khi bật loa và có mạng, ChatAI gửi từng đoạn chữ cần đọc cho Microsoft qua edge-tts, dùng giọng **Hoài My**. Không cần khóa API. Tắt loa trước khi hỏi về nội dung riêng tư nếu muốn tránh gửi phần chữ này.
- Khi mất mạng hoặc dịch vụ lỗi, trình duyệt dùng giọng Việt cục bộ của thiết bị nếu có. Nếu không có giọng phù hợp, vẫn xem được phụ đề. Toàn bộ phản hồi, mã và nguồn ở trong chat.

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

Chế độ giọng nói dùng Whisper trên PC để nhận dạng âm thanh. Văn bản được lưu như chat thường trừ khi đang chat tạm thời. Auto Web Search và lệnh tìm kiếm có thể gửi từ khóa ra mạng. Nút micro nhập liệu cũ của chat chữ dùng cơ chế riêng của trình duyệt, có hộp thoại xác nhận.

Xem [HANDOFF.md](HANDOFF.md) để tra kết quả kiểm thử và [HUONG-DAN.txt](HUONG-DAN.txt) để xử lý lỗi tệp, DLL hoặc mô hình.
