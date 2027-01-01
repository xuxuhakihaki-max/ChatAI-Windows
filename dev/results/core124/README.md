# Kết quả ngày 30/12/2026

Nền 1.2.3 có SHA-256 467b65ceb9f9636f66c773e2f4ee86540201ac43c36069806b52a4f42c4b9294. HANDOFF.md trong gói gốc trùng tệp bàn giao được gửi. Xem dev/history/HANDOFF-1.2.3.md.

- js-original.log gồm 69 bài gốc, js-extra.log gồm 17 bài bổ sung. go-race.log có 29 bài đạt và bốn bài tùy chọn bỏ qua. Ba bài tùy chọn đã chạy riêng, xem web-optional.log, cuda-real.log và count-final.log.
- switch-all.log ghi 5 lần nạp, sinh câu trả lời và dừng thật qua Chromium với bốn mô hình, Linux x64 CPU, llama.cpp b13731. Đơn vị load, reply và stop là giây. Không dùng thời gian này dự đoán tốc độ GPU. check-four-partial.log là lượt đo 64 token riêng, dừng theo yêu cầu đóng gói khi đang chuẩn bị Vision. Chưa có số đo GPU.
- extended_chat-1500-100.log ghi kiểm tra sau khi sửa lỗi cùng câu hỏi chiếm hết chỗ của dữ kiện cũ ở lượt thêm thứ 40. Đã đối chiếu dữ liệu xuất với bản nạp lại sau 100 lần gửi. Các bài giao diện dùng Chromium và IndexedDB thật, phản hồi mô phỏng. Bài stream_ui từng không bấm kịp Dừng khi chạy đồng thời, chạy riêng đã đạt. Không suy ra mọi máy đều có cùng độ trễ.
- Các lỗi mạng trong web_ui.log và lỗi đọc worker trong table_recovery.log là tình huống được tạo chủ động để thử phục hồi. Bài table_large dùng 110.000 dòng. CSV và TSV được tính trong worker cục bộ.
- Bản Windows được biên dịch chéo. Chỉ kèm Mini và bộ CPU/Vulkan. Đã kiểm tra trình tải và mã băm CUDA, chưa chạy suy luận CUDA hay Vulkan trên thiết bị thật. Các mô hình lớn là dữ liệu kiểm thử tải riêng, không nằm trong gói.
