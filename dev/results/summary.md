# Kết quả tổng hợp từ phiên trước

Kết quả đã ghi ở phiên ngày 27/12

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

