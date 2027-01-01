# Whisper chạy cục bộ

Ứng dụng kèm các tệp CPU Windows x64 của [whisper.cpp b5907](https://github.com/ggml-org/whisper.cpp/releases/tag/b5907). Giấy phép MIT nằm trong [whisper.cpp-LICENSE.txt](whisper.cpp-LICENSE.txt). Các tệp này nằm riêng trong `engine/whisper` để không trộn thư viện với llama.cpp.

Đã kiểm tra gói gốc `whisper-bin-x64.zip` theo SHA-256 `ecca07b277d943e9b9f4712856a144b857271a6b333104e511e1988e80db582b`. Chỉ giữ whisper-cli.exe, whisper.dll, ggml.dll, ggml-base.dll và các DLL CPU. Năm tệp .rsp là cấu hình UTF-8 do ChatAI thêm cho câu nói ngắn.

[Kho trọng số Whisper](https://huggingface.co/ggerganov/whisper.cpp/tree/5359861c739e955e79d9a303bcbc70fb988958b1) được tham chiếu trong src/voice.go. Gói này không chứa trọng số. Ứng dụng nhận tệp đa ngôn ngữ có tên và mã băm khớp danh sách trong mã nguồn.

- ggml-small-q5_1.bin
- ggml-small.bin
- ggml-base-q5_1.bin
- ggml-base.bin
- ggml-tiny.bin

Các tùy chọn tải trong giao diện chỉ dùng hai bản Q5. Nếu có nhiều tệp, thứ tự ưu tiên là thứ tự danh sách trên.
