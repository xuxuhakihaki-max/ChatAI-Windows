# ChatAI Windows 1.2.8 · 31/12/2026

Bản nâng cấp từ [1.2.7](dev/history/HANDOFF-1.2.7.md) cho Windows 11 x64. Giải nén cả ZIP, chép thư mục `models` cũ cạnh `ChatAI.exe` rồi chạy ứng dụng. Xem [hướng dẫn](README.md), [cách dựng và thử](dev/work/core128/README.md) và [nhật ký](dev/results/core128/).

## HTTPS và giọng nói

- PC giữ nguyên địa chỉ http://127.0.0.1:18186 và hồ sơ trình duyệt. LAN mặc định tắt. Khi bật, ChatAI tạo CA tự ký và chứng chỉ máy chủ có IP SAN đúng IPv4 riêng trên card đã chọn. QR, nút sao chép và địa chỉ nhập PIN đều dùng HTTPS cổng 18186. Tắt LAN hoặc mất IP sẽ dừng cổng LAN và thu hồi phiên.
- Windows dùng DPAPI bảo vệ khóa máy chủ theo người dùng và địa chỉ IP. Không lưu khóa ký CA. Có thể tải chứng chỉ công khai và xem SHA-256 trên PC. Không có khóa, chứng chỉ LAN hoặc trọng số mô hình trong ZIP.
- Mở mô hình, chuẩn bị Whisper trên PC, quét QR bằng điện thoại trên cùng mạng riêng, cấp quyền micro và bật **Rảnh tay**. Có thể nói chen khi ChatAI đang đọc. Nút micro cạnh ô chat hỗ trợ nhập chữ. Nếu cần xác thực chứng chỉ thủ công, xem **Nếu điện thoại vẫn chặn micro** trong [README](README.md). Không đảm bảo chỉ chấp nhận cảnh báo một lần là đủ trên mọi trình duyệt.
- Giọng Hoài My cần mạng. Tính năng mở và đóng ứng dụng vẫn thực thi trên PC. Giữ kín QR, link và PIN. Lịch sử HTTP cũ trên điện thoại không tự chuyển sang HTTPS. Lưu lại nội dung quan trọng trước khi chuyển.

## Kết quả kiểm thử

| Hạng mục | Kết quả |
| --- | --- |
| Go và JavaScript | 59/59 bài Go mặc định có kiểm tra race, gồm 55 bài cũ và 4 bài mới. 101/101 JavaScript. Các bài tùy chọn chạy riêng bên dưới. |
| Giao diện | 9/9 kịch bản cũ và khởi động không có mô hình. Hội thoại 1.600 cặp, CSV và TSV 110.000 bản ghi mỗi tệp. Một lượt kiểm tra Dừng trả lời quá thời gian khi chạy song song. Chạy riêng bài gốc đạt. |
| LAN | Xác minh chuỗi TLS 1.3, IP SAN, dấu vân tay, từ chối HTTP, đổi IP, cổng bận. Chromium giải mã QR, kiểm tra sao chép, PIN, hai phiên, thu hồi, khung 320–430 px, micro trực tiếp, từ chối quyền, ngắt lời và tự nghe lại. |
| Giọng nói | Tải và kiểm tra Whisper Base Q5. Whisper Small nhận mẫu tiếng Việt và nhận diện lệnh Zalo, YouTube. Lượt qua HTTPS từng nghe “Hà Nội” thành “Hàn đội”. Khi chạy riêng nhận đúng “thời tiết” và “Hà Nội” nhưng nghe “hôm nay” thành “không nay”. Độ chính xác nhận dạng tùy âm thanh. |
| Mạng thật | Hoài My trả MP3, lấy liên kết YouTube, NVIDIA và Speedtest. Auto Web Search trả 4 nguồn cho mỗi truy vấn trong 3 truy vấn. |
| Bản dựng | Go 1.27.5. go vet Linux và Windows x64 đạt. Biên dịch EXE GUI Windows x64 và tệp kiểm thử Windows. Kiểm tra PE, 25 tệp engine chính, 18 tệp Whisper và 284 tệp TTS. EXE chưa ký số. |

## Giới hạn xác minh

Thử trên Linux. Dùng IP LAN giả lập qua loopback, TLS thật, Chromium ghim khóa tạm cho phiên kiểm thử, micro ảo và âm thanh mẫu. Giả lập phần sinh câu trả lời và một số bản chép lời để kiểm tra giao diện. Không chạy ba bài tùy chọn TestProbeReal, TestRealTokenizerOptIn và TestCUDAReleaseOptIn cần mô hình chat hoặc gói CUDA riêng.

Chưa chạy trên Windows 11, RTX 3060, Wi-Fi và thiết bị Android/iPhone thật. Cần xác minh tường lửa, lưu khóa qua khởi động lại, quyền và độ tin cậy của chứng chỉ, độ vọng micro/loa, chất lượng ngắt lời, mở và đóng cửa sổ thật. Xem SHA256SUMS.txt để đối chiếu tệp sau giải nén.
