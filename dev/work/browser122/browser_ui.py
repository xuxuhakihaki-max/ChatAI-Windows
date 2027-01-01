from harness import *
from playwright.sync_api import expect
import re,zipfile
def btn(p,t):return p.get_by_role('button',name=t,exact=True).first
def open_book(p,existing=False):
 p.locator('aside nav button').filter(has_text='Bản thảo').click()
 if existing:p.locator('.shelf-line button').first.click()
 else:p.locator('.shelf-grid button').nth(1).click()
 p.locator('.work-edit textarea').wait_for()
 return p.locator('.work-edit textarea')
def load(p):
 p.goto(url+'/chatai.html')
 p.locator('.landing').wait_for()
def save(p):
 btn(p,'Lưu bản thảo').click()
 expect(p.locator('.work-hint')).to_contain_text('Đã lưu')
def export(p):
 p.get_by_text('Không gian cá nhân',exact=True).click()
 with p.expect_download() as ev:p.get_by_role('button',name='Sao lưu',exact=True).last.click()
 data=json.loads(ev.value.path().read_text(encoding='utf-8-sig'))
 p.keyboard.press('Escape')
 return data
def restore(p,data):
 p.locator('input[accept=".json"]').set_input_files(dict(name='test.json',mimeType='application/json',buffer=json.dumps(data,ensure_ascii=False).encode()))
 p.get_by_role('button',name='Khôi phục',exact=True).last.click()
 p.get_by_text('Đã khôi phục',exact=True).wait_for()
 load(p)
def mock(p,payloads):
 def route(r):
  obj=r.request.post_data_json
  payloads.append(obj)
  m=obj['messages']
  reply='Xin chào '+str(len(payloads))
  if 'biên tập viên' in m[0]['content']:reply='print("Đã sửa")'
  events=[{"choices":[{"delta":{"content":reply},"finish_reason":None}]},{"choices":[{"delta":{},"finish_reason":"stop"}]}]
  stream=''.join('data: '+json.dumps(ev,ensure_ascii=False)+'\n\n' for ev in events)+'data: [DONE]\n\n'
  r.fulfill(status=200,content_type='text/event-stream',body=stream)
 p.route('**/v1/chat/completions',route)
def navigation(p,posts):
 p.locator('.reply-mode>button').click()
 p.locator('#choose-mode button').filter(has_text='Gia sư').click()
 if not p.locator('#choose-mode').is_visible():p.locator('.reply-mode>button').click()
 btn(p,'Chi tiết').click()
 p.locator('textarea[aria-label="Nhắn ChatAI"]').click()
 assert 'Xin chào' in ask(p,'Học về lá cây',15)
 assert 'gia sư' in posts[-1]['messages'][0]['content']
 assert 'Xin chào' in ask(p,'Còn màu khác không?',15)
 p.locator('.user').first.hover()
 btn(p,'Sửa câu hỏi').click()
 p.locator('.question-edit textarea').fill('Hỏi về hoa')
 btn(p,'Gửi bản sửa').click()
 expect(p.locator('.feedback')).to_have_count(1)
 expect(p.locator('.bubble')).to_have_text('Hỏi về hoa')
 assert 'lá cây' not in str(posts[-1]['messages'])
 p.locator('.user').first.hover();btn(p,'Phiên bản trước').click()
 expect(p.locator('.bubble')).to_have_count(2)
 assert 'Học về lá cây'==p.locator('.bubble').first.inner_text()
 p.locator('.user').first.hover();btn(p,'Phiên bản sau').click()
 expect(p.locator('.bubble')).to_have_count(1)
 btn(p,'Trả lời lại').click()
 expect(p.locator('.answer .history-pager span')).to_have_text('2/2')
 p.locator('.answer .history-pager button').first.click()
 expect(p.locator('.answer .history-pager span')).to_have_text('1/2')
 log('OK mode picker, edit earlier turn, return to old path, regenerate and switch; prompt isolation (fixture)')
 p.screenshot(path='results/ui-chat.png')
def drafts(p):
 a=open_book(p)
 a.fill('print(0)\nprint(1)\nprint(2)')
 a.press('Home');a.press('ArrowUp');a.press('Home');a.press('Shift+End')
 expect(p.locator('.work-hint')).to_contain_text('Đã chọn')
 def propose():
  p.locator('.work-prompt textarea').fill('Đổi lời nhắn thành Đã sửa')
  btn(p,'Tạo đề xuất').click()
  expect(p.locator('.work-review .old pre')).to_have_text('print(1)')
 propose()
 btn(p,'Bỏ qua').click()
 expect(a).to_have_value('print(0)\nprint(1)\nprint(2)')
 a.press('Control+Home');a.press('ArrowDown');a.press('Home');a.press('Shift+End')
 propose();btn(p,'Áp dụng').click()
 expect(a).to_have_value('print(0)\nprint("Đã sửa")\nprint(2)')
 save(p)
 with p.expect_download() as down:
  btn(p,'Tải xuống').click();btn(p,'Tải Word (.docx)').click()
 with zipfile.ZipFile(down.value.path()) as arc:assert 'Đã sửa' in arc.read('word/document.xml').decode()
 btn(p,'Đóng bản thảo').click()
 log('OK selected edit, decline, accept (fixture), save and download DOCX through browser')
def tabs(p):
 q=p.context.new_page()
 q.set_default_timeout(12000)
 load(q)
 left=open_book(p,True);right=open_book(q,True)
 left.fill('print("Tab A")');right.fill('print("Tab B")')
 save(p);btn(q,'Lưu bản thảo').click()
 expect(q.locator('.draft-warning')).to_contain_text('Một thẻ khác')
 btn(q,'Lưu bản riêng').click()
 expect(q.locator('.draft-warning')).to_have_count(0)
 expect(q.locator('.work-hint')).to_contain_text('Đã lưu')
 btn(q,'Đóng bản thảo').click()
 data=export(q)
 got={v['text'] for v in data['notebooks']}
 assert got=={'print("Tab A")','print("Tab B")'},got
 q.close();load(p)
 log('OK two live Chromium tabs, independent concurrent draft edits, explicit save as copy')
def backups(p):
 data=export(p)
 legacy={**data,'chats':[]}
 del legacy['notebooks']
 restore(p,legacy)
 a=export(p);assert a['notebooks']==data['notebooks'] and not a['chats']
 restore(p,data)
 b=export(p);assert b['notebooks']==data['notebooks'] and b['chats']==data['chats']
 log('OK JSON download/upload, 1.1-shaped restore preserves notebooks, current restore retains branches')
 btn(p,'Chat tạm thời').click()
 p.locator('.reply-mode>button').click()
 p.locator('#choose-mode button').filter(has_text='Viết lách').click()
 p.locator('textarea[aria-label="Nhắn ChatAI"]').click()
 ask(p,'Ghi chú phiên riêng',12)
 a=open_book(p);a.fill('Dữ liệu không lưu')
 assert btn(p,'Lưu bản thảo').count()==0
 btn(p,'Đóng bản thảo').click()
 load(p)
 c=export(p)
 assert b['options']==c['options'] and b['chats']==c['chats'] and b['notebooks']==c['notebooks']
 assert 'Dữ liệu không lưu' not in str(c)
 log('OK temporary mode and draft do not leak into saved backup')
def suite(p):
 p.on('dialog',lambda d:d.accept())
 posts=[];mock(p,posts)
 load(p);navigation(p,posts);drafts(p);tabs(p);backups(p)
if __name__=='__main__':
 with server('run/chat'),browser() as p:
  launch('mini')
  try:suite(p)
  except:
   log('FAIL',p.locator('body').inner_text()[-680:]);p.screenshot(path='results/fail.png')
   raise
