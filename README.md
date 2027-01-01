# ChatAI 1.3.0 cho Windows 11 x64

**AI Agent cục bộ, điều khiển PC và Voice Mode** · 01/01/2027

[Bàn giao và kết quả kiểm thử](HANDOFF.md) · [Nhật ký bản 1.3.0](dev/results/core130/)

## Mở ứng dụng

1. Thoát bản cũ. Giải nén **toàn bộ** ZIP vào thư mục mới có quyền ghi.
2. Chép thư mục `models` cũ vào cạnh `ChatAI.exe`. Tệp phải nằm trực tiếp trong thư mục đó, ví dụ `ChatAI\models\Qwen3-0.6B-Q4_K_M.gguf`. Giữ các tệp `mmproj` nếu dùng mô hình ảnh.
3. Chạy **ChatAI.exe**, chọn **Tự động** và mở mô hình chat. Dùng lại đúng trình duyệt và hồ sơ cũ ở [127.0.0.1:18186](http://127.0.0.1:18186/) để giữ lịch sử và bản thảo.
4. Nếu chưa có mô hình chat, chọn **Tải và mở**. Không cần cài Python hay nhập khóa API.

## AI Agent trên PC

Mở mô hình chat như trước, rồi dùng nút **Agent** cạnh nút LAN. Agent dùng Ollama riêng. Nó không nạp tệp GGUF từ thư mục `models` của ChatAI. Để chừa RAM và VRAM cho Agent, nên chọn **Mini** ở màn hình mở ChatAI.

1. Cài [Ollama cho Windows](https://ollama.com/download/windows) và mở Ollama. Giữ dịch vụ trên máy này, ở `http://localhost:11434`. Không cần mở cổng Ollama cho điện thoại.
2. Mở PowerShell thường và chạy hai lệnh sau để dùng Auto. Tải các mô hình cần Internet và thêm dung lượng ổ đĩa. Sau khi đã tải, các lệnh suy luận của Agent dùng dịch vụ cục bộ.

~~~powershell
ollama pull qwen3:8b
ollama pull minicpm-v:latest
ollama list
~~~

3. Chỉ khi muốn dùng hai lựa chọn còn lại, chạy `ollama pull qwen3:14b` hoặc `ollama pull qwen2.5-coder:7b`. Giữ Qwen3 8B cho bước phân loại ở mọi chế độ. Khi Ollama tắt hoặc thiếu bộ phân loại, chat cũ và đường lệnh trực tiếp vẫn dùng được. Không có công cụ nào được cấp quyền từ kết quả phân loại lỗi.
4. Thử “Bạn giúp mình xem thời gian hoạt động của máy bằng PowerShell nhé” hoặc “Mở Notepad rồi gõ Xin chào Việt Nam”. Để thử dừng, nhấn **Esc** khi Agent đang chạy, bấm **Dừng** hoặc nói “dừng lại” trong **Chế độ giọng nói** khi micro đang mở. Chọn lại **Agent** để xem nhật ký.

### Bản 1.3.0 ngày 01/01/2027

Dùng đồng bộ EXE và thư mục `app` mới. Đóng tab ChatAI cũ trên PC và điện thoại trước khi mở lại. Khi đang bật Agent mà bộ phân loại lỗi, ChatAI dừng lệnh. Lệnh nhanh khi Agent tắt chỉ có hiệu lực một lần cho đúng nội dung, trong tối đa 15 giây. Bấm **Dừng** sẽ thu hồi quyền chưa sử dụng.

Khi kết thúc, ChatAI yêu cầu Ollama nhả mô hình Agent và đối chiếu danh sách đang nạp. Trong lúc chờ, quyền điều khiển đã tắt. Nếu thấy cảnh báo, kiểm tra bằng `ollama ps`. Mô hình trò chuyện llama.cpp có phiên riêng và vẫn chạy để tiếp tục chat. Chọn dừng mô hình ở màn hình chính nếu muốn đóng phiên chat đó.

### Quyền điều khiển

- Khi mở ChatAI, Agent tắt. Gửi một yêu cầu mới bằng chữ hoặc giọng nói để tự nhận diện ý định. Có thể bật công tắc để báo sẵn sàng cho lượt kế. Công tắc không bỏ qua phân loại hoặc xác nhận. Hết tác vụ, trả lời bình thường, mất kết nối phiên hoặc bấm dừng đều ngắt quyền. Lệnh trực tiếp đơn giản như “đóng tab vừa mở” đi qua bộ xử lý 1.2.9 khi không bật trước Agent. Không dùng tin gửi lại, bản sửa, tài liệu đính kèm hay kết quả web làm lệnh Agent.
- Trong lúc Agent điều khiển PC, Voice Mode ưu tiên ngắt khi nhận ra người dùng cất tiếng. Tiếng người khác hoặc tiếng ồn đủ lớn có thể làm dừng sớm. Trong lúc phân loại, từ khóa dừng từ Whisper được xử lý trước vòng suy luận. Nếu micro bị tắt, trình duyệt tạm ngưng thu hoặc điện thoại mất mạng, dùng Esc trên PC. Lệnh dừng không thể thu hồi thao tác Windows đã nhận.
- Với lệnh từ điện thoại, mở tab ChatAI trên PC để xác nhận. Kiểm tra tên cửa sổ, nội dung và vị trí nhấp được đánh dấu. Mỗi lần cho phép chỉ dùng cho đúng một bước trong 90 giây. Không đưa mật khẩu, mã OTP hoặc thông tin thanh toán vào yêu cầu. Chọn **Từ chối** nếu chưa thấy rõ đích. Không dùng ChatAI với quyền quản trị.
- Bấm chuột, phím tắt, gõ/dán, đóng cửa sổ hoặc tab bằng Agent đều cần duyệt tay. Gửi tin, đặt hàng qua giao diện có thể cần duyệt nhiều bước. Dán dùng Clipboard khi có thể, có thể xuất hiện trong lịch sử Clipboard của Windows. ChatAI tránh ghi đè định dạng không phải chữ và chỉ khôi phục văn bản khi Clipboard chưa bị ứng dụng khác thay đổi.
- Lệnh hệ thống chỉ gồm xem phiên bản Windows, ngày giờ, thời gian hoạt động, dung lượng đĩa và ba thao tác phải duyệt gồm đưa một tệp hoặc thư mục trống ngay trong Documents vào Thùng rác, tắt hoặc khởi động lại máy. Không chạy script tùy ý, xóa đệ quy hoặc tự nâng quyền. Hãy lưu tài liệu trước khi xác nhận thao tác nguồn điện.
- Ảnh JPEG vùng cửa sổ trước và cây trợ năng chỉ được dùng trong tác vụ trên PC. Cửa sổ có thể chứa thông tin riêng. Hãy đóng nội dung nhạy cảm trước khi dùng. Ô mật khẩu và cửa sổ ChatAI nhận diện được bị chặn. Không có ảnh hoặc mã duyệt trong API Agent của điện thoại. Nhật ký nằm trong RAM, câu trả lời trong cuộc chat vẫn theo chế độ lưu của chat. Các tính năng cũ như Hoài My và tìm web vẫn có thể dùng Internet.
- Nếu đổi tiêu điểm, hiện hộp thoại hệ thống, không xác minh được thay đổi hoặc tác vụ bị lặp, Agent có thể dừng. Mở đúng cửa sổ và ra yêu cầu ngắn hơn. Dùng `ollama ps` để xem mô hình đang nạp sau khi dừng. Ngân sách lớp GPU do ChatAI ước tính theo VRAM còn trống. Chưa có số đo trực tiếp trên RTX 3060.


## Kết nối điện thoại

1. Trên PC, mở mô hình chat và vào **Chế độ giọng nói** để tải Whisper một lần nếu chưa có. Kết nối điện thoại và PC với cùng mạng riêng. PC có thể dùng cáp mạng nối cùng bộ phát Wi-Fi.
2. Bấm biểu tượng điện thoại, bật **Cho phép điện thoại kết nối (Wi-Fi LAN)** và chọn đúng card mạng. Nếu Windows Firewall hỏi, chỉ cho phép **Private networks**. Không cần tắt tường lửa.
3. Dùng Chrome trên Android hoặc Safari trên iPhone quét QR. Cũng có thể mở địa chỉ HTTPS hiển thị trên PC (ví dụ `https://192.168.1.25:18186/`) rồi nhập PIN. **Sao chép** lấy link có mã ghép đôi bí mật. Khi tắt PIN, cần QR hoặc link đầy đủ.
4. Kiểm tra đúng mạng nhà và địa chỉ IP trên PC. Lần đầu mở trên điện thoại nếu hiện cảnh báo bảo mật → bấm Nâng cao → Tiếp tục để dùng micro trực tiếp. Tên nút phụ thuộc trình duyệt. Dừng lại nếu sai địa chỉ hoặc không xác minh được kết nối. Để xác thực chứng chỉ, xem phần bên dưới.
5. Chạm nút sóng âm → **Cho phép** dùng micro → bật **Rảnh tay**. Giữ trang mở và màn hình sáng. Thử nói một câu, đợi nghe câu trả lời rồi nói chen để ngắt. Chạm quả cầu để ngắt thủ công. Tắt micro, đóng chế độ giọng nói hoặc chuyển ứng dụng để ngừng thu. Nút micro bên ô chat dùng để nhập chữ trước khi gửi.

### Nếu điện thoại vẫn chặn micro

Chấp nhận cảnh báo và cho phép micro là hai bước khác nhau. Trình duyệt có thể hỏi lại, từ chối kết nối tự ký hoặc yêu cầu chứng chỉ được tin cậy. Mở link trong trình duyệt chính, kiểm tra quyền micro trong hệ điều hành và quyền của trang. Nếu đã từ chối, cho phép lại rồi bấm **Thử lại**.

- Trên PC, mở **Nếu điện thoại vẫn chặn micro**. Tải chứng chỉ công khai `.cer`, chuyển trực tiếp từ PC của bạn sang điện thoại, kiểm tra dấu vân tay SHA-256 với PC. Chỉ cài nếu bạn tin cậy máy đó và đã xác minh tệp. Không cài chứng chỉ lạ. Bật tin cậy CA ảnh hưởng đến thiết bị. Gỡ khi không dùng nữa.
- **iPhone** — mở tệp và cài hồ sơ trong Cài đặt. Sau đó vào **Cài đặt → Cài đặt chung → Giới thiệu → Cài đặt tin cậy chứng nhận** và bật tin cậy cho đúng ChatAI LAN. [Hướng dẫn của Apple](https://support.apple.com/en-us/102390).
- **Android** — nếu máy cho phép, tìm mục **Cài đặt chứng chỉ** trong cài đặt bảo mật, chọn **Chứng chỉ CA** và tệp đã xác minh. Tên mục có thể khác theo hãng. Mở lại link trong Chrome và cấp quyền micro.
- Khi thiếu API thu âm, có thể chọn bản ghi. Khi có lỗi quyền trong Voice Mode, bấm **Dùng bản ghi** để tự chọn cách dự phòng. Hỗ trợ tệp trình duyệt đọc được như MP3, WAV, M4A dài 0,25–30 giây, tối đa 12 MB.

### Phiên và dữ liệu

- LAN mặc định tắt sau khi khởi động. Chỉ dùng mạng riêng tin cậy, không chuyển tiếp cổng 18186 ra Internet. Giữ kín QR, PIN và link vì người được ghép đôi có thể mở hoặc đóng ứng dụng trên PC. Tối đa 12 phiên, mỗi phiên gắn với IP điện thoại và hết hạn sau 8 giờ. Sau 5 lần sai trên một IP hoặc 10 lần tổng cộng, đổi mã hoặc quét QR.
- Bấm tên mô hình trên điện thoại để ngắt kết nối. **Đổi mã và ngắt các thiết bị**, đổi card hoặc tắt LAN trên PC sẽ thu hồi quyền truy cập. Nếu mất kết nối, kiểm tra Wi-Fi khách, VPN, IP và mạng riêng trong Firewall. Khi IP PC thay đổi, bật lại LAN và quét QR mới. Có thể phải cấp quyền và xác minh chứng chỉ mới.
- Lịch sử PC vẫn dùng địa chỉ cũ. Trình duyệt điện thoại lưu riêng theo thiết bị và địa chỉ. Bản HTTPS không tự thấy lịch sử hoặc bản nháp HTTP 1.2.7. Lưu lại nội dung quan trọng trên điện thoại trước khi chuyển. Chat và Whisper chạy trên PC. Loa phát trên điện thoại, giọng Hoài My cần Internet.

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
| Mở https://vnexpress.net/ | Mở đường dẫn HTTPS bằng trình duyệt trên PC |
| Đóng web · Tắt web · Đóng trang web · Đóng tab · Tắt tab | Đưa trình duyệt lên trước, kiểm tra đúng tab rồi gửi Ctrl+W |
| Đóng tab vừa mở | Chỉ tìm tab gần nhất do ChatAI mở. Nếu mất dấu, bỏ qua lệnh |
| Tắt trình duyệt · Tắt hẳn trình duyệt | Yêu cầu đóng cả cửa sổ trình duyệt đích, kể cả các tab trong đó |
| Đóng Chrome · Đóng Edge · Đóng Microsoft Edge | Đóng một cửa sổ đúng tên. Giữ cửa sổ khác và cho phép trình duyệt hỏi lưu |
| Tắt Zalo | Gửi yêu cầu đóng cửa sổ ứng dụng như các bản trước |

Gửi **một lệnh mỗi lượt**, không kèm tệp. Tên riêng có thể bị Whisper nghe sai. Hãy nói đủ tên hiển thị trong Start Menu hoặc gõ lại. Mở lịch sử, sửa câu hỏi và thử lại không tự chạy lệnh. Chỉ nhập yêu cầu mở hoặc đóng khi bạn muốn thực hiện thao tác đó.

ChatAI quét lối tắt .lnk trong Start Menu của người dùng và toàn máy. Một số ứng dụng Store, công cụ hệ thống, lối tắt chạy tập lệnh hoặc tên trùng nhau có thể bị bỏ qua. Khi không tìm thấy ứng dụng, ChatAI dùng bản web quen thuộc hoặc gửi từ khóa tới DuckDuckGo. Thêm “web” trước tên để ưu tiên trang web. Kiểm tra tên miền trước khi đăng nhập vì kết quả đầu tiên có thể thay đổi.

### Thử nhanh trên Windows

1. Mở một cuộc trò chuyện trên PC hoặc điện thoại đã ghép đôi. Gõ hoặc nói “mở YouTube”. Khi trang đã hiện, chuyển về ChatAI và nói “đóng tab vừa mở”.
2. Thử “mở web Google”, rồi “tắt web”. Để đóng toàn bộ cửa sổ vừa mở, dùng “tắt hẳn trình duyệt”. Lưu nội dung quan trọng trước khi đóng cửa sổ.
3. Khi nói tên tiếng Anh, nên nói đủ “đóng Microsoft Edge” hoặc “đóng Google Chrome”. Câu quá ngắn có thể bị Whisper nhận sai. Có thể gõ “đóng Edge” hoặc “đóng Chrome” để tránh nhận giọng. Nếu nghe chưa rõ, một số câu ngắn được nhận dạng lại trên PC nên có thể mất thêm vài giây.

ChatAI ghi nhớ một đích web gần nhất trong bộ nhớ của phiên PC, dùng chung với điện thoại. Khi mở web, một trang chuyển tiếp trên chính PC nhận diện tab trong chốc lát rồi chuyển đến trang đích. ChatAI ưu tiên Chrome, sau đó dùng trình duyệt mặc định. Nếu Edge là trình duyệt mặc định và tìm được tệp chạy, ChatAI cũng yêu cầu mở cửa sổ Edge riêng.

Nếu Windows cung cấp mã tab, ChatAI có thể chọn lại đúng tab ngay cả khi bạn vừa chuyển tab trong cùng cửa sổ. Nếu không có mã tab, ChatAI chỉ dùng phương án dự phòng khi cửa sổ được tạo riêng và tiêu đề vẫn khớp. Nếu chưa từng mở web trong phiên, “đóng tab” có thể dùng cửa sổ trình duyệt đang ở trước hoặc cửa sổ phù hợp duy nhất. “Đóng tab vừa mở” luôn yêu cầu đích đã ghi nhớ.

Nếu tab đã đóng, đã chuyển sang cửa sổ khác hoặc Windows chưa cho đưa trình duyệt lên trước, ChatAI có thể từ chối gửi phím. Chọn đúng tab rồi nhấn Ctrl+W thủ công khi cần. Lệnh đóng cửa sổ bỏ qua thẻ ChatAI nhận diện được. Windows có thể vẫn giữ tiến trình nền của trình duyệt.

## Dữ liệu và phần cứng

Whisper chạy CPU để dành VRAM cho mô hình chat. Chat ưu tiên CUDA tùy chọn, Vulkan rồi CPU. Mở **Kiểm tra máy** để xem thiết bị thực tế. Chưa chạy trực tiếp bản này trên Windows 11, RTX 3060 12 GB và RAM 32 GB. EXE chưa ký số.

Chế độ giọng nói dùng Whisper trên PC để nhận dạng âm thanh. Văn bản được lưu như chat thường trừ khi đang chat tạm thời. Auto Web Search và lệnh tìm kiếm có thể gửi từ khóa ra mạng. Trên PC, nút micro nhập liệu cũ của chat chữ dùng cơ chế riêng của trình duyệt, có hộp thoại xác nhận.

Xem [HANDOFF.md](HANDOFF.md) để tra kết quả kiểm thử và [HUONG-DAN.txt](HUONG-DAN.txt) để xử lý lỗi tệp, DLL hoặc mô hình.
