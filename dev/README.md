Bản 1.3.0 có [hướng dẫn thử](work/core130/README.md) và [kết quả](results/core130/).

Bản 1.2.7 có [hướng dẫn thử LAN](work/core127/README.md) và [kết quả mới](results/core127/).

Bản 1.2.6 có [hướng dẫn kiểm thử](work/core126/README.md) và [kết quả mới](results/core126/).

Bản 1.2.5 dùng hướng dẫn tại [work/core125/README.md](work/core125/README.md) và kết quả tại [results/final125](results/final125/). Phần dưới ghi lại các lần phát triển trước.

# Tư liệu phục hồi

- **baseline-1.1** giữ thư mục src và mã HTML, JavaScript, CSS trước khi nâng cấp. Bản kê mã băm áp dụng cho bản 1.1 gốc. Thư mục này chỉ để đối chiếu.
- **work** giữ bản ghi thay đổi giao diện và bộ 33 tình huống của lượt trước. Các tập lệnh dùng đường dẫn tương đối của môi trường Linux cũ. Chúng không thuộc quy trình chạy Windows. Không chạy patch.py trên dự án đang sửa. Nó đọc base/app/app.js và ghi đè build/ChatAI/app/app.js.
- **results** giữ kết quả tổng hợp từ lượt trước. Không còn log JSONL gốc trong thư mục tạm. Không có bài thử nào được chạy khi phục hồi.

Các tập lệnh kiểm thử cũ dùng Python 3.12, httpx 0.28.1, Playwright 1.62.0 và Chromium ở /tmp/chromium. Trong môi trường cũ, test/base và next/next là hai bản Go Linux của 1.1 và 1.2. Mỗi bản dùng thư mục app tương ứng, engine có bộ chạy Linux b13731 và tệp Windows để kiểm manifest, models chứa các GGUF. bench.py đọc build/ChatAI/src/models.json, các trọng số ở test/models và ghi vào thư mục results. Dữ liệu trong tasks.py là ví dụ giả lập.

## Chặng P0.1 cho bản 1.2.1

- Xem kết quả mới trong `results/p0-1/`. Tệp `summary.md` ở thư mục cha chỉ ghi các lượt cũ.
- Bài đo không đọc hồ sơ trình duyệt, chỉ mở từng mô hình trong thư mục máy đã chỉ định. Không bật kiểm thử tích hợp nếu đang dùng những mô hình đó trong một ứng dụng khác.
- Để thử phần mới mà không nạp mô hình, chạy từ gốc ChatAI bằng Node.js 24 và Go 1.27.5 dành cho lập trình viên.

```sh
node --check app/check.js
node --check app/start.js
node --test dev/work/check-report.test.cjs
cd src
go test -buildvcs=false -count=1 -v -run '^TestProbe(VRAM|Inference|LocalFiles|Missing|Isolation)$' .
```

Có thể thêm `-race` cho môi trường hỗ trợ. Các mẫu VRAM nhiều card trong kiểm thử là dữ liệu giả lập.

Để chạy đúng một bài tích hợp trên Windows, mở PowerShell ở thư mục ChatAI đã có Mini, Vision 8B và mmproj. Dừng các ứng dụng đang dùng mô hình trước khi chạy. Đây là tùy chọn của lập trình viên. Người dùng bình thường chỉ cần nút **Kiểm tra máy**.

```powershell
$env:CHATAI_CHECK_ROOT = (Get-Location).Path
Set-Location src
go test -buildvcs=false -count=1 -timeout=18m -v -run '^TestProbeReal$' .
Remove-Item Env:CHATAI_CHECK_ROOT
Set-Location ..
```

Trên Linux dùng bản llama-server b13731 dành cho Linux cùng thư viện tương ứng trong engine của một thư mục thử độc lập. Giữ cả tệp Windows để xác minh bản kê. Khai báo đường dẫn tuyệt đối tới thư mục thử bằng CHATAI_CHECK_ROOT và thêm thư mục engine đó vào LD_LIBRARY_PATH trước khi gọi Go. Bài tích hợp xác nhận lần lượt có phản hồi, số token, tốc độ và trạng thái dừng của hai tiến trình. Cần xem Device và Cards trong kết quả để đánh giá GPU. Bài thử vẫn có thể đạt khi chạy trên CPU.
