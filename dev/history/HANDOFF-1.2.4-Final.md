# ChatAI 1.2.4 · Windows x64 · 30/12/2026

**ĐÃ HOÀN THÀNH DỰ ÁN** · Phạm vi phát hành mã nguồn, giao diện tìm kiếm và bản dựng Windows.

Giải nén toàn bộ, chép `models` cũ vào cạnh `ChatAI.exe`, mở EXE, chọn **Tự động** và mô hình đã chép. Dùng lại hồ sơ trình duyệt cũ tại http://127.0.0.1:18186/ để giữ lịch sử và bản thảo. Xem [README.md](README.md).

## Tìm kiếm web

- Quả địa cầu và dòng “Đang tìm kiếm trên web...” chuyển thành mục “Đã tìm kiếm trên web” có thể mở rộng. Hỗ trợ nền sáng, tối và giảm chuyển động.
- Thẻ trích dẫn dùng số nguồn hợp lệ do mô hình cung cấp. Rê chuột để xem tiêu đề, bấm để mở bài. Nút **Nguồn** dùng các vòng tròn chữ cái tạo trên máy. Bảng hiển thị tên trang, tiêu đề, đoạn trích và ngày giờ nếu nguồn cung cấp.
- Khi mất mạng hoặc quá thời gian chờ, hiện “Đang ngoại tuyến — trả lời bằng kiến thức cục bộ”. Nếu tìm thành công nhưng không có bài phù hợp, hiện thông báo riêng.

## Kết quả lần chốt

Nhật ký ở [dev/results/final124](dev/results/final124/). Đã chạy trên Linux x64 và Chromium.

| Kiểm tra | Kết quả |
| --- | --- |
| JavaScript | 86/86 |
| Go với bộ phát hiện tranh chấp dữ liệu | 29/29 bài cũ và 1/1 bài phân biệt lỗi mạng với kết quả rỗng |
| Tìm kiếm thật | 3/3 truy vấn, mỗi truy vấn trả 4 nguồn |
| Auto Web Search trên Chromium | Đạt với phản hồi mô phỏng. Kiểm tra dừng, thử lại, sửa câu hỏi, khôi phục nguồn, ngoại tuyến, liên kết, ngày đăng, hai giao diện và bốn kích thước cửa sổ |
| Hội thoại dài | Khôi phục 1.500 cặp, thêm 100 cặp với phản hồi mô phỏng, xuất và đọc lại đủ 3.200 tin nhắn, giữ nháp |
| CSV và TSV | Mỗi định dạng 110.000 dòng. Đếm, tính tổng theo nhóm, giữ nháp và xuất lại đúng dữ liệu. Đã thử hủy và chạy lại TSV |
| Khởi động thiếu mô hình | Bản Go Linux hiện đủ lựa chọn, mở được Kiểm tra máy, không tự tải tệp |
| ChatAI.exe | Go 1.27.5, PE32+ GUI x64. Đã kiểm tra tài nguyên và đối chiếu SHA-256 của 25 tệp bộ chạy |

## Giới hạn xác minh

- **Đổi mô hình 5/5** là kết quả đã có trên CPU Linux trong [switch-all.log](dev/results/core124/switch-all.log). Lần này không có GGUF để chạy lại, đo tốc độ mô hình hoặc thử bộ đếm token thật.
- Chế độ Tự động ưu tiên CUDA tùy chọn, Vulkan rồi CPU. Mục tiêu dự phòng VRAM là 1.536 MiB. Chưa đo trên Windows 11, RTX 3060 12 GB, RAM 32 GB, chưa thử cài CUDA trên máy đó. Chọn **Kiểm tra máy** để xác nhận thiết bị thực tế.
- Đã kiểm tra hành vi giao diện theo danh sách yêu cầu. Chưa xác lập mức trùng khớp từng điểm ảnh với ChatGPT.

Hướng dẫn dựng tại [src/BUILD.txt](src/BUILD.txt), kiểm thử tại [dev/work/core124/README.md](dev/work/core124/README.md). Giữ tệp lõi `app/app.js` của bản bàn giao. Tập lệnh cũ `dev/work/patch.py` sẽ ghi đè tệp này.
