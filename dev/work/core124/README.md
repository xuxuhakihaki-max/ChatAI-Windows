# Kiểm tra bản 1.2.4

Chạy từ thư mục ChatAI. Dùng Node 24, Go 1.27.5. Xem src/BUILD.txt để dựng lại EXE. Không thay tệp đang chạy.

~~~sh
npm ci
npm run build:ui
node --test dev/work/*.test.cjs dev/work/check123/*.test.cjs dev/work/pc123/*.test.cjs
node --test dev/work/core124/*.test.cjs
cd src
go test -race -mod=vendor -buildvcs=false -count=1 -v ./...
cd ..
python dev/work/core124/check_release.py --no-models
~~~

Lệnh Go có kiểm tra tranh chấp cần môi trường hỗ trợ cgo. Bản phát hành được thử trên Linux x64. Bản cuối tách mô hình ra ngoài. check_release_original.py chỉ dùng để đối chiếu gói trước khi sửa giao diện web. Windows chỉ cần giải nén và mở EXE.

## Chromium và IndexedDB

Python 3.12, Playwright, httpx, python-docx, reportlab. Cài Chromium cho Playwright hoặc đặt TEST_CHROMIUM trỏ tới chương trình Chromium. Mỗi bài dùng hồ sơ riêng và dữ liệu nhân tạo. Ví dụ từ thư mục ChatAI trên Linux

~~~sh
python dev/work/core124/run_ui.py --out ../ket-qua extended_chat:1500:100 long_window:1500 perf_ui:500 stream_ui composer recovery_ui table_extra table_ui table_recovery table_large table_csv_large web_final web_layout
~~~

web_final giữ các tình huống của web_ui và cập nhật thao tác mở liên kết, nút Nguồn và nhãn mới. web_layout thử kích thước cửa sổ, bàn phím và màu sắc.

run_ui.py gom các bộ trợ giúp vào thư mục tạm và bổ sung danh sách mô hình còn thiếu ở máy chủ mô phỏng. Lệnh trên không khởi động mô hình thật. Kiểm tra tải lại, nút dừng, chế độ trả lời và chuyển phiên bản trong trình duyệt thật.

Trên Linux, chạy thêm `python dev/work/core124/launcher_empty.py` khi cổng 18186 trống để xác minh giao diện khởi động khi chưa chép mô hình.

## Mô hình thật

Bài thử tự động dưới đây dành cho thư mục thử biệt lập trên Linux x64. Không thao tác trên phiên đang dùng. Lấy harness.py và browser_ui.py từ dev/work/browser122, các tập lệnh Python trong core124 cùng fixture.py và perf_ui.py đặt ở gốc thư mục thử. Tạo results và run. Trong run đặt app, engine, models và máy chủ Go Linux tên chat dựng từ src. Giữ nguyên các DLL Windows cho khâu đối chiếu, thêm llama-server Linux b13731 cùng thư viện Linux tương ứng trong run/engine. Đặt CHAT_APP là đường dẫn tuyệt đối đến run/app. Các bài dùng /proc để đếm tiến trình, cổng 18186 và các tệp đã tải theo src/models.json.

~~~sh
python switch_real.py mini four pro nova mini
python diagnostics.py
~~~

long_real.py và cancel_real.py là kịch bản bổ sung chưa chấm cho lần bàn giao này. prompt_probe.py dùng cổng tạm với Mini. Để chạy bộ đếm token đã tích hợp, đặt CHATAI_REAL_TOKENIZER_DIR là đường dẫn tuyệt đối tới run rồi chạy TestRealTokenizerOptIn. TestCUDAReleaseOptIn cần CHATAI_TEST_CUDA_DOWNLOAD=1, tải hai ZIP b13731 vào thư mục tạm, kiểm SHA-256 và không nạp DLL. TestWebLive cần CHATAI_LIVE_WEB=1. TestProbeReal cần CHATAI_CHECK_ROOT trỏ đến thư mục run chứa Mini và Vision 8B. Mỗi bài tùy chọn có thể chạy riêng từ src bằng go test -buildvcs=false -count=1 -timeout 25m -v -run cùng tên bài. Không chạy đồng thời nhiều bài nạp mô hình trên máy ít bộ nhớ.
