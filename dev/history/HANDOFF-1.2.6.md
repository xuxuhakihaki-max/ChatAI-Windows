# ChatAI Windows 1.2.6 · 31/12/2026

Nâng từ [1.2.5](dev/history/HANDOFF-1.2.5.md). Giải nén toàn bộ ZIP, chép lại thư mục *models* cạnh *ChatAI.exe*, dùng đúng hồ sơ trình duyệt tại [127.0.0.1:18186](http://127.0.0.1:18186/). Không đổi cấu trúc lưu chat. [Cách dùng](README.md) · [Kiểm thử và cách dựng](dev/work/core126/README.md) · [Nhật ký](dev/results/core126/).

## Đã làm

- Voice Mode hiển thị phụ đề và đọc cả phản hồi AI lẫn xác nhận lệnh. Loa độc lập với micro, nhớ lựa chọn, hỗ trợ nói chen. Whisper nhận giọng trên máy. Bật loa sẽ gửi chữ cần đọc đến Microsoft qua edge-tts 7.4.3, giọng Hoài My. Có sẵn Python Windows x64. Khi mất mạng, dùng giọng Việt cục bộ của trình duyệt nếu có, sau đó dùng phụ đề.
- Gõ hoặc nói “phát học Python trên YouTube” để mở video đầu tiên, “tìm trên YouTube học Python” để xem danh sách. Lỗi truy vấn sẽ mở kết quả tìm kiếm.
- Ưu tiên shortcut .lnk hợp lệ trong Start Menu cá nhân và toàn máy. Web quen và tên miền đi thẳng, web lạ dùng kết quả HTTPS đầu tiên phù hợp của DuckDuckGo. Ưu tiên Chrome rồi trình duyệt mặc định.
- Khôi phục và đưa cửa sổ lên trước. “Đóng tab” chỉ gửi Ctrl+W khi xác minh lại cửa sổ trình duyệt đang ở trước. “Tắt Zalo” gửi WM_CLOSE cho một cửa sổ phù hợp. Bỏ qua cửa sổ đang hiển thị ChatAI. Không ép dừng tiến trình.

## Đã kiểm tra

| Hạng mục | Kết quả |
| --- | --- |
| JavaScript | 96/96, gồm 91 bài cũ và 5 bài mới |
| Go trên Linux x64 | 46/46 bài mặc định với -race, gồm 35 bài cũ và 11 bài mới. go vet đạt cho Linux và Windows x64 |
| Kiểm tra trực tuyến riêng | Hoài My trả MP3. Lấy được link video học Python, nvidia.com và speedtest.net. Auto Web Search trả 4 nguồn cho mỗi truy vấn trong 3 truy vấn |
| Chromium | 9/9 kịch bản, thêm bài khởi động không mô hình. Phát MP3 thật, ngắt lời bằng tín hiệu giả lập, tắt loa, hủy lượt, giọng dự phòng mô phỏng. Hội thoại mô phỏng 1.600 cặp, CSV và TSV mỗi tệp 110.000 dòng |
| Bản dựng | Go 1.27.5, EXE GUI Windows x64, chưa ký số. Kiểm tra 25 tệp chat, 18 tệp Whisper và 284 tệp TTS. Mã băm nằm trong SHA256SUMS.txt |

## Cần kiểm tra trên máy thật

Chưa chạy EXE trên Windows 11, RTX 3060 12 GB hoặc micro vật lý. Cần thử nhận giọng thực, giọng Việt Windows, shortcut COM, tiêu điểm, đóng tab và hộp thoại lưu của ứng dụng. Windows có thể từ chối chuyển tiêu điểm, trình duyệt có thể yêu cầu bấm phát. Shortcut hệ thống, ứng dụng Store không có .lnk phù hợp hoặc tên mơ hồ có thể không mở được. Không kèm trọng số và chưa thử lại đổi mô hình thật.

Mã mới ở src/ui/voice*, src/tts*, src/quick*, src/intents.go, src/navigation.go, src/desktop_commands.go, src/shortcut_windows.go và src/foreground_windows.go. Giữ app/app.js cùng engine/tts. Không chạy lại dev/work/patch.py cũ. Mã Auto Web Search, GPU, mô hình và các bài thử gốc giữ nguyên.
