from fixture import *
def run(p,s):
 load(p);a=open_book(p)
 txt='if True:\n    print(1)\nprint(2)'
 a.fill(txt);save(p)
 def request(reply):
  a.press('Control+Home');a.press('ArrowDown');a.press('Home');a.press('Shift+ArrowDown')
  expect(p.locator('.work-hint')).to_contain_text('Đã chọn')
  s.next=lambda obj:[reply]
  p.locator('.work-prompt textarea').fill('Đổi 1 thành 7')
  btn(p,'Tạo đề xuất').click()
 request('~~~python\nprint(7)\n~~~')
 expect(p.locator('.work-review .new pre')).to_have_text('print(7)')
 btn(p,'Áp dụng').click()
 expect(a).to_have_value(txt.replace('1','7'))
 a.press('Control+z');expect(a).to_have_value(txt)
 expect(btn(p,'Lưu bản thảo')).to_be_disabled()
 log('OK apply indentation and newline, Ctrl+Z restores previous clean state')
 request(txt.replace('1','7'))
 expect(p.locator('.work-hint')).to_contain_text('lặp lại phần ngoài')
 expect(a).to_have_value(txt)
 log('OK refuse context repeated outside the selection')
 request('print(7)')
 btn(p,'Áp dụng').click()
 btn(p,'Chạy mã').click()
 expect(p.locator('.run-result')).to_contain_text('7 2',timeout=30000)
 save(p);btn(p,'Đóng bản thảo').click()
 load(p)
 a=open_book(p,True)
 expect(a).to_have_value(txt.replace('1','7'))
 btn(p,'Lịch sử phiên bản').click()
 p.locator('.work-list button').last.click()
 expect(a).to_have_value(txt)
 log('OK applied code runs on actual Python WASM, IndexedDB persists, previous version restorable')
if __name__=='__main__':
 with fixture() as s,browser() as p:
  try:run(p,s)
  except:log('FAIL',p.locator('body').inner_text()[-600:]);raise
