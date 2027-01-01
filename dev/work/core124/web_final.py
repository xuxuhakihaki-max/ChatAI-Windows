"""Final UI contract. Keep the original Auto Web Search scenarios, adapt controls to direct links and the Sources panel."""
from fixture import *
def suite(p,s):
 load(p)
 p.set_default_timeout(13500)
 field=p.locator('textarea[aria-label="Nhắn ChatAI"]')
 requests=[];errors=[];blocked=[]
 p.on('pageerror',lambda e:errors.append(str(e)))
 mode='live'
 hits=[dict(title='Bài nguồn '+str(i),url='https://paper'+str(i)+'.example.vn/article',text='Nội dung kiểm chứng '+str(i)) for i in range(7)]
 def route(r):
  data=r.request.post_data_json
  requests.append(data)
  assert set(data)<=set(['query','period','news'])
  if mode=='hold':blocked.append(r);return
  if mode=='bad':r.fulfill(status=503,body='temporary outage');return
  if mode=='upstream':r.fulfill(json={'results':[]},headers={'X-ChatAI-Web':'unavailable'});return
  if mode=='empty':r.fulfill(json={'results':[]});return
  if mode=='lost':r.abort('internetdisconnected');return
  r.fulfill(json={'results':hits})
 p.route("**/api/web",route)
 s.next=lambda req:['Một câu trả lời.']
 ask(p,'Xin chào, mật mã của bài tập là ABC-private')
 ask(p,'Viết hàm Python tính giá trị biến năm 2026')
 ask(p,'Tóm tắt câu này, giá vàng hôm nay.')
 ask(p,'Tin mới nhất cho tài khoản abc@sample.org')
 assert not requests
 fresh(p)
 upload(p,{'noi-bo.txt':'Nội dung tài liệu tuyệt mật XYZ-123'})
 ask(p,'Tin mới nhất về gói dữ liệu năm 2026')
 assert not requests
 log('OK conversation, personal data, code, summarization, file with time-related words skip web')
 fresh(p)
 ask(p,'Tên lớp học của tôi là HN-private')
 field.fill('Tin tức công nghệ Việt Nam mới nhất?')
 expect(p.locator('.web-preview')).to_contain_text('công nghệ Việt Nam')
 assert not requests
 s.next=lambda req:['Tin số một [1], tiếp theo [3].']
 ask(p,field.input_value())
 assert requests==[dict(query='công nghệ Việt Nam',period='w',news=True)],requests
 assert 'private' not in str(requests) and 'XYZ-123' not in str(requests)
 assert 'Nội dung kiểm chứng 3' in str(s.posts[-1]) and 'Nội dung kiểm chứng 4' not in str(s.posts[-1])
 assert all(h['url'] not in str(s.posts[-1]) for h in hits)
 expect(p.locator('.web-row a')).to_have_count(4)
 expect(p.locator('.web-row a').first).to_have_attribute('rel','noopener noreferrer')
 chip=p.locator('.inline-cite').last
 expect(chip).to_have_attribute('href',hits[2]['url'])
 expect(chip).to_have_attribute('title',hits[2]['title'])
 expect(chip).to_have_attribute('target','_blank')
 expect(p.locator('.web-done summary')).to_have_text('Đã tìm kiếm trên web')
 btn(p,'Nguồn').click()
 expect(p.locator('dialog.web-panel')).to_be_visible()
 expect(p.locator('.web-row a').nth(2)).to_have_attribute('href',hits[2]['url'])
 p.keyboard.press('Escape')
 expect(p.locator('dialog.web-panel')).not_to_be_visible()
 log('OK sends only displayed query, four compact excerpts, safe outgoing links and matching citations')
 p.locator('.user').last.hover()
 p.locator('.user').last.get_by_title('Sửa câu hỏi').click()
 edit=p.locator('.question-edit textarea')
 edit.fill('Giá xe máy ở Việt Nam hôm nay?');edit.press('Control+Enter')
 expect(p.locator('.history-pager span').last).to_have_text('2/2')
 expect(p.locator('.feedback')).to_have_count(2)
 assert len(requests)==2 and requests[-1]['query'].startswith('Giá xe'),requests
 p.locator('.user').last.hover();btn(p,'Phiên bản trước').click()
 expect(p.locator('.web-row a')).to_have_count(4)
 snap=export(p)
 restore(p,snap)
 p.locator('.histtitle').filter(has_text='Tên lớp học').first.click()
 expect(p.locator('.web-row a')).to_have_count(4)
 assert len(requests)==2
 log('OK edited question triggers new search, restored versions retain their own refs without another request')
 fresh(p)
 mode='bad'
 s.next=lambda req:['Kiến thức trên máy.']
 for status in ['bad','upstream','empty','lost','hold']:
  mode=status
  n=len(s.posts)
  start=time.monotonic()
  ask(p,'Thời tiết Hà Nội hôm nay?',20)
  elapsed=time.monotonic()-start
  assert len(s.posts)==n+1 and 'Không lấy được nguồn trực tuyến' in str(s.posts[-1])
  expect(p.locator('.answer').last.locator('.web-offline')).to_have_text('Không tìm thấy nguồn phù hợp — trả lời bằng kiến thức cục bộ' if mode=='empty' else 'Đang ngoại tuyến — trả lời bằng kiến thức cục bộ')
  assert p.locator('.answer').last.locator('.web-row').count()==0
  if status=='hold':assert elapsed<14 and elapsed>=7.6,elapsed
  log('OK offline fallback',status,'seconds',round(elapsed,2))
 n=len(s.posts);mode='hold'
 field.fill('Lịch thi đấu bóng đá mới nhất');btn(p,'Gửi tin nhắn').click()
 p.get_by_text('Đang tìm kiếm trên web...',exact=True).wait_for()
 btn(p,'Dừng trả lời').click()
 expect(p.locator('[title="Dừng trả lời"]')).to_have_count(0)
 expect(p.locator('.answer').last).to_contain_text('Đã dừng')
 assert len(s.posts)==n
 mode='live'
 p.locator('.answer').last.get_by_title('Trả lời lại').click()
 expect(p.locator('.answer').last.locator('.web-row a')).to_have_count(4)
 assert len(s.posts)==n+1
 log('OK Stop during web search does not call local model; retry succeeds')
 p.evaluate("Object.defineProperty(navigator,'onLine',{value:false,configurable:true})")
 n=len(requests)
 ask(p,'Giá vàng hôm nay?',8)
 assert len(requests)==n
 expect(p.locator('.answer').last.locator('.web-offline')).to_be_visible()
 log('OK browser offline uses no request, no JS errors',errors)
 for r in blocked:
  try:r.abort()
  except Exception:pass
 p.wait_for_timeout(100)
 assert not errors
if __name__=='__main__':
 with fixture() as s,browser() as p:
  try:suite(p,s)
  except:
   log('UI',p.locator('body').inner_text()[-530:])
   p.screenshot(path='results/web-ui-fail.png')
   raise
