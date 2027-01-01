# Thành phần đọc giọng Việt

- CPython embeddable 3.13.12 cho Windows x64 nằm tại engine/tts. Xem [giấy phép CPython](../engine/tts/LICENSE.txt) và [bản phát hành](https://www.python.org/downloads/release/python-31312/).
- [edge-tts 7.4.3](https://pypi.org/project/edge-tts/7.4.3/) ở dạng mã Python, kèm [giấy phép](../engine/tts/packages/edge_tts-7.4.3.dist-info/licenses/LICENSE) và các phụ thuộc nguyên bản. Các thông báo, điều khoản và siêu dữ liệu của mỗi gói nằm trong các thư mục .dist-info cạnh mã tương ứng.
- [Danh sách tệp gốc và SHA-256](../dev/work/core126/tts_inputs.json) và [hướng dẫn dựng lại](../dev/work/core126/README.md). Trình đọc chạy như một tiến trình riêng và chỉ cần kết nối mạng khi tổng hợp tiếng nói trực tuyến. Giọng Microsoft không nằm trong ZIP.
