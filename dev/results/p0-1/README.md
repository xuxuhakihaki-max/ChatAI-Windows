# P0.1 · Kiểm tra máy · ChatAI 1.2.1

Ngày 28/12/2026. Máy thử Linux amd64, CPU. Dùng Go 1.27.5, Node.js 24.24.0 và llama.cpp b13731 cho Linux. Mô hình và tệp mmproj trùng mã SHA-256 trong src/models.json. Các trọng số và bộ chạy Linux nằm ngoài bản phát hành.

## Kết quả quan sát

| Mô hình | Chuẩn bị | Thời gian hỏi đến nhận xong | Số token | Tốc độ sinh | Tốc độ cả lượt |
|---|---:|---:|---:|---:|---:|
| Mini 0.6B | 4,250 s | 1,620 s | 64 | 43,09 token/s | 39,50 token/s |
| Vision 8B | 16,251 s | 15,557 s | 64 | 4,59 token/s | 4,11 token/s |

Chỉ đo một lượt văn bản mỗi mô hình với seed 20261227, nhiệt độ 0 và tối đa 64 token. Thời gian chuẩn bị gồm xác minh, phát hiện thiết bị, nạp và chờ trạng thái sẵn sàng. Bộ chạy báo tốc độ sinh. Tốc độ cả lượt dùng thời gian từ khi gửi câu mẫu tới khi nhận và đọc câu trả lời, chưa tính chuẩn bị. Hai lượt có phản hồi khác rỗng và đã giải phóng bộ chạy. Không suy ra tốc độ GPU, chất lượng trả lời hoặc nhận ảnh từ các con số này.

## Bằng chứng đi kèm

- `probe-real.log` ghi kết quả tích hợp qua trình xử lý HTTP của ứng dụng. Các tiến trình llama-server chạy thật, thử chế độ tự động và dùng CPU khi không có Vulkan. Không mở giao diện chat. Mã lượt đo đã để trống trong nhật ký.
- `linux-cpu.json` do hàm xuất của app/check.js tạo từ dữ liệu lượt đo trên. Đã đọc lại và đối chiếu. Tệp này không phải bản tải từ trình duyệt.
- `tests-final.log` ghi năm nhóm kiểm thử Go với tùy chọn phát hiện truy cập dữ liệu đồng thời. Các bài thử lập trình mô phỏng số liệu NVIDIA, phản hồi máy chủ, tệp thiếu hoặc hỏng, hủy sai phiên, xung đột và lệnh dừng cũ.
- `test-report.log` ghi ba bài kiểm thử Node về chọn mô hình có sẵn và giới hạn trường được xuất. Đã kiểm tra cú pháp hai tệp JavaScript sửa hoặc thêm.
- Đã biên dịch ứng dụng và bộ thử cho Windows amd64. Chỉ đưa tệp ứng dụng vào ZIP. Đã đối chiếu định dạng PE32+ GUI x86-64.

## Chưa xác nhận

Giao diện trình duyệt không kết nối được máy chủ loopback của môi trường thử. Chưa xác nhận thao tác bấm nút hoặc lưu tệp qua trình duyệt. Chưa mở EXE trên Windows thật, chưa kiểm tra card NVIDIA, Vulkan, nvidia-smi, VRAM và tốc độ trên RTX 3060. Chưa đánh giá bốn bài chấm đáp án và chưa thử lại quy trình dữ liệu của 1.1 và 1.2. Hướng dẫn chạy kiểm thử nằm ở dev/README.md.
