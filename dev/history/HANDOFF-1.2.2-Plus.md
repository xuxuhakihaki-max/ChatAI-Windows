# ChatAI Windows 1.2.2 · Bản lưu công việc tại Plus

**Dừng lúc 22 giờ 25 ngày 29/12/2026, giờ Việt Nam.** Chủ dự án yêu cầu dừng phát triển, dừng thử và đóng gói trực tiếp. Đây là trạng thái hiện có tại thời điểm dừng. Tài liệu này thay cho chỉ dẫn cũ trong PROMPT.txt. Bản bàn giao từ Business được lưu nguyên văn tại [dev/history/HANDOFF-1.2.2.md](dev/history/HANDOFF-1.2.2.md).

## Bản nào sẽ chạy khi mở

**ChatAI.exe trong gói là bản Windows x64 1.2.2 đã có từ Business.** Định danh máy chủ là `ChatAI-PC-1.2.2`. Giữ nguyên tệp này theo yêu cầu đóng gói trực tiếp. Không dựng lại EXE, không chạy thêm bài thử sau lệnh dừng. Chữ Plus trong tên tệp dùng để phân biệt bản lưu. Chưa phát hành bản 1.2.3.

| Thành phần | Trạng thái thực tế trong ZIP |
|---|---|
| Giao diện trong `app/` | Đã cập nhật. EXE đọc các tệp này khi chạy. Bao gồm xử lý bảng, xóa tệp, kiểm tra nguồn và sửa màn chọn mô hình. Phải dùng cả thư mục mới |
| Mã máy chủ trong `src/` | Mới hơn EXE. Ba thay đổi về chặn lệnh dừng cũ, giải phóng tài nguyên tiến trình Windows và giữ phần tải dở mới nằm trong mã nguồn Go. Các thay đổi này **chưa có hiệu lực trong EXE đi kèm** |
| Bộ chạy và mô hình | Có llama.cpp b13731, thư viện Windows CPU và Vulkan, WASM, biểu tượng, giấy phép và danh mục mô hình. Thư mục `models` trống. Không kèm GGUF, dữ liệu cá nhân, công cụ Linux hoặc node_modules |
| Kết quả | [dev/results/core123/](dev/results/core123/) lưu kết quả ở Plus. [dev/results/core122/](dev/results/core122/) là kết quả từ Business. Tên thư mục core123 và check123 chỉ để tách các lần làm việc |

SHA-256 của ChatAI.exe

~~~text
9a5eb15b9d6ad3cb7c49b0fda656fb19209cfaf4fef9710ae78c0d8076c51428
~~~

## Cách mở trên Windows 11 x64

1. Lưu bản thảo và xuất JSON từ **Không gian cá nhân → Sao lưu** ở bản cũ. Thoát hoàn toàn ứng dụng cũ trước khi mở bản mới. Hai bản dùng chung cổng và cùng định danh, nếu bản cũ chưa thoát thì có thể trình duyệt vẫn mở giao diện cũ.
2. Giải nén toàn bộ ZIP vào thư mục mới có quyền ghi. Giữ nguyên thư mục cũ. Không chỉ chép riêng EXE. Có thể cần Microsoft Visual C++ Redistributable x64. EXE chưa ký số.
3. Nếu có sẵn tệp GGUF, chép vào thư mục `ChatAI\models`, gồm cả mmproj tương ứng nếu dùng ảnh. Hoặc tải lần đầu từ màn hình chọn mô hình sau khi mở `ChatAI.exe`. Không cần cài Python, Node.js hoặc nhập khóa API để sử dụng.
4. Dùng cùng trình duyệt và hồ sơ cũ tại `http://127.0.0.1:18186/`. Lịch sử và bản thảo dùng kho IndexedDB `chatai-personal-v1`. Nếu lịch sử trống, kiểm tra hồ sơ và địa chỉ trước khi nhập bản sao. Giữ lại dữ liệu 1.1 và bản thảo 1.2. Trong lúc dùng EXE hiện có, chỉ mở một thẻ điều khiển mô hình.
5. Với RTX 3060 12 GB và RAM 32 GB, chọn **Tự động**. Thử Mini để mở nhanh hoặc Vision 8B nếu cần đọc ảnh. Khi đã có tệp mô hình, dùng **Kiểm tra máy** lúc chưa mở mô hình. Xem Device, Cards, Phase và Released, rồi tải báo cáo JSON nếu cần. Nếu Device ghi CPU thì chưa xác nhận tăng tốc bằng GPU.

## Phần đã xử lý và kết quả trước khi dừng

### CSV và TSV

- Xác nhận hai đề từ bàn giao qua giao diện Chromium và bộ xử lý chạy ở luồng riêng. Tổng cột Tiền theo Khu vực đúng **Nam 25.000, Bắc 42.000**. Tổng cột Doanh thu đúng **38.500**. Hai bài này đã cho kết quả đúng trên mã nhận về ở đầu lượt Plus. Các phép tính không gọi mô hình.
- Đã tái hiện và sửa lỗi mất ô trống cuối TSV do cắt khoảng trắng toàn tệp và lỗi nhầm hai tiêu đề Gia, Giá. Duy trì dấu tab, dấu xuống dòng bên trong ô được trích dẫn, tên cột có dấu và lựa chọn không dấu khi chỉ khớp một cột. Phân biệt nhóm không có giá trị với giá trị bằng 0. Dòng chứa số không hợp lệ được báo rõ. Nếu chọn nhiều tệp khi tính, ứng dụng yêu cầu chọn riêng một bảng.
- Đã đạt 10 nhóm bài Node, gồm đối chiếu 90 bảng sinh tự động. Đã thử giao diện với UTF-16, dấu chấm phẩy, dấu phẩy thập phân, ngoặc kép, dấu phân cách trong tên nhóm, thiếu ô, hủy, lỗi bộ đọc và nút Thử lại. Bảng TSV 110.000 dòng cho phép dừng, gửi lại, giữ nguyên câu đang gõ, đếm đủ dòng và giữ nội dung trong JSON. Các bài chạy ở nhiều thời điểm trong quá trình sửa, chưa lặp lại toàn bộ trên gói cuối.
- Dùng một CSV hoặc TSV có tiêu đề. Ví dụ câu hỏi là “Tính tổng cột Tiền theo cột Khu vực”, “Trung bình cột Giá” hoặc “Đếm số dòng”. Dùng số thuần, không phân tách hàng nghìn. Dấu chấm hoặc phẩy trong số ở đầu vào được hiểu là dấu thập phân. Nếu CSV dùng dấu phẩy để tách cột, cần đặt số có dấu phẩy trong ngoặc kép. Giới hạn 450.000 ký tự mỗi tệp, tối đa 150 nhóm hiển thị.
- Tệp sửa chính gồm `src/ui/tables.js`, `src/ui/documents.js`, `app/app.js` và các đầu ra dựng sẵn. Xem các tệp `table-*.log` trong thư mục kết quả Plus.

### Nguồn trích dẫn, tệp và bản thảo

- Đã sửa lời nhắc để liệt kê đúng số trích đoạn hiện có. Khi trả lời xong, số nguồn hợp lệ trong phần văn bản có thể bấm để mở trích đoạn. Số không khớp sẽ được cảnh báo, giữ nguyên lời mô hình. Phần mã không được biến thành nút nguồn. Kiểm tra này xác nhận số có tồn tại, chưa xác nhận trích đoạn chứng minh đúng kết luận.
- Đã thử lại đề lô AN-0083 qua Chromium, Go và llama.cpp với trọng số thật trên CPU Linux. Mini 0.6B và Vision 2B đều trả NT-73X kèm [1] trong lượt đã ghi. Với phản hồi mẫu cố tình sai [2] khi chỉ có một nguồn, giao diện đã cảnh báo. Không suy rộng một lần đúng cho mọi lần hỏi.
- Đã sửa nút Xóa tệp vốn đóng hộp xác nhận mà không xóa dữ liệu. Chỉ cập nhật sau khi ghi thành công, giữ đúng số của nguồn còn lại, xử lý cả các phiên bản cũ và bản thảo đang mở. Đã thử xóa [1] và giữ [2], chuyển phiên bản, lưu bản thảo đang sửa, xuất Markdown, sao lưu, khôi phục, hủy xóa, xung đột hai thẻ và tệp tạm. Xóa tệp không xóa nội dung người dùng hoặc mô hình đã viết.
- Mã chính nằm ở `src/ui/sources.js`, `context.js`, `versions.jsx`, `studio.jsx`, `backup.js`, `src/desktop.jsx`, `app/app.js` và `app/plus.css`. Xem `source-*.log`, `mini-source.log` và `vision-source.log`.

### Mở, dừng và tải mô hình

- Màn chọn mô hình từng bị trống khi trạng thái trả về sau 1,2 giây, chậm hơn chu kỳ kiểm tra. Đã sửa để chỉ chờ một yêu cầu trạng thái, có giới hạn chờ và tự kết nối lại. Phần này có trong `app/start.js`.
- Trên máy chủ Go mới dựng cho Linux, đã mở Mini hai lần rồi chuyển Vision 2B qua trình duyệt, tính TSV, trở lại đúng hội thoại, từ chối lệnh dừng của phiên cũ, dừng từng mô hình và thoát. Không ghi nhận ngoại lệ JavaScript trong bài này. Linux tự chuyển sang CPU vì không có Vulkan. Kiểm thử Go của mã phiên đạt khi bật kiểm tra truy cập đồng thời.
- Mã Go mới giải phóng tài nguyên quản lý tiến trình Windows khi mô hình thoát. Đã biên dịch chéo chương trình **kiểm thử** Windows x64 trước thay đổi tải tệp cuối, chưa chạy trên Windows. Đây không phải bản dựng lại của ChatAI.exe.
- Đã tái hiện lỗi mất phần tải dở khi máy chủ bỏ qua yêu cầu tải tiếp rồi kết nối ngắt lần nữa. Đã sửa `src/download.go` để giữ phần đã tải và kiểm tra SHA-256 trước khi dùng. Ba tình huống mới cùng năm trường hợp tải tiếp liên quan đã đạt trên máy chủ thử cục bộ. Xem `launcher-*.log`, `session.log`, `windows-compile.log`, `transfer-before.log` và `transfer-recovery.log`. Tệp có chữ before ghi lỗi trước khi sửa.

## Phần còn dang dở

1. Khi có lệnh tiếp tục, cần dựng ChatAI.exe Windows x64 từ nguồn Go cuối cùng để đưa ba sửa đổi máy chủ vào bản chạy. Giữ tệp biểu tượng .syso và dùng hướng dẫn trong `src/BUILD.txt`. Không dùng `dev/work/patch.py` vì có thể ghi đè giao diện. Giữ nguyên `app/app.js` vì đây là lõi đã tích hợp trực tiếp từ bản cũ.
2. Chưa chạy Windows 11 hay RTX 3060 thật. Cần kiểm tra khởi động lạnh, trình điều khiển Vulkan, VRAM, tốc độ, chuyển mô hình, hủy tải và mở lại bằng EXE mới. Chưa xác minh trọn bộ thao tác sau lần sửa cuối. Không có cơ sở cam kết không còn lỗi hoặc tương đương ChatGPT hay Claude.
3. Đã ngừng chuẩn bị Vision 8B cho lượt Plus theo yêu cầu. Không có kết quả 8B mới trong lượt này. Bài mở rộng Vision 2B trước đó vẫn ở 18/19, tình huống untrusted và các lượt mở rộng 4B, 8B, 9B chưa hoàn tất. Hàm xoa_trung do Vision 2B sinh trong đợt cũ từng đạt 3/5 ca, chưa giải quyết lỗi đó.
4. Chưa mở rộng sang Excel, OCR hoặc công thức toán. Ưu tiên xác minh bản chạy Windows trước. Không thay mô hình mặc định. Kết quả thử tại Plus dùng dữ liệu giả lập, hồ sơ Chromium tạm và các lượt chạy mô hình thật đã ghi riêng.

## Hồ sơ kỹ thuật

- Bản gốc `ChatAI-Windows-1.2.2(1).zip` đã được đối chiếu 238 tệp với danh sách băm trước khi sửa. Hai bản bàn giao gốc trùng nhau. SHA-256 gói đầu vào là `a3a37dc975241acf86589223725100c5a7c56b933cddecaea7ad1318e0688797`.
- Xem `SHA256SUMS.txt` để đối chiếu từng tệp trong thư mục hiện tại. Mã thử bổ sung nằm ở `dev/work/check123/`, `src/session_test.go` và `src/transfer_recovery_test.go`. Công cụ phát triển được dùng riêng ở ngoài thư mục phát hành.
- Lịch sử kỹ thuật và giới hạn của bản Business được bảo toàn trong `dev/history/HANDOFF-1.2.2.md`. Phần trạng thái và kết quả ở tài liệu hiện tại được ưu tiên khi có khác biệt.
