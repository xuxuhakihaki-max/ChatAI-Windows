"""Linux QA only. Run a disposable copy without model files or any download."""
import os, shutil, signal, subprocess, tempfile
from pathlib import Path
from playwright.sync_api import sync_playwright, expect

root = Path(__file__).resolve().parents[3]
with tempfile.TemporaryDirectory() as d:
    tmp = Path(d)
    shutil.copytree(root / "app", tmp / "app")
    shutil.copy2(root / "HUONG-DAN.txt", tmp / "HUONG-DAN.txt")
    subprocess.run(["go", "build", "-mod=vendor", "-buildvcs=false", "-o", tmp/"chat", "."],
                   cwd=root/"src", check=True)
    proc = subprocess.Popen([tmp/"chat", "--no-browser"], cwd=tmp)
    try:
        with sync_playwright() as pw:
            browser = pw.chromium.launch(executable_path=os.getenv("TEST_CHROMIUM") or None,
                args=["--no-sandbox", "--disable-dev-shm-usage", "--disable-gpu", "--no-zygote", "--single-process"])
            assert proc.poll() is None, "Please close the previous instance"
            page = browser.new_page()
            errors, external = [], []
            page.on("pageerror", lambda e: errors.append(str(e)))
            page.on("request", lambda r: external.append(r.url) if not r.url.startswith("http://127.0.0.1:18186/") else None)
            page.goto("http://127.0.0.1:18186/")
            page.set_default_timeout(5500)
            expect(page.locator("#models .model")).to_have_count(5)
            expect(page.locator("#auto")).to_have_attribute("aria-pressed", "true")
            page.locator("#models .model").filter(has_text="Mini").click()
            expect(page.locator("#go")).to_contain_text("Tải và mở")
            page.locator("#cpu").click()
            expect(page.locator("#cpu")).to_have_attribute("aria-pressed", "true")
            page.locator("#auto").click()
            page.locator("#check-open").click()
            expect(page.locator("#check-close")).to_be_visible()
            page.locator("#check-close").click()
            expect(page.locator("#check-close")).not_to_be_visible()
            assert not errors and not external, (errors, external)
            assert not list(tmp.rglob("*.gguf"))
            print("OK Linux Go launcher + Chromium. Five model choices, Mini download prompt, Auto/CPU and diagnostics dialog. No external requests, no downloads, no JS errors.")
            browser.close()
    finally:
        if proc.poll() is None:
            proc.send_signal(signal.SIGINT)
            proc.wait(timeout=10)
