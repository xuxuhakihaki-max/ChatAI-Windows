# ChatAI Windows 1.2.9 · 01/01/2027

Nâng cấp từ [1.2.8](dev/history/HANDOFF-1.2.8.md). Giải nén toàn bộ, đặt thư mục `models` cũ cạnh `ChatAI.exe` và dùng lại hồ sơ trình duyệt cũ trên PC. [Cách sử dụng](README.md) · [Mã và cách thử](dev/work/core129/README.md) · [Nhật ký](dev/results/core129/).

## Đóng web và trình duyệt

- Gõ hoặc nói “mở YouTube”, chuyển về ChatAI, rồi thử “đóng tab vừa mở”. “Đóng web”, “tắt web”, “đóng trang web”, “đóng tab” và “tắt tab” dùng cùng bộ xử lý. Các phiên PC và điện thoại ghép đôi cùng điều khiển một đích trên PC.
- Trang trung gian một lần trên loopback giúp nhận diện cửa sổ vừa mở. Trong phiên làm việc, ChatAI nhớ tên trình duyệt, cửa sổ, tiến trình và mã tab nếu Windows UI Automation cung cấp. Không lưu danh sách liên kết ra đĩa. Trước Ctrl+W, kiểm tra lại cửa sổ ở trước và tab. Nếu mất đích đã ghi nhớ, không chuyển sang đóng tab khác.
- “Tắt trình duyệt”, “tắt hẳn trình duyệt”, “đóng Chrome” và “đóng Edge” yêu cầu đóng **cả cửa sổ đích** qua WM_CLOSE. Các tab trong đó cũng có thể đóng. Giữ các cửa sổ khác, tránh cửa sổ nhận diện được có ChatAI và không cưỡng bức kết thúc tiến trình. Trình duyệt có thể hiện hộp thoại hoặc tiếp tục chạy nền.
- Whisper có thể nghe lại một câu ngắn có dấu hiệu nhầm tên. Nên nói “đóng Microsoft Edge” thay cho “đóng Edge”. Mẫu ngắn có lần thành “đồng át”, bị bỏ qua để tránh đóng nhầm. Mọi câu gõ vẫn theo bộ phân tích lệnh trực tiếp.

## Kiểm thử

| Hạng mục | Đã xác minh |
| --- | --- |
| Go | 68/68 mặc định với -race, gồm 59 bài kế thừa. 9 bài tùy chọn chạy riêng. go vet Linux và Windows x64 đạt. |
| JavaScript | 104/104, gồm 101 bài cũ. |
| Giao diện | 9/9 kịch bản cũ, mở ứng dụng không mô hình, 1.600 cặp hội thoại, CSV và TSV 110.000 dòng mỗi tệp. Bài cuộn khi trả lời từng quá thời gian, đạt khi chạy riêng với tiêu chí cũ. |
| Trình duyệt | Kiểm tra mã tạm một lần trên Chromium, URL có tham số và fragment, lệnh gõ trên PC, lệnh nói và gõ qua HTTPS. Dùng cửa sổ mô phỏng để thử đổi tab, mất tiêu điểm, cửa sổ bị tái sử dụng, lệnh lặp, đóng tab và đóng cửa sổ. |
| Giọng nói | 6/6 mẫu tổng hợp từ Hoài My qua Whisper Small và bộ lệnh. Đạt cả lệnh mở Zalo, YouTube, tải Whisper Base và nhận tiếng Việt. Có lần nghe sai “Hà Nội”, chạy lại cùng mẫu đạt. |
| Các phần cũ | TLS 1.3, IP SAN, ghép đôi QR/PIN, rảnh tay và ngắt lời. Dịch vụ Hoài My trả MP3. Auto Web Search 3 truy vấn và điều hướng trực tuyến đạt. |
| Windows | Go 1.27.5, EXE GUI x64 chưa ký số. Đã kiểm tra tài nguyên và biên dịch tệp test Windows. Không kèm models. |

## Giới hạn còn lại

Môi trường chạy thử là Linux. Chưa chạy EXE trực tiếp trên Windows 11, chưa xác minh điều khiển Chrome/Edge thật, thao tác bàn phím thật hoặc RTX 3060. Phần LAN dùng IP, thiết bị thu giả lập và HTTPS thật. Người dùng xác nhận điện thoại/HTTPS ổn trên 1.2.8. Ba bài tùy chọn TestProbeReal, TestRealTokenizerOptIn và TestCUDAReleaseOptIn chưa chạy trong bản này vì cần mô hình chat hoặc gói CUDA riêng.

Ưu tiên thử trên máy thật với Chrome và Edge cùng mở, đổi tab, thu nhỏ cửa sổ và đóng thủ công tab vừa mở trước khi ra lệnh. Nếu Windows chặn chuyển tiêu điểm hoặc không cung cấp đủ thông tin, ChatAI có thể từ chối đóng. Đối chiếu SHA256SUMS.txt sau giải nén.
