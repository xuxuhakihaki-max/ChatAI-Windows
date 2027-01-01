# ChatAI 1.2.3 thử nghiệm · Windows x64 · 29/12/2026

Giải nén toàn bộ, chạy `ChatAI.exe`, chọn **Mini 0.6B** để chat ngay. Đã kèm Mini, llama.cpp b13731, CPU và Vulkan. Các mô hình lớn tải riêng. Dùng cùng hồ sơ Chrome hoặc Edge tại `http://127.0.0.1:18186/` để giữ dữ liệu cũ.

## Đã hoàn thành

- Chat, dừng, sửa câu hỏi, chuyển phiên bản, 5 chế độ × 3 độ dài, đọc tệp, bản thảo IndexedDB. Giữ câu chưa gửi trong cùng thẻ, trừ chat tạm. Chặn thẻ cũ gửi nhầm phiên.
- **Auto Web Search** tự chọn DuckDuckGo hoặc Google Tin tức, tối đa 4 trích đoạn hoặc tiêu đề kèm liên kết. AI chạy cục bộ. Chỉ gửi từ khóa hiển thị, không gửi lịch sử hay tệp. Thêm “không tra web” để bỏ qua. Lỗi mạng hoặc quá hạn thì trả lời ngoại tuyến.
- **69/69 bài JavaScript đạt.** Go bật kiểm tra tranh chấp dữ liệu đạt 19 bài, bỏ qua 2 bài tùy chọn. Bài web tùy chọn chạy riêng đạt 3/3 truy vấn. Chromium và CPU Linux đã thử tìm thật với Vision 2B và 8B, thử mất mạng, hủy, khôi phục nguồn. EXE biên dịch chéo thành công. Xem `dev/results/pc123/`.

## Phiên sau

1. Hoàn thiện giao diện đã có. Rà trạng thái “Đang tìm kiếm trên web…”, trình bày liên kết dưới dạng thẻ nguồn, làm rõ nhãn ngoại tuyến. Kiểm tra độ mới và độ chính xác của trích dẫn.
2. Chưa chạy trên Windows 11 hoặc RTX 3060 12 GB thật. Dùng RAM 32 GB, chọn **Tự động → Kiểm tra máy** để đo Vulkan, VRAM, tốc độ và giải phóng bộ nhớ. Chưa hoàn tất bộ thử mở rộng 4B, 8B, 9B.

Xem `src/BUILD.txt`. Giữ `app/app.js` là lõi bundle, không chạy lại `dev/work/patch.py`. Mã tìm kiếm ở `src/web.go`, `src/news.go`, `src/ui/web.js`, `src/ui/web-sources.jsx`. Bản Plus cũ ở `dev/history/`.
