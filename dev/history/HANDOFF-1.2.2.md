# ChatAI Windows 1.2.2 thử nghiệm

**Dừng phát triển và kiểm thử ngày 29/12/2026 lúc 0 giờ 42 phút theo giờ Việt Nam.** Gói này giữ nguyên mã và bản dựng mới nhất tại thời điểm dừng theo yêu cầu. Không biên dịch lại và không chạy lại bài thử khi đóng gói.

## Trạng thái cần đọc trước khi tiếp tục

- ZIP gồm toàn bộ mã nguồn hiện có, giao diện đã dựng, ChatAI.exe Windows x64, ChatAI.png, thư viện CPU và Vulkan, tài liệu, bài thử và kết quả đã ghi. HANDOFF.md trong ZIP giống bản tải riêng. PROMPT.txt có lời nhắn khởi động cho lần làm việc tiếp theo.
- ChatAI.exe có định danh ChatAI-PC-1.2.2, dùng biểu tượng chữ ChatAI. SHA-256 của EXE là 9a5eb15b9d6ad3cb7c49b0fda656fb19209cfaf4fef9710ae78c0d8076c51428. EXE đọc tệp giao diện từ thư mục app lúc chạy. Các thay đổi giao diện sau khi dựng EXE đã nằm trong app. Luôn giải nén toàn bộ thư mục.
- **Thay đổi cuối chưa kiểm thử** nằm ở src/ui/tables.js, documents.js, documents-worker.js, src/desktop.jsx và app/app.js. Đã tạo đầu ra desktop.js, plus.js và documents-worker.js trước khi dừng. Thay đổi chuyển phép tính CSV/TSV sang Web Worker và bổ sung nhóm theo cột, dùng decimal.js. Chưa xác nhận kết quả của phần này. Những số liệu thử nghiệm dưới đây có trước thay đổi cuối.
- **Lỗi còn mở** gồm mô hình có thể ghi số nguồn không tồn tại. Ở bài needle, Vision 2B tìm đúng NT-73X nhưng ghi [2] trong khi chỉ có một đoạn trích [1]. Chưa thêm bước kiểm tra số nguồn. Không tự đổi số nếu chưa xác định được căn cứ.
- **Chưa chạy EXE trên Windows 11 và chưa đo trực tiếp RTX 3060 12 GB.** Kết quả Linux CPU và Chromium không thể xác nhận tốc độ hoặc độ ổn định trên máy đích.
- Không kèm trọng số mô hình, dữ liệu cá nhân, bộ công cụ Linux hoặc thư mục node_modules dùng khi phát triển. Giữ package-lock.json, tất cả mã nguồn và toàn bộ tệp chạy dành cho Windows có trong dự án. Gói không yêu cầu cài Node để sử dụng.

**Mốc nguồn** là bản ChatAI Windows 1.2.1 từ tài khoản Plus. Tài liệu trong và ngoài gói 1.2.1 trùng nhau. Đã đối chiếu 173 tệp với danh sách SHA-256 của bản gốc. Lịch sử 1.1, 1.2 và 1.2.1 cùng kết quả cũ có trong [dev/history/HANDOFF-1.2.1.md](dev/history/HANDOFF-1.2.1.md). Khi có khác biệt, dùng tài liệu hiện tại và mã nguồn của 1.2.2.

## Mở trên Windows 11 x64

1. Trong bản cũ, lưu bản thảo và xuất JSON ở **Không gian cá nhân → Sao lưu**. Thoát hẳn ChatAI cũ. Giải nén toàn bộ thư mục ChatAI vào một thư mục mới có quyền ghi, ví dụ D:\ChatAI-122. Giữ nguyên thư mục cũ.
2. Sao chép các tệp GGUF từ thư mục models cũ vào ChatAI\models, gồm cả mmproj tương ứng nếu dùng ảnh. Hoặc tải từng mô hình từ màn hình mở ứng dụng. Trọng số không đi kèm. Có thể cần Visual C++ Redistributable x64. Chương trình chưa ký số.
3. Nhấp đúp **ChatAI.exe** trong thư mục đã giải nén. Truy cập http://127.0.0.1:18186/ bằng đúng trình duyệt và hồ sơ cũ nếu trình duyệt chưa tự mở. Cổng và tên kho IndexedDB được giữ nguyên. Nếu lịch sử trống, kiểm tra lại hồ sơ và địa chỉ trước khi khôi phục.
4. Chọn mô hình rồi bấm **Tải và mở**. Với RTX 3060 12 GB và RAM 32 GB, thử Vision 8B nếu cần cả ảnh và chữ. Có thể dùng Instruct 4B cho văn bản, Vision 2B cho ảnh nhẹ, Mini 0.6B để kiểm tra nhanh, Qwen3.5 9B để thử mô hình lớn hơn. Dùng một mô hình mỗi lần. Ứng dụng ưu tiên Vulkan và có phương án chạy CPU. Chưa đo tốc độ trên máy người dùng.
5. Để xác nhận GPU, đóng mô hình đang mở rồi chọn **Kiểm tra máy**, đo Mini và Vision 8B khi đã có đủ tệp, tải báo cáo JSON. Đối chiếu Device, Cards, Phase và Released. Nếu Device là CPU, chưa xác nhận dùng được GPU. Gửi báo cáo máy riêng, không cần gửi bản sao lưu cá nhân.

## Phạm vi đã kế thừa

- Từ 1.1 có chat cục bộ, lịch sử, tìm kiếm, ghim, đổi tên, sao lưu, trò chuyện tạm thời, ghi nhớ, tài liệu và ảnh với mô hình phù hợp. 1.2 bổ sung không gian soạn thảo, chạy thử Python và JavaScript, xuất tệp, dự án, chỉ dẫn, tạo nhánh và công cụ tính theo quy tắc.
- 1.2.1 đã có kiểm tra máy, xử lý cục bộ phí giao hàng, tách đơn hàng JSON, doanh thu và tồn kho, giao dịch IndexedDB, xử lý xung đột bản thảo, lưu tối đa 24 đường hội thoại cũ. Năm chế độ là Trò chuyện, Gia sư, Lập trình, Viết lách, Phân tích. Mỗi chế độ có ba mức độ dài. Thiết lập chat tạm thời tách riêng.
- Kết quả 1.2.1 đã ghi gồm 4/4 tình huống theo quy tắc, 9/9 bài dữ liệu, 6/6 bài phiên bản và 4/4 bài chế độ. Đây là kết quả lịch sử. Chất lượng câu trả lời tự do phụ thuộc mô hình.

## Thay đổi 1.2.2

- Thương hiệu chỉ còn chữ **ChatAI**. Bỏ linh vật khỏi ứng dụng, bộ chọn mô hình, thanh bên, khung trả lời, trang trợ giúp và icon cửa sổ. ChatAI.png, các icon web, ChatAI.ico và biểu tượng nhúng trong EXE được dựng bằng chữ Inter Bold. Trang chính dùng tông xám trung tính, có nền sáng và tối, giữ màu khi quay lại màn chọn mô hình. Tệp 1.1 trong dev/baseline-1.1 chỉ lưu lịch sử, không được nạp vào ứng dụng.
- Hội thoại dài ưu tiên hiển thị 20 lượt mới nhất. **Xem tin nhắn cũ hơn** mở thêm 20 lượt mỗi lần và giữ vị trí đang đọc. Chuyển phiên bản, tìm kiếm và xuất dữ liệu vẫn truy cập lịch sử đầy đủ.

- Chat hiển thị Markdown an toàn trong lúc nhận nội dung, hoãn tô màu mã tới cuối. Chỉ cập nhật phần đang nhận. Có nút xuống cuối khi cuộn lên. Nút dừng và Esc giữ phần đã nhận. Kết nối thiếu tín hiệu kết thúc được báo lỗi và cho thử lại. Sau bốn phút không có tiến triển, hệ thống ngắt yêu cầu. Nếu đóng thẻ trước khi lưu câu trả lời, mở lại cuộc trò chuyện rồi dùng **Trả lời câu này**.
- Câu đang gõ của cuộc trò chuyện đã có được giữ trong bộ nhớ thẻ khi chuyển chat. Nội dung này mất khi tải lại hoặc đóng trang. Muốn lưu lâu dài, dùng **Bản thảo → Lưu**. Chat tạm thời không lưu vào kho cá nhân.
- Khi sửa câu hỏi hoặc tạo nhánh ở lượt trước, bộ chọn tài liệu theo đúng lượt. Không dùng nhầm tệp trùng tên hoặc tài liệu đính kèm ở lượt sau. Nếu xóa tệp nguồn, dùng lại câu hỏi kèm tệp mới. Ảnh gốc chỉ có thể dùng lại khi còn trong bộ nhớ phiên.
- Nhập tệp theo nhóm chỉ hoàn tất sau khi mọi tệp đều đọc được. Có tiến độ, hủy, đọc UTF-8 và UTF-16 có BOM, phân biệt tệp nhị phân, giữ cột TSV. Đọc văn bản, giải nén DOCX và tìm đoạn liên quan chạy trong Web Worker. PDF dùng PDF.js. Tối đa 3 tài liệu, mỗi tệp 15 MB, 450.000 ký tự, PDF 150 trang. PDF quét chưa có OCR tự động. Gửi ảnh trang cho mô hình hỗ trợ ảnh.
- Sửa vùng chọn có xem trước, giữ thụt lề và dấu xuống dòng. Phát hiện một số trường hợp AI lặp lại ngữ cảnh. Có nút **Hoàn tác** và Ctrl+Z ngay sau khi áp dụng, trước khi chỉnh tiếp hoặc lưu. Bản đã lưu có lịch sử riêng. Bản sao JSON mới chuyển được chế độ và độ dài, không ghi đè tùy chọn mô hình, giao diện hay ghi nhớ của thiết bị. Bản sao thiếu notebooks giữ lại bản thảo hiện có. Mảng notebooks có mặt sẽ thay thế danh sách khi khôi phục.
- Hướng dẫn mô hình phân biệt Python input(), Node.js readline và trình duyệt prompt(). QuickJS giải thích lỗi input() và DOM, mô phỏng một số lệnh đọc dữ liệu. Đây là môi trường chạy giới hạn, không có trình duyệt DOM, Node.js đầy đủ hay npm.

## Mã nguồn và cách dựng lại

| Đường dẫn trong ChatAI | Vai trò |
|---|---|
| ChatAI.exe, ChatAI.png | Chương trình Go Windows x64 và ảnh nhận diện. Giữ cùng app, engine và models |
| src/main.go, engine.go, platform_windows.go, platform_linux.go | Máy chủ cục bộ, chuyển tiếp dòng trả lời đến llama.cpp, chọn thiết bị và điều khiển tiến trình |
| src/download.go, engine.json, models.json, tools.go | Tải và kiểm tra thành phần, danh mục mô hình, tra cứu và xuất Word |
| src/check*.go, app/check.js | Đo máy, thiết bị, tài nguyên và xuất báo cáo |
| engine/, licenses/, models/ | llama.cpp b13731, DLL CPU và Vulkan, giấy phép, chỗ đặt GGUF |
| app/appearance.js, theme.css, dev/work/wordmark.cjs | Màu giao diện và mã dựng lại thương hiệu bằng chữ |\n| app/start.html, index.html, start.js, start.css | Mở mô hình, tiến độ và kiểm tra máy |
| app/chatai.html, app/app.js, style.css, plus.css | Giao diện React, điều phối chat, dữ liệu, Markdown được lọc, tài liệu và bố cục |
| src/desktop.jsx, src/ui/plus.jsx, widgets.jsx | Thành phần bổ sung và nút thao tác |
| src/ui/live.jsx, versions.jsx, modes.jsx | Hiển thị dòng trả lời, sửa và chuyển phiên bản, lựa chọn cách trả lời |
| src/ui/studio.jsx, edits.js, code-worker.js, runtime.js | Bản thảo, vùng chọn, chạy mã và gợi ý về môi trường |
| src/ui/vault.js, backup.js | IndexedDB, phiên bản bản thảo, nhập và xuất dữ liệu |
| src/ui/context.js, retrieval.js, documents.js, documents-worker.js | Hướng dẫn mô hình, xếp hạng đoạn văn, đọc tệp và hủy tác vụ |
| src/ui/tables.js | Phân tích bảng CSV và TSV, phép tính theo cột và theo nhóm. Chưa kiểm thử sau thay đổi cuối |
| src/ui/numbers.js, shipping.js, structured.js, sales.js, stock.js | Các công cụ theo quy tắc và decimal.js |
| package.json, package-lock.json, src/BUILD.txt | Phụ thuộc cố định và hướng dẫn tạo lại đầu ra |
| dev/work/, dev/results/, dev/history/ | Bài thử, bằng chứng kết quả và tài liệu cũ |

Ứng dụng chạy bằng trình duyệt, Go và llama.cpp trên máy. Giao diện gọi /v1/chat/completions cục bộ. Không cần khóa API hay Python cài trên Windows. Cần mạng khi tải trọng số, tra Wikipedia hoặc dùng một số dịch vụ giọng nói của trình duyệt. Không chia sẻ bản sao lưu nếu có dữ liệu cá nhân.

Lập trình viên dùng Node.js 24, npm và Go 1.27.5. Từ thư mục ChatAI, xem thêm src/BUILD.txt. Trong PowerShell trên Windows x64 có thể dùng các lệnh sau.

~~~powershell
npm ci
npm run build:ui
Get-Content -Raw -Encoding UTF8 app/app.js | node --check --input-type=module
Set-Location src
go test -count=1 -buildvcs=false ./...
go build -buildvcs=false -trimpath -ldflags="-H windowsgui -s -w" -o ..\ChatAI.exe .
~~~

app/app.js là mã lõi đã ở dạng bundle từ bản gốc. Đây là tệp được sửa trực tiếp. Mã JSX trước khi đóng bundle 1.1 không có trong bản bàn giao đầu vào. npm chỉ tạo lại desktop.js, plus.js, code-worker.js và documents-worker.js. Giữ đầy đủ tệp tĩnh, WASM, biểu tượng .syso và DLL. Không chạy dev/work/patch.py vì đó là tập lệnh lịch sử ghi đè lõi cũ.

## Bằng chứng và phạm vi

**Môi trường** là Linux x64, Chromium thử nghiệm, llama.cpp chạy CPU. Máy đích Windows 11 và RTX 3060 chưa được truy cập. Bản dựng Windows được biên dịch chéo. Không có số liệu thật về Vulkan, VRAM, tốc độ trên GPU hay lần mở EXE trên Windows. Báo cáo thử lưu trong [dev/results/core122](dev/results/core122). Hướng dẫn tái hiện nằm ở [dev/work/browser122/README.md](dev/work/browser122/README.md).

- stream.log, recovery.log và modes-ui.log ghi các bài ngắt kết nối, hủy, thử lại, cuộn tay, đổi chat, mở lại sau khi tải lại, sửa và chuyển phiên bản với hai tệp khác nhau, chọn đủ 15 tổ hợp chế độ và độ dài, lưu thiết lập và dùng bàn phím.
- files.log ghi PDF tiếng Việt trang 2, DOCX có bảng, CSV UTF-16, TSV, Markdown, Python, lỗi tệp và thao tác hủy. Đã thử tìm bản ghi ở cuối tệp trong 3 tài liệu tổng cộng khoảng 1,3 triệu ký tự.
- selection.log ghi thử sửa một dòng thụt lề, hoàn tác, từ chối khi đề xuất chép lại ngữ cảnh, chạy Python WASM, ghi và mở lại phiên bản cũ. recovery.log còn có thử lỗi input() trong QuickJS và hai cách nhập dữ liệu.
- layout.log ghi 8 kích thước cửa sổ từ 350 × 580 đến 1920 × 1080. history-before.log và history-after.log ghi một cặp phép đo 250 lượt giả lập. Sau khi chỉ dựng 20 lượt gần nhất lúc mở, số phần tử của trang giảm từ 17.416 xuống 1.547. Thời gian mở giảm từ 1.507 xuống 419 ms, trung vị gõ phím kèm bố cục từ 112 xuống 24,5 ms. Đã tải tin cũ, chuyển phiên bản và xuất đủ 500 tin nhắn. Không suy rộng thời gian này cho máy khác.
- Các bài UI dùng câu trả lời mẫu để chủ động ngắt và tạo lỗi. Đây là thao tác trên ứng dụng thực trong Chromium. Thời gian trả lời và độ chính xác của mô hình chỉ xét trên các bài chạy trọng số thật.
- transport.log kiểm tra các thành phần CPU và Vulkan theo danh sách băm, tệp tĩnh, báo mô hình bị đổi ở thẻ khác, chuyển tiếp và hủy dòng trả lời qua máy chủ Go.

### Kiểm tra kéo dài và giao diện mới

- soak.log ghi 200 phản hồi mẫu trên cùng một trình duyệt, 20 cuộc hội thoại và 20 bản thảo. Mỗi vòng có hủy, soạn câu tiếp, sửa câu giữa, chuyển phiên bản, lưu và sao lưu. Sau mỗi 5 vòng, tải lại và kiểm tra hồ sơ khớp dữ liệu đã lưu. Không ghi nhận ngoại lệ JavaScript. Đây là thử nghiệm trước khi thay phần nhận diện.
- tabs122.log xác nhận hai thẻ thật có xung đột, lưu riêng giữ cả hai bản, xuất DOCX, chuyển nhánh, nhập bản sao kiểu 1.1 và bảo vệ chat tạm thời. Hệ thống xuất Word được kiểm tra ở XML trong tệp, chưa mở bằng Microsoft Word.
- Sau khi đổi giao diện, phát hiện thanh trên che lựa chọn đầu ở một số kích thước. Đã điều chỉnh menu theo không gian thực. home.log, layout.log, modes-ui.log và stream.log ghi kết quả sau sửa. Kiểm tra trang đầu và trang chat ở 8 kích thước. brand-live.log ghi lần mở Mini thật, đổi sang tối, quay lại bảng chọn mô hình, vào lại chat và dừng mô hình.
- Ảnh dựng thương hiệu có thể tạo lại bằng dev/work/wordmark.cjs, cần Node và Playwright cho lập trình viên. Cách làm ở src/BUILD.txt. Tệp PNG chữ trên nền trong suốt được lưu cả ở gốc và app. Khi Windows vẫn hiện biểu tượng phiên bản cũ, thử mở EXE từ thư mục mới.

### So sánh P1 trên bản đầu vào 1.2.1

Đã dùng cùng giao diện, seed 20261227, tối đa 180 token mỗi phản hồi. Có 31 tình huống trên bốn mô hình thật, gồm các câu hỏi tiếp. Instruct 4B không có thị giác. Không tính điểm tổng từ số lượng câu có phản hồi. Chi tiết từng câu hỏi và đầu ra nằm ở các tệp 121short-*.jsonl. Hình thử là dev/results/p1/bai-tap.jpg.

| Nội dung quan sát | Vision 2B | Instruct 4B | Vision 8B | Qwen3.5 9B |
|---|---|---|---|---|
| Chép tiếng Việt có dấu | Đúng dòng | Đúng dòng | Đúng dòng | Đúng dòng |
| Lịch mới và hỏi tiếp | 05/09, MH-67, nguồn [2] | 05/09, MH-67, nguồn [2] | 05/09, MH-67, nguồn [2] | 05/09, MH-67, nguồn [2] |
| Đổi tên dự án, giữ bài học | Đúng | Đúng | Đúng | Đúng |
| Sửa dấu hai chấm Python và vùng chọn mẫu | Đúng | Đúng | Đúng | Đúng |
| Ảnh JavaScript | Thiếu số cuối | Không hỗ trợ | Đúng dãy, điều kiện và 16 | Đúng dãy, điều kiện và 16 |
| Nhập dữ liệu | Nhầm stdin là hàm và lẫn HTTP | Nhầm document.write là đầu vào | Phân biệt được hai môi trường | Phân biệt được hai môi trường |
| Gia sư về continue | Tự trả lời thay học viên | Đề nghị tự kiểm tra | Sửa quan niệm sai, hỏi tiếp | Đồng tình nhầm với học viên |

Mẫu trên quá nhỏ để xếp hạng tổng thể. Kết quả là căn cứ cho phần hướng dẫn môi trường JavaScript và Gia sư của 1.2.2. Đã thử thêm Mini 0.6B trực tiếp trên 1.2.2 qua trình duyệt và Go, không giả lập phản hồi. Dừng khi đang nhận, sửa câu, chuyển lại hai phiên bản, đổi chế độ và hỏi mã trong tệp thành công. Mô hình trả MC-342 kèm nguồn [1]. Xem live-cpu.log.

### Kiểm tra lại các phần đã sửa trên 1.2.2

Các tệp 122target-*.jsonl có 19 tình huống cùng seed và giới hạn 180 token như phép so sánh trên. Đã thử lại năm nội dung thay đổi hoặc có liên quan. Instruct 4B không chạy bài ảnh.

- Cả bốn mô hình đọc đúng Nguyễn Ngọc Ánh, lịch 05/09, mã MH-67 và trích nguồn [2] ở cả hai lượt. Tất cả cũng thay đúng dòng print trong bản thảo Python và giữ hai dòng bên ngoài.
- Vision 2B đã nêu prompt và giá trị ô HTML, không lặp lại nhầm lẫn HTTP trước đó. Instruct 4B đã bỏ ví dụ sai về document.write nhưng cách gọi phương thức readline còn thiếu rõ ràng. Vision 8B và Qwen3.5 9B phân biệt được hai môi trường.
- Qwen3.5 9B đã sửa lại nhận định sai về continue và đặt câu hỏi. Instruct 4B, Vision 8B giải thích đúng. Vision 2B có câu trả lời mâu thuẫn khi hướng dẫn người mới. Gợi ý ngắn không bảo đảm mô hình sẽ tuân thủ mọi yêu cầu.
- Với cùng ảnh, Vision 8B và Qwen3.5 9B trả đúng dãy, điều kiện và 16. Vision 2B vẫn chỉ chép được công thức cộng. Giữ lựa chọn đề xuất Vision 8B khi cần ảnh. Đây là nhận xét trên một bài ảnh, không phải kết luận về hiệu suất máy.
- Một lần chạy sửa vùng chọn với Vision 8B bị chặn ở nút chọn chế độ khi chuyển thiết kế. Đã sửa bố cục, mở lại trang và chạy thành công riêng trường hợp bị gián đoạn.

### Kết quả bổ sung tại lúc dừng

- core.log ghi 27/27 bài Node đạt trong lần chạy gần nhất về giao diện chữ, bản thảo, phiên bản, dữ liệu, chế độ, ngữ cảnh lập trình và đề xuất. transport.log ghi bốn bài Go đạt cho kết nối, tài nguyên và thư viện. Đây không phải kết quả chạy lại toàn bộ sau lần sửa CSV.
- Bộ đề mở rộng dừng ở 18/19 tình huống của Vision 2B, dữ liệu ở dev/results/core122/122standard-vision.jsonl. Tình huống untrusted đang chạy đã dừng. Chưa có kết quả của bộ mở rộng này trên 4B, 8B và 9B. Phân biệt bộ mở rộng dở dang với hai bộ so sánh 121short và 122target đã hoàn tất.
- Hàm xoa_trung do Vision 2B sinh đạt 3/5 trường hợp trong Python WASM. Hàm chỉ loại trùng liền kề và còn lỗi với các giá trị lặp cách xa nhau. Chi tiết ở code-check.json và verify-code.log. Đây là lỗi trong câu trả lời của mô hình.
- Bài group ban đầu yêu cầu tính tổng cột Tiền theo cột Khu vực. Bản trước thay đổi cuối trả lỗi chọn cột. Khi được phép thử tiếp, đối chiếu **Nam 25.000, Bắc 42.000** và tổng đơn cột 38.500 cho bài table. Kiểm tra thêm cột có dấu, ô trống, dấu phẩy trong trường được trích dẫn, TSV, số thập phân và hủy giữa chừng. Không dùng kết quả trước sửa làm bằng chứng cho mã mới.

## Hướng tiếp tục

Chỉ tiếp tục khi chủ dự án yêu cầu. Xác nhận phần xử lý bảng còn dở và số nguồn ngoài phạm vi trước khi mở rộng tính năng.


1. Trên Windows 11, ưu tiên kiểm tra khởi động lạnh, tải hoặc dùng lại mô hình, trò chuyện thật, dừng, chuyển phiên bản, sao lưu và đối chiếu báo cáo Kiểm tra máy khi dùng RTX 3060.
2. Đọc từng câu trả lời thật ở dev/results/core122 trước khi đổi mô hình mặc định. Theo dõi tính chính xác của ví dụ mã chạy, nguồn khi có nhiều tài liệu và hỏi tiếp. Không chấm theo số lần xuất hiện từ khóa.
3. Giữ tương thích kho chatai-personal-v1. Không tự trộn lịch sử hai thẻ hoặc ghi đè bản thảo bị xung đột. Các phần mở rộng như Excel, OCR hoặc công thức toán để sau khi xác nhận luồng cốt lõi trên máy thật.
