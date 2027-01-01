# ChatAI Windows 1.2.1 thử nghiệm

**Bàn giao ngày 28/12/2026 · Windows 11 x64 · RTX 3060 12 GB · RAM 32 GB**

Đã dừng phát triển và kiểm thử theo yêu cầu của chủ dự án. Bản này giữ nguyên mã nguồn, giao diện đã dựng và `ChatAI.exe` mới nhất tại thời điểm dừng. Không biên dịch lại khi đóng gói. Máy chủ mang định danh `ChatAI-PC-1.2.1` và đọc giao diện trong thư mục `app` khi chạy. Các thay đổi sau chặng kiểm tra máy nằm trong các tệp giao diện và mã nguồn đi kèm. Hãy giải nén toàn bộ thư mục `ChatAI`.

**Mốc tiếp tục** — Dùng phần đầu của tài liệu này làm trạng thái hiện tại. `PROMPT.txt` và phần hướng dẫn riêng cho P0.1 được viết trước các thay đổi sau đó. Bàn giao 1.2 ở cuối là bản lưu lịch sử. Các mã băm trong phụ lục chỉ áp dụng cho bản cũ. Danh sách băm của gói này nằm ở `SHA256SUMS.txt`.

## Mở trên máy Windows

1. Trong bản cũ, lưu bản thảo và xuất bản sao JSON từ **Không gian cá nhân → Sao lưu**. Thoát hẳn ChatAI cũ rồi giải nén ZIP mới vào thư mục riêng có quyền ghi, chẳng hạn `D:\ChatAI-121`. Giữ nguyên thư mục cũ.
2. Thư mục `models` trong gói để trống. Nếu đã tải mô hình ở bản cũ, sao chép các tệp GGUF tương ứng vào `ChatAI\models`, gồm cả bộ xử lý ảnh nếu có. Hoặc chọn mô hình trong ứng dụng để tải lần đầu qua Internet.
3. Mở `ChatAI.exe`. Dùng đúng trình duyệt và hồ sơ trước đây tại `http://127.0.0.1:18186`. Dữ liệu cá nhân ở IndexedDB của hồ sơ đó. Nếu lịch sử trống, kiểm tra lại hồ sơ và địa chỉ trước khi nhập bản sao lưu. Gói không chứa dữ liệu của người dùng.
4. Mở một cuộc trò chuyện và một bản thảo có sẵn để đối chiếu. Có thể thử sửa câu hỏi ở giữa hội thoại, chuyển phiên bản rồi chọn chế độ cạnh nút gửi. Mục **Kiểm tra máy** bên dưới dành cho đo hiệu năng khi cần.

Ứng dụng chạy cục bộ bằng tiếng Việt, không yêu cầu cài Python hoặc nhập khóa API. Cần giữ nguyên thư mục `engine` và `app`. Máy chưa có thư viện hệ thống cần thiết có thể phải cài Microsoft Visual C++ Redistributable x64. Chương trình chưa ký số.

## Những gì đã làm và đã xác minh trước khi dừng

| Hạng mục | Đã có | Phạm vi bằng chứng |
|---|---|---|
| P0.1 · Kiểm tra máy | Đo Mini và Vision 8B lần lượt, hủy, báo cáo JSON, trạng thái giải phóng và số đo bộ nhớ khi có | Đã chạy hai mô hình thật bằng CPU Linux. Chi tiết ở phần sau và `dev/results/p0-1/`. Chưa xác minh Windows hoặc GPU |
| P0.2 · Chấm kết quả | Các công cụ cục bộ trong `src/ui/` xử lý quy tắc phí vận chuyển, tách trường JSON, doanh thu và tồn kho nối tiếp | 4/4 tình huống qua bộ định tuyến đã dựng. Hàm phí trả 30.000, 0, 0 ở mốc 299.999, 300.000, 300.001. Dữ liệu JSON đúng kiểu. Doanh thu 540.000 đồng, tồn kho cuối 68. Xem `dev/results/p0-2/`. Đây là kết quả của các công cụ theo quy tắc, không phải điểm trí tuệ của mô hình |
| P0.3 · Bảo toàn dữ liệu | Ghi bản thảo theo giao dịch, phát hiện xung đột và lưu bản riêng. Nhập JSON 1.1 thiếu trường notebooks giữ lại bản thảo hiện có. Bản sao có trường notebooks sẽ thay thế danh sách khi khôi phục. Bỏ qua đề xuất giữ nguyên nội dung | 9/9 bài về dữ liệu và bản thảo đạt trong môi trường mô phỏng IndexedDB. Xem `dev/results/p0-3/vault.log`. Chưa thử trên hồ sơ trình duyệt Windows của người dùng |
| Phiên bản hội thoại | Sửa câu hỏi hoặc trả lời lại ở lượt trước. Giữ tối đa 24 đường hội thoại cũ và cho chuyển lại. Chỉ đường đang chọn được gửi tới mô hình | 6/6 bài xử lý phiên bản và sao lưu đạt. Xem `dev/results/chat/versions.log` |
| Cách trả lời | Trò chuyện, Gia sư, Lập trình, Viết lách, Phân tích và ba mức độ dài. Chat tạm thời có lựa chọn riêng | 4/4 bài về cấu hình, hướng dẫn, cấu trúc điều khiển và liên kết mã đạt. Xem `dev/results/chat/modes.log`. Chưa xác nhận thao tác thực tế hoặc chất lượng từng chế độ |

## Phần còn mở

- Chưa chạy EXE trên Windows 11, chưa có kết quả Vulkan, VRAM hoặc tốc độ thực tế trên RTX 3060. Chưa xác nhận đầy đủ thao tác chuột, tải tệp, hai thẻ thật, khôi phục dữ liệu và luồng sửa vùng chọn qua giao diện. Không có kết luận tương đương 99% ChatGPT hoặc Claude.
- P1 chưa có kết quả so sánh cùng đề giữa 2B, 4B, 8B và 9B. `dev/results/p1/bai-tap.jpg` là ảnh mã mẫu đã chuẩn bị. Chưa chấm ảnh, tiếng Việt có dấu, trích nguồn và hỏi tiếp trên cả bốn mô hình. Phần phân biệt Node.js với trình duyệt và luồng sửa vùng chọn còn mở.
- Khi chủ dự án yêu cầu tiếp tục, ưu tiên báo cáo máy thật và lỗi P0 còn xuất hiện. Sau đó mới làm P1. Không chạy lại các bài đã có kết quả nếu không có thay đổi liên quan. Không chạy `dev/work/patch.py` vì có thể ghi đè giao diện. Chưa thực hiện P2.

## Chi tiết công cụ kiểm tra máy P0.1

### Đo trên máy đích

1. Lưu bản thảo, sao lưu JSON riêng ở **Không gian cá nhân → Sao lưu**, rồi thoát phiên cũ. Giải nén vào thư mục mới, giữ nguyên phiên bản trước. Tiếp tục dùng đúng hồ sơ trình duyệt và địa chỉ 127.0.0.1:18186. Chỉ chỉnh dữ liệu ở một thẻ.
2. Nếu đã có trọng số, sao chép các tệp dưới đây vào thư mục models của bản mới. Bộ đo không chủ động tải. Nếu cần, mở từng mô hình bằng giao diện thông thường để tải, sau đó bấm tên mô hình và **Dừng và đổi mô hình**.
   - Mini cần `Qwen3-0.6B-Q4_K_M.gguf`.
   - Vision 8B cần `Qwen3-VL-8B-Instruct-Q4_K_M.gguf` và `mmproj-pro-F16.gguf`.
3. Mở **ChatAI.exe → Kiểm tra máy** khi không có mô hình đang chạy. Chọn **Mini 0.6B → Vision 8B** hoặc chọn riêng, bấm **Bắt đầu đo**. Nhấn **Dừng đo** để hủy. Đóng bảng không hủy lượt đo.
4. Khi đo xong, bấm **Tải báo cáo JSON** trước khi mở mô hình, đo lại hay thoát. Khi đổi sang máy khác, có thể đính kèm riêng báo cáo đo. Không cần gửi bản sao lưu cá nhân.
5. Kiểm tra từng hàng có Phase bằng ok, Released bằng true và Device ghi GPU cùng tên Vulkan. Nếu ghi CPU, chỉ xác nhận hoạt động trên CPU. Xem tên card và bộ nhớ tổng trong Cards. Nếu không có số đo, ghi riêng bộ nhớ GPU chuyên dụng trong Trình quản lý tác vụ. Ghi rõ số đo tay và số tự động.

### Phạm vi riêng của P0.1

- Riêng P0.1 giữ nguyên lõi chat, studio, IndexedDB, định dạng bản sao, tệp engine và danh mục trọng số. Các chặng sau đã sửa chat và lưu trữ như ghi ở đầu tài liệu. Phiên bản định danh máy chủ hiện là ChatAI-PC-1.2.1. Giao diện tiếp tục đọc tệp tại chỗ. Không cần Python hay khóa API.
- Máy chủ dùng POST /api/check cho lựa chọn mini, pro hoặc both. POST /api/check/cancel cần RunID hiện tại. GET /api/status bổ sung trường check. Khi đang đo, yêu cầu mở mô hình khác bị từ chối. Lệnh dừng của thẻ chat cũ không được hủy lượt đo.
- Từng mô hình được kiểm tra trên đĩa, nạp bằng chế độ tự động trong tiến trình riêng rồi dừng trước khi nạp mô hình tiếp theo. Thiếu tệp thì ghi nhận và bỏ qua. Không ghi vào chat, bản thảo hay tệp .part. Không dùng câu hỏi của người dùng. Báo cáo chỉ có thông số và trạng thái, không chứa khóa hoặc nội dung trả lời.
- Số đo VRAM tính theo MiB của toàn card NVIDIA, gồm ứng dụng khác. Lấy mẫu trước và sau khi nạp, rồi khoảng một giây một lần khi sinh. SampleMaxMiB là mức cao nhất quan sát từ sau khi nạp. Không suy ra bộ nhớ riêng của ChatAI. Giá trị trống hoặc null nghĩa là chưa đo được.
- Tệp thêm gồm src/check*.go, app/check.js, dev/work/check-report.test.cjs, dev/results/p0-1/. Các điểm tích hợp ở src/main.go, src/engine.go, app/start.js, app/start.css, app/start.html và app/index.html. Không chạy lại dev/work/patch.py.

### Kết quả riêng của P0.1

| Mục | Kết quả |
|---|---|
| Mô hình thật trên Linux CPU | Mini rồi Vision 8B, mỗi lượt 64 token. Tốc độ sinh 43,09 và 4,59 token/giây. Đã dừng cả hai. |
| Kiểm thử mới | 5 nhóm Go có kiểm tra truy cập đồng thời, 3 bài Node, 1 bài tích hợp hai mô hình đều đạt. Xem dev/results/p0-1/. |
| Windows | Đã dựng EXE GUI x64 bằng Go 1.27.5. Chưa ký số. Chưa mở trực tiếp trên Windows 11, chưa đo RTX 3060, chưa thử NVIDIA thật. |
| Trình duyệt | Kết nối tới máy chủ cục bộ bị từ chối. Chưa xác minh thao tác nút hay tải tệp trên giao diện. Đã thử hàm xuất JSON bằng kết quả tích hợp. |
| Dữ liệu | Đối chiếu nội dung tệp mã lưu dữ liệu và bản thảo với bản 1.2. Không chạy lại bài nhập hoặc khôi phục cũ. Không có dữ liệu người dùng trong gói. |

SHA-256 của ChatAI.exe 1.2.1

```text
8bcd83789b7ea8384152faf0794a40917a6157b40897aa11f8a6afa27032c934
```

---

## Phụ lục · Bàn giao gốc ChatAI Windows 1.2 thử nghiệm

**Mốc phát triển 27/12/2026 · Đóng gói phục hồi ngày 28/12/2026 · Windows 11 x64 · Tiếng Việt · RTX 3060 12 GB VRAM · RAM 32 GB**

Mục tiêu là trợ lý tiếng Việt chạy cục bộ trên PC, có trải nghiệm hội thoại, đọc tài liệu, soạn văn bản và học lập trình gần với ChatGPT và Claude. Giữ linh vật đám mây xanh và ưu tiên người mới học Python, JavaScript. Mô hình suy luận là Qwen. Chưa có số liệu chứng minh chất lượng tương đương ChatGPT hoặc Claude.

**Tình trạng bản giao.** Phiên trước bị ngắt khi đóng gói. Thư mục tạm không còn, nên bản này được phục hồi từ ZIP 1.1 và các thay đổi 1.2 đã ghi trong cuộc trò chuyện. Đã dựng lại chương trình bằng Go 1.27.5. SHA-256 của ChatAI.exe trùng chính xác mã băm đã ghi ở lượt trước. Phần giao diện và công cụ được đóng gói lại từ mã đã ghi. Không có mã băm cũ của toàn bộ thư mục để khẳng định mọi tệp trùng từng byte. Không nâng cấp thêm tính năng hoặc chạy lại kiểm thử. Nhật ký thô cũ không còn. Mục 5 ghi kết quả đã quan sát ở lượt trước.

| Việc cần làm | Mở ở đâu |
|---|---|
| Chạy ứng dụng | Giải nén toàn bộ thư mục ChatAI rồi mở ChatAI.exe |
| Tiếp tục phát triển | Đọc mục 4–6, src/BUILD.txt và dev/README.md |
| Chuyển sang đoạn chat mới | Đính kèm ZIP cùng HANDOFF.md rồi dán nội dung PROMPT.txt |
| Giữ hội thoại và bản thảo cá nhân | Không gian cá nhân → Sao lưu, lưu JSON riêng |
| Đối chiếu tệp trong bản phục hồi | SHA256SUMS.txt liệt kê SHA-256 của từng tệp trừ chính danh sách đó |

Mã SHA-256 của **ChatAI.exe** trong cả hai lượt

~~~text
49ec45b1225625a9907defeb03751b0a5767d3cb6a8ca7598f143dba242b39ce
~~~

## 1. Chạy trên Windows 11 và bảo toàn dữ liệu

1. Trong phiên cũ, mở **Không gian cá nhân → Sao lưu**. Cất tệp JSON riêng, chọn **Thoát ứng dụng** ở màn hình mô hình và giữ nguyên thư mục 1.1 dự phòng.
2. Giải nén ZIP vào thư mục mới có quyền ghi. Giữ nguyên app, engine, models và các thư mục đi kèm. Có thể chép tệp .gguf đã tải từ phiên bản cũ nếu tên và mã băm khớp src/models.json. Mô hình nhận ảnh cần cả tệp mmproj tương ứng.
3. Nhấp đúp **ChatAI.exe**. Nếu trình duyệt không mở, truy cập [127.0.0.1:18186](http://127.0.0.1:18186/). Dùng Chrome hoặc Edge với cùng hồ sơ và đúng địa chỉ cũ để thấy dữ liệu trên máy. Chỉ chỉnh sửa trong một thẻ. Nếu thiếu DLL, xem hướng dẫn Visual C++ Redistributable x64 trong HUONG-DAN.txt. Bản này chưa ký số.
4. Trên RTX 3060 12 GB và RAM 32 GB, lựa chọn được đề xuất trong giao diện là **Vision 8B → Tự động**. Chọn Mini để tải nhanh. Cần mạng khi tải mô hình lần đầu. Sau đó có thể chat ngoại tuyến. Không cần tải cả năm mô hình, cài Python, Node.js hay khai báo API key.
5. Nhìn góc trên bên phải để xem CPU hoặc GPU Vulkan. Chế độ tự động ưu tiên NVIDIA và thử chuyển về CPU nếu GPU không hoạt động. Nếu chậm hoặc thiếu bộ nhớ, đổi sang mô hình nhỏ hơn. Chưa có số đo VRAM và tốc độ thực tế trên RTX 3060.
6. Bấm tên mô hình rồi **Dừng và đổi mô hình** nếu cần. Nút **Thoát ứng dụng** ở màn hình chọn dừng máy chủ. Máy chủ có thể tự tắt sau khoảng 5 phút không nhận yêu cầu khi không nạp mô hình.

**Ba phần nên sao lưu riêng**

- **Dự án** trong ZIP gồm chương trình, mã nguồn, bộ chạy Windows, WASM, giấy phép và tài liệu. Mã của dự án có thể chuyển cho phiên AI khác mà không cần gửi dữ liệu riêng.
- **Trọng số mô hình** không đi kèm vì dung lượng nhiều GB. URL cố định theo phiên bản, dung lượng và SHA-256 nằm trong src/models.json. Sao chép riêng thư mục models của máy nếu cần dùng ngoại tuyến.
- **Dữ liệu cá nhân** ở IndexedDB trong hồ sơ trình duyệt. JSON sao lưu có thể chứa nội dung hội thoại, tài liệu, trí nhớ và bản thảo ở dạng đọc được. Giữ kín. Thao tác Khôi phục thay thế dữ liệu hiện tại. Giữ riêng ảnh và tài liệu gốc. Bản JSON không chứa điểm ảnh đã gửi.

## 2. Tính năng hiện có

### Giữ từ 1.1

| Nhóm | Khả năng |
|---|---|
| Khởi động | Chọn mô hình, hiển thị tiến độ, dừng và tiếp tục tải, kiểm tra kích thước và SHA-256, thử GPU, chuyển CPU, quay về phiên chat khi đổi mô hình |
| Hội thoại | Trả lời theo luồng, dừng, tạo lại, sao chép, dùng lại câu hỏi, tạo nhánh, tìm lịch sử, đổi tên, ghim, xóa, xuất Markdown và chat tạm thời |
| Tùy chỉnh | Giao diện sáng hoặc tối, gợi ý bắt đầu, độ dài ngắn gọn, cân bằng, chi tiết. Chế độ Nhanh hoặc Kiểm tra kỹ với hai lượt tạo câu trả lời |
| Trí nhớ và dự án | Ghi nhớ cá nhân, sửa và xóa, dạy lại bằng đáp án mẫu, tìm ví dụ liên quan, hướng dẫn chung và riêng theo dự án. Không huấn luyện lại trọng số |
| Tài liệu | Kho tài liệu, kéo thả, đính kèm, xem, bỏ chọn hoặc xóa. Đọc PDF có chữ, DOCX, TXT, Markdown, CSV, JSON và mã nguồn. Mở nguồn để xem trích đoạn |
| Hình ảnh và giọng nói | Dán hoặc gửi một ảnh JPEG, PNG hoặc WebP cho mô hình phù hợp. Nhập bằng giọng nói và đọc câu trả lời khi trình duyệt hỗ trợ |
| Tra cứu | Chủ động tìm kiếm trên Wikipedia tiếng Việt, chọn một trích đoạn và xem liên kết bài gốc |
| Viết và tính | Sửa câu trả lời, xuất Word hoặc Markdown, hiển thị Markdown, bảng, tô màu mã, tính biểu thức, tổng dãy số, đếm từ và ký tự, số dòng, tổng, trung bình và cực trị một cột CSV |
| Lưu trữ | Lưu lịch sử thường, cảnh báo xung đột giữa thẻ, sao lưu và khôi phục JSON, xóa dữ liệu. Chat tạm thời bỏ qua trí nhớ và hướng dẫn dự án |

### Bổ sung trong 1.2

| Phần | Cách sử dụng và giới hạn |
|---|---|
| Bản thảo | Mở từ thanh bên, biểu tượng bút dưới câu trả lời hoặc Mở mã. Soạn cạnh chat, mở rộng, đổi tên, đổi định dạng, xem trước văn bản hoặc HTML tĩnh |
| Lịch sử | Lưu bằng nút Lưu hoặc Ctrl+S. Giữ tối đa sáu phiên bản nội dung và ngôn ngữ trước đó. Có thể mở lại, tải tệp theo đuôi, TXT hoặc Word |
| AI hỗ trợ sửa | Chọn một đoạn hoặc dùng cả bản thảo, nhập yêu cầu, so sánh bản gốc với đề xuất rồi Áp dụng hoặc Bỏ qua. Có thể đưa lỗi chạy vào yêu cầu. Chưa xác nhận trọn luồng sửa trên mọi mô hình |
| Chạy mã | Python và JavaScript có vùng nhập theo dòng, nút Chạy hoặc Ctrl+Enter, nút dừng và kết quả. Một số câu hỏi chỉ yêu cầu đầu ra của mã số học ngắn do người dùng nhập có thể tự chạy trong Worker. Mã do AI tạo cần người dùng mở rồi chạy |
| Tính toán | Dùng decimal.js cho một số mẫu bài phần trăm, tăng giảm giá, tỷ lệ, phương trình bậc nhất. Dùng BigInt cho đổi thời gian |
| Truy xuất tài liệu | Chuẩn hóa, chia đoạn chồng nhau, ưu tiên mã định danh, xét câu trước khi hỏi tiếp, cân bằng giữa các tệp, đưa tên và trang vào ngữ cảnh. Kiểm tra thiếu số điện thoại và email bằng mẫu trên văn bản |
| Mô hình | Thêm Qwen3.5 9B vào danh mục, trình chọn và cấu hình CPU cho mô hình lớn |

Mỗi bản thảo chứa tối đa 100.000 ký tự, đầu vào chạy mã 16.000 ký tự, đoạn yêu cầu AI sửa 8.500 ký tự. HTML xem trong iframe tắt script và tài nguyên ngoài. Có thể soạn và lưu CSS, TypeScript, JSON, SQL, C++, Java và văn bản thuần. Nút chạy chỉ có cho Python và JavaScript.

## 3. Công nghệ, mô hình và API

| ID | Mô hình GGUF Q4_K_M | Tải gồm bộ ảnh nếu có | Ảnh |
|---|---|---:|---|
| pro | Qwen3-VL-8B-Instruct | 6,19 GB | Có |
| vision | Qwen3-VL-2B-Instruct | 1,93 GB | Có |
| four | Qwen3-4B-Instruct-2507 | 2,50 GB | Không |
| mini | Qwen3-0.6B | 397 MB | Không |
| nova | Qwen3.5-9B | 6,60 GB | Có, thử nghiệm |

Mức tải là kích thước các tệp, không phản ánh VRAM thực tế. Các mô hình dùng bản lượng tử hóa Unsloth và tệp mmproj F16 có tên riêng cho từng mô hình ảnh.

- **Go 1.27.5** phục vụ ứng dụng tại 127.0.0.1:18186, kiểm tra Host và Origin, quản lý llama.cpp b13731 trên cổng loopback động với khóa phiên. Luồng suy luận chính chạy cục bộ.
- **React, React DOM, JSX, CSS** cùng Inter, Lucide, Marked, DOMPurify, highlight.js, PDF.js, fflate và idb. Các mô-đun mới dùng decimal.js 10.6.0, lucide 0.577.0, fflate 0.8.2 và esbuild 0.27.2.
- **Web Worker** riêng cho mỗi lượt chạy. CPython 3.14.11 WASI dùng bộ nhớ WASM tối đa 96 MiB. QuickJS Emscripten 0.32.0 dùng 32 MiB với prompt, readline và stdin mô phỏng. Không có Node.js đầy đủ, DOM, pip hoặc npm trong trình chạy. Giới hạn đầu ra khoảng 24.000 ký tự, QuickJS ngắt khoảng 2,5 giây và khung chạy ngắt sau 5 giây kể từ khi khởi tạo. Chưa kiểm toán bảo mật độc lập.
- **IndexedDB** dùng cơ sở chatai-personal-v1, kho books, khóa user. Trường v vẫn là 1, rev phát hiện ghi đè. Các trường chính gồm chats, memory, files, projects, guidance, options và notebooks. Khi nhập bản cũ, notebooks được khởi tạo rỗng.
- **Suy luận** có cửa sổ 12.288 token, giới hạn mặc định 1.400 token sinh, một phiên, reasoning tắt. Kiểm tra kỹ gọi mô hình hai lượt. Ảnh được chuyển JPEG cạnh dài tối đa 1.280 px.

| Đường dẫn | Chức năng |
|---|---|
| GET /, /chatai.html, /local.js | Màn hình chọn, trang chat và cấu hình phiên hiện tại |
| GET /api/id, /api/status | Phiên bản, tiến độ, thiết bị và danh mục |
| POST /api/start, /api/stop, /api/exit | Nạp, dừng mô hình hoặc thoát ứng dụng |
| POST /v1/chat/completions | Chuyển tiếp đến llama.cpp theo định dạng tương thích OpenAI |
| POST /api/docx | Tạo tệp Word trên máy |
| POST /api/wiki | Tra cứu Wikipedia tiếng Việt qua MediaWiki |

Máy tính cần mạng để tải trọng số từ Hugging Face và tra cứu Wikipedia. Wikipedia nhận từ khóa khi người dùng bấm Tìm. Nhận dạng và đọc giọng nói có thể dùng dịch vụ của trình duyệt.

## 4. Bản đồ mã nguồn

Các đường dẫn tính từ thư mục ChatAI trong ZIP.

| Đường dẫn | Chức năng |
|---|---|
| ChatAI.exe | Trình khởi động Windows x64 quản lý máy chủ cục bộ và mô hình |
| ChatAI.png, app/ChatAI.png | Hai bản hình nhận diện PNG 1.254 × 1.254 px |
| HUONG-DAN.txt, HANDOFF.md, PROMPT.txt | Hướng dẫn sử dụng, tài liệu bàn giao, lời nhắn cho phiên mới |
| package.json, package-lock.json | Lệnh dựng giao diện và khóa phiên bản phụ thuộc |
| src/main.go | Điểm vào, định tuyến, phục vụ tệp giao diện và chuyển tiếp chat |
| src/download.go | Danh mục nhúng, kiểm tra dung lượng, SHA-256 và tiếp tục tải tệp .part |
| src/engine.go | Phát hiện Vulkan, tạo khóa phiên, gọi llama-server, kiểm tra sẵn sàng và chuyển CPU |
| src/tools.go | Wikipedia và tạo Word bằng ZIP, XML |
| src/platform_windows.go, src/platform_linux.go | Tích hợp hệ điều hành, trình duyệt và quản lý tiến trình |
| src/go.mod, src/app_test.go, src/BUILD.txt | Phiên bản Go, kiểm thử máy chủ, lệnh biên dịch |
| src/models.json, src/engine.json | URL, tên, dung lượng, SHA-256 của mô hình và bản kê bộ chạy |
| src/ChatAI.ico, src/chatai_windows_amd64.syso | Biểu tượng và tài nguyên Windows |
| src/desktop.jsx | Phần PC kế thừa, dự án, tra cứu, ảnh, chế độ hai lượt, trình sửa cũ, đếm và CSV |
| src/ui/plus.jsx, src/ui/widgets.jsx | Điểm xuất các mô-đun bổ sung, biểu tượng và nút dùng chung |
| src/ui/studio.jsx | Bản thảo, lịch sử, phiên bản, xuất tệp, đề xuất AI và điều khiển chạy mã |
| src/ui/code-worker.js, src/ui/prepare-python.py | Worker chạy Python và JavaScript, chuẩn bị CPython WASI |
| src/ui/numbers.js, src/ui/context.js | Tính toán, truy xuất tài liệu, phát hiện thông tin thiếu và bài hỏi đầu ra mã |
| app/start.html, app/index.html, app/start.js, app/start.css | Màn hình chọn mô hình. Máy chủ ánh xạ trang gốc và index.html sang start.html |
| app/chatai.html, app/app.js, app/local.js | Trang chat và lõi React. Máy chủ cung cấp nội dung động cho /local.js |
| app/style.css, app/desktop.css, app/plus.css | Giao diện chat, chức năng PC và khung soạn thảo |
| app/desktop.js, app/plus.js, app/code-worker.js | Ba tệp dựng bởi npm run build:ui từ mã trong src |
| app/part-2R3ESU6G.js, app/part-3F26XMCJ.js, app/pdf.worker.min.mjs | Hỗ trợ bundle, PDF.js và Worker đọc PDF |
| app/part-PTK6OI5V.js, app/part-PJLXJDKV.js, app/wllama.wasm | Giải nén và đường chạy WebAssembly kế thừa |
| app/quickjs.wasm, app/python.wasm, app/pythonlib.zip | Bộ chạy JavaScript, Python và thư viện chuẩn |
| app/cloud.webp, app/brand.webp, app/chat-192.png, app/chat-512.png, app/manifest.webmanifest, app/*.woff | Linh vật, biểu trưng, icon, thông tin trang và phông chữ |
| engine/llama-server.exe, engine/*.dll, engine/gpu/ggml-vulkan.dll | Bộ chạy llama.cpp cho Windows, thư viện CPU, xử lý ảnh và Vulkan |
| models/ | Thư mục rỗng có chủ đích. Ứng dụng đặt trọng số ở đây |
| licenses/, app/*license*.txt, engine/LICENSE-LLVM-OpenMP | Giấy phép và thông tin thành phần bên thứ ba |
| dev/baseline-1.1/, dev/work/, dev/results/ | Mã đối chiếu, tập lệnh khôi phục được, kết quả tổng hợp của phiên trước |

**Phạm vi nguồn.** Hai gói Windows cũ không có cây JSX hay TypeScript của lõi React trước khi đóng gói. Lõi hiện có ở app/app.js và các part-*.js. Mã Go, JSX, JS, CSS và Python cho phần PC và các mô-đun 1.2 được giữ ở src và app. Không kèm lịch sử Git, node_modules, bộ nhớ đệm, mã nguồn nội bộ của thư viện bên thứ ba hoặc trọng số tải rời.

**Điểm vào để tiếp tục.** Tìm gE trong app/app.js cho trạng thái React, Vo cho lượt gửi, rb cho dựng ngữ cảnh, Km cho đọc luồng, r0 cho tệp, pE và n0 cho hiển thị, i0 cho nhập bản sao, je và Hm cho lưu. Luồng xử lý đi qua công cụ trực tiếp hoặc Plus.evidence, rb, Plus.guide rồi Km. Bản thảo dùng Work.Studio và Work.Shelf. Không chạy lại dev/work/patch.py trên mã đang chỉnh vì nó ghi đè app.js từ bản 1.1.

## 5. Kết quả đã ghi ở phiên ngày 27/12

Tất cả kết quả dưới đây thuộc phiên phát triển trước. Không có lượt thử mới trong lần đóng gói phục hồi. Những tệp log và câu trả lời JSONL gốc đã mất khi thư mục tạm bị làm trống. Bộ câu hỏi nằm trong dev/work/tasks.py.

| Bản và mô hình trên CPU | Đã chạy | Khớp từ khóa | Không khớp | Không chấm tự động |
|---|---:|---:|---:|---:|
| 1.1 Mini 0.6B | 33/33 | 23 | 9 | 1 |
| 1.2 Mini 0.6B | 33/33 | 25 | 7 | 1 |
| 1.1 Vision 2B, chỉ hỏi chữ | 33/33 | 29 | 3 | 1 |
| 1.1 Instruct 4B | 31/33 | 27 | 3 | 1 |

**Khớp từ khóa không phải điểm chính xác.** Có đáp án sai vẫn chứa chuỗi cần tìm. Ví dụ, hàm tính phí vận chuyển đảo điều kiện vẫn chứa tên hàm, hai con số và return. Bài lập kế hoạch không dùng tiêu chí tự động. Giới hạn khi thử là 430 token, seed 20261227. Chỉ Mini đủ dữ liệu đối chiếu hai phiên bản. Đợt thử dừng trước hai bài cuối của 4B và trước bộ 33 bài của 8B.

| Tình huống | Mini 1.1 | Mini 1.2 |
|---|---|---|
| Vòng lặp Python có continue bỏ số 2 | 3 2 4 | 1 3 4 bằng bộ chạy Python |
| 17,5% của 840.000 | 14.700.000 | 147.000 bằng máy tính |
| Đổi 499 giờ 54 phút | 2 ngày 13 giờ 6 phút | 20 ngày 19 giờ 54 phút |
| Tệp thiếu số điện thoại quản lý | Tự thêm số điện thoại | Báo không tìm thấy trong phần chữ đã đọc |

- Bốn nhóm Go đạt ở lượt trước gồm TestEngineFiles, TestResume với năm tình huống, TestLocalRequests và TestWord. go vet đã chạy cho Linux và Windows amd64. Bản EXE là PE32+ GUI x86-64.
- Chromium và Playwright trên Linux CPU đã thử tạo bản thảo, thay đầu vào Python tiếng Việt, lưu, tải lại, mở phiên bản cũ, tải gói DOCX và xem trước HTML. Chưa mở DOCX trong Word thật. Chín trường hợp Worker gồm nhập liệu, kết quả, lỗi chủ động và ngắt vòng lặp JavaScript.
- Dữ liệu mẫu từ 1.1 đã được nhập sang 1.2, bổ sung hai phiên bản bản thảo rồi chuyển tiếp sang hồ sơ 1.2 trống. Hội thoại, trí nhớ, tệp và bản thảo có lịch sử khớp.
- Bản 1.2 tìm được mã NT-73X, lấy đúng hai giá trị 3129 và 8274 của PX-37 từ hai tệp, trả lời câu nối tiếp về nhóm Xanh. Đây chỉ là các tình huống cụ thể.
- Qwen3.5 9B đã nạp trên Linux CPU, trả lời một câu tiếng Việt về lá cây và đọc đúng chữ ChatAI trong ảnh logo. Chưa chạy bộ 33 bài trên 9B và chưa đo tốc độ GPU thật.

## 6. Phần còn hạn chế và thứ tự đề xuất

- Mini còn giải thích sai input() trong Node.js, viết điều kiện phí vận chuyển ngược, trả JSON sai trường hoặc kiểu dữ liệu, bỏ sót đơn bị hủy, nhầm tồn kho khi hỏi tiếp và trả lời sai địa lý. Bài sửa lỗi Python còn giải thích sai và thừa lời.
- Tổng một cột CSV hoạt động với số thuần. Tổng theo nhóm còn lỗi. Chưa hỗ trợ XLSX, biểu đồ tương tác, nhiều ảnh cùng lượt hoặc nguồn web ngoài Wikipedia tiếng Việt. Một số chỉ dẫn gia sư và biên tập có trong context.js nhưng chưa có bộ chọn.
- Tối đa ba tài liệu mỗi chat, 15 MB và 450.000 ký tự mỗi tài liệu, PDF có chữ tối đa 150 trang. Không có OCR tự động cho PDF quét. Trích đoạn có thể bỏ sót dữ kiện, nguồn có thể sai. Kiểm tra email và điện thoại dựa trên mẫu.
- Câu hỏi PC tối đa 6.000 ký tự. Tệp JSON nhập giới hạn 90.000.000 byte. Chưa thử dữ liệu sát giới hạn, xung đột nhiều thẻ khi mở bản thảo và mọi trường hợp thoát khi đang sửa.
- Chưa xác nhận EXE chạy trực tiếp trên Windows 11 hoặc RTX 3060 thật. Cần tách kết quả trên Linux CPU khỏi thử nghiệm hiệu năng Windows.

| Ưu tiên | Việc tiếp theo | Tiêu chí xác nhận |
|---|---|---|
| P0 | Mở bản giải nén trên Windows 11 với RTX 3060 | Thử Mini và Vision 8B, kiểm tra nhãn GPU, đổi mô hình, ghi VRAM và tốc độ |
| P0 | Chấm bằng kết quả thực | phiShip tại 299.999, 300.000 và 300.001 phải trả lần lượt 30.000, 0, 0. Kiểm tra kiểu JSON, doanh thu 540.000 và tồn kho 68 |
| P0 | Bảo toàn dữ liệu | Nhập JSON 1.1, thử lịch sử bản thảo, chat tạm thời, lỗi lưu, hai thẻ cùng sửa và bỏ qua đề xuất |
| P1 | Đánh giá các mô hình lớn | Chạy cùng đề trên 2B, 4B, 8B, 9B. Đối chiếu ảnh chụp mã, tiếng Việt có dấu, trích nguồn và câu hỏi nối tiếp |
| P1 | Cải thiện hỗ trợ học lập trình | Phân biệt môi trường Node.js và trình duyệt, thử luồng sửa vùng chọn, kiểm tra ví dụ và đầu ra |
| P2 | Mở rộng nếu chủ dự án chọn | Excel, tính theo nhóm, biểu đồ, công thức, nhiều ảnh, thêm nguồn tra cứu |
| P2 | Bảo trì và phát hành | Tách dần lõi React khỏi bundle, kiểm thử Windows tự động và ký số |

**Chuyển sang chat mới.** Đính kèm ZIP và tài liệu này, sau đó sao chép nội dung PROMPT.txt trong ZIP. Các tệp cung cấp mục tiêu, quyết định kỹ thuật và tiến độ đã ghi. Chúng không chuyển tài khoản, toàn bộ lịch sử ChatGPT hay dữ liệu riêng từ máy cá nhân.
