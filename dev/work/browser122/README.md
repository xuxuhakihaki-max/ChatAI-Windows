# Thử nghiệm UI 1.2.2

Chỉ dành cho người phát triển. Dùng máy thử, hồ sơ Chromium tạm thời và dữ liệu giả lập. Tắt phiên ChatAI cá nhân trước khi chạy vì máy chủ dùng cổng 18186. Chạy từng tập lệnh riêng từ thư mục làm việc tạm có quyền ghi. Mỗi lần Playwright tự mở một hồ sơ mới. Kết quả và ảnh chụp thử ở thư mục results của thư mục làm việc đó.

## Giao diện và lưu trữ

Cần Python 3.12, Playwright, httpx, reportlab, python-docx và Chromium. Có thể chỉ định đường dẫn trình duyệt đã cài qua TEST_CHROMIUM và đường dẫn phông TrueType có dấu tiếng Việt qua TEST_TTF. Mặc định dùng app/ của dự án. CHAT_APP cho phép chọn thư mục app khác. Không dùng dữ liệu cá nhân.

Từ thư mục làm việc trống trên Linux, thay /path/to/ChatAI bằng đường dẫn đến thư mục đã giải nén.

~~~bash
tests=/path/to/ChatAI/dev/work/browser122
python "$tests/stream_ui.py"
python "$tests/files_ui.py"
python "$tests/edit_ui.py"
python "$tests/recovery_ui.py"
python "$tests/modes_ui.py"
python "$tests/layout.py"
python "$tests/perf_ui.py" 250
python "$tests/soak.py" 20
~~~

fixture.py cung cấp phản hồi SSE định sẵn trên 127.0.0.1. Việc thao tác giao diện, khôi phục dữ liệu, đọc tệp, dùng Web Worker và thực thi mã ví dụ trong WASM đều thực hiện qua Chromium. Kết quả của các tệp này không đo trí tuệ của mô hình. Dừng bài dài bằng cách tạo tệp results/halt. Xóa tệp đó trước lượt đo mới.

## Máy chủ Go cục bộ và mô hình thật

Các tập lệnh tích hợp cần thư mục run trong thư mục làm việc. Đặt bản dựng Go Linux tên run/chat, thư mục run/app từ bản đang thử, run/engine gồm tệp Windows nguyên gốc để kiểm tra danh sách băm và bản llama.cpp Linux b13731 tên llama-server kèm thư viện phụ thuộc, run/models chứa đủ GGUF đúng tên. Các tệp Linux và GGUF không thuộc gói Windows.

- browser_ui.py mở Mini, giả lập luồng trả lời. Giao dịch hai thẻ, xuất Word bằng Go và khôi phục hồ sơ đều chạy thật.
- diag.py bấm Kiểm tra máy qua giao diện và tải JSON. live_cpu.py dùng Mini thật, không thay luồng phản hồi.
- p1.py chạy qua giao diện, cố định seed và giới hạn số token để so sánh. Ví dụ dùng python "$tests/p1.py" 122standard standard vision four pro nova. Tên đầu bắt đầu bằng 121 chỉ dùng riêng khi có sẵn bản 1.2.1 ở pinned/chat với app tương ứng. Các bài đã có cùng khóa trong JSONL được bỏ qua. Không tự nhận kết quả dựa vào từ khóa. Kiểm tra nội dung, trích dẫn và kết quả mã trong từng hàng.
- Tên dòng máy chủ nội bộ của Qwen3.5 9B là nova, Vision 8B là pro, Vision 2B là vision, Instruct 4B là four. 4B không nhận ảnh.

Không chạy tập lệnh vá lịch sử trong dev/work. Kiểm thử CPU Linux không chứng minh Windows hay Vulkan đã hoạt động.
