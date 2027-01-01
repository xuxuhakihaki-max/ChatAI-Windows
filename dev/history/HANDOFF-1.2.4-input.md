# ChatAI 1.2.4 · Windows x64 · 30/12/2026

Giải nén toàn bộ rồi mở **ChatAI.exe → Mini 0.6B**. Mini, llama.cpp b13731, CPU và Vulkan có sẵn. Mô hình lớn tải lần đầu hoặc chép GGUF từ thư mục models cũ. Giữ hồ sơ Chrome/Edge và địa chỉ http://127.0.0.1:18186/ để dùng lại dữ liệu.

## Đã chốt

- **JavaScript 86/86** (69 gốc + 17 mới). **Go 29/29** với kiểm tra tranh chấp dữ liệu (19 gốc + 10 mới). Bốn bài tùy chọn tách riêng. Web thật 3/3, bộ đếm token Mini và cài thử CUDA đạt. Chưa chạy riêng TestProbeReal.
- **Đổi mô hình thật trên CPU Linux, Chromium 5/5**. Mini → Instruct 4B → Vision 8B → Qwen3.5 9B → Mini. Đúng mã, còn lịch sử và nháp, tiến trình cũ đã thoát.
- **Chat dài** tìm lại dữ kiện, gộp câu hỏi trùng, giới hạn ngữ cảnh theo token. Thử 1.600 lượt với phản hồi mô phỏng, tải lại đủ 3.200 tin nhắn. Lịch sử lưu đầy đủ, mô hình chỉ nhận phần chọn lọc.
- **CSV/TSV** tính tổng, trung bình, cực trị và đếm theo nhóm, nhận biết ô trống, đếm giá trị khác nhau. Đã thử hủy và tính lại 110.000 dòng. Giữ nguyên Auto Web Search.
- **GPU** ưu tiên CUDA tùy chọn qua Them-CUDA.cmd, rồi Vulkan, rồi CPU. Tự cân đối lớp GPU, mục tiêu dự phòng 1.536 MiB VRAM. Đã biên dịch chéo EXE x64. Chưa chạy trên Windows 11 và RTX 3060 thật.

## Việc tiếp theo

1. Đo bốn mô hình trên RTX 3060 12 GB, RAM 32 GB bằng **Kiểm tra máy**. Lưu báo cáo JSON cho Vulkan và CUDA. Lượt đo bổ sung trên Linux dừng sau Mini và 4B khi chốt gói.
2. Hoàn thiện trạng thái tìm web, thẻ nguồn và nhãn ngoại tuyến. Đã có nhập và đọc bằng giọng nói qua trình duyệt. Chưa có điều khiển bằng lệnh thoại hay tự mở ứng dụng.

Xem HUONG-DAN.txt, src/BUILD.txt và dev/results/core124/. Giữ app/app.js, không chạy dev/work/patch.py.
