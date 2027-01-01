# ChatAI 1.3.0 · Bản sửa quyền Windows

Chỉ sửa lỗi Agent dừng với thông báo “Chưa xác minh được quyền Windows”. Ghi chú này thay phần mô tả chặn quyền nâng cao trong HANDOFF gốc. Giữ nguyên giao diện, cấu hình, ghép đôi HTTPS LAN, danh sách lệnh và bước duyệt trên PC.

**Cập nhật nhanh** — Thoát ChatAI rồi thay riêng `ChatAI.exe` trong bản 1.3.0 bằng EXE trong ZIP. Giữ nguyên `models`. Nên thử “mở YouTube” bằng quyền thường trước. Bản sửa cũng cho phép chạy bằng Administrator khi cần. ChatAI không tự xin nâng quyền.

## Vị trí sửa trong src

- `agent_windows.go` dòng 19, 70–84, 109, 193, 224 và `agent_permissions.go` dòng 12–45. Đọc TokenElevation bằng DWORD, dùng kết quả để chẩn đoán. Không từ chối một thao tác chỉ vì quyền thường, quyền Admin hay lỗi đọc token.
- `quick_windows.go` dòng 29, 41, 117, 222. Giữ thứ tự mở ứng dụng và trình duyệt. Trả tên API cùng mã lỗi khi Windows từ chối.
- `agent_screen_windows.go` dòng 82, 122, 149, 188 và `agent_input_windows.go` dòng 35, 225, 254, 268. Báo lỗi thao tác cửa sổ, UI Automation và SendInput.
- `agent.go` dòng 29 và `agent_loop.go` dòng 117. Chặn nhập liệu nếu chưa xác minh được ô đích. Lỗi này không chặn mở web.
- `agent_permissions_test.go` dòng 13, 30, 59, 82. Bốn bài hồi quy cho token, mã lỗi, mở YouTube và quyền LAN.

Go `-race` mặc định đạt 105/105 và JS đạt 113/113. Chromium mô phỏng PC và điện thoại qua HTTPS đạt. Đã kiểm tra `go vet` và biên dịch Windows x64. Token và lỗi Win32 được mô phỏng trong bài thử. Chưa chạy trực tiếp trên Windows 11. Nhật ký trong `dev/results/fix-quyen-130`.
