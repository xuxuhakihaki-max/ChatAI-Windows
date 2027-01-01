"""Same workload size as table_large.py, using a true comma-delimited file."""
from table_ui import *

if __name__ == "__main__":
    with fixture() as s, browser() as p:
        errors = []
        p.on("pageerror", lambda e: errors.append(str(e)))
        p.set_default_timeout(18000)
        load(p)
        rows = "Mã,Giá\n" + "A,1\nB,2\n" * 55000
        attach(p, "lon.csv", rows)
        field = p.locator('textarea[aria-label="Nhắn ChatAI"]')
        field.fill("Tính tổng cột Giá theo cột Mã")
        btn(p,"Gửi tin nhắn").click()
        btn(p,"Dừng trả lời").wait_for()
        field.fill("Nháp kế tiếp")
        p.locator('[title="Dừng trả lời"]').wait_for(state="detached")
        expect(field).to_have_value("Nháp kế tiếp")
        text = " ".join(p.locator(".answer").last.inner_text().split())
        assert "A 55.000 55000" in text and "B 110.000 55000" in text, text
        field.fill("Đếm số dòng")
        btn(p,"Gửi tin nhắn").click()
        expect(p.locator(".answer").last).to_contain_text("110000 dòng dữ liệu")
        assert not s.posts and not errors, errors
        assert sum(f["pages"][0]["text"] == rows for f in export(p)["files"]) == 1
        log("OK CSV 110000 records, totals and count, preserved draft and export, no model request or page errors")
