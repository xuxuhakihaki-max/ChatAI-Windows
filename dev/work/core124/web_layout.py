"""Click and layout checks with synthetic publishers. No external site is contacted."""
from fixture import *
def run(p,s):
 errors=[];pending=[];requests=[];outbound=[]
 p.on('pageerror',lambda e:errors.append(str(e)))
 p.set_default_timeout(11000)
 load(p)
 loc=p.locator
 def snap(label):
  target=os.environ.get('QA_SHOTS')
  if target:
   p.wait_for_timeout(290)
   p.screenshot(path=str(Path(target)/(label+'.png')))
 def serve(r):
  pending.append(r);requests.append(r.request.post_data_json)
 p.route('**/api/web',serve)
 def article(r):
  outbound.append(r.request.url)
  r.fulfill(body='<!doctype html><title>Source test</title>',content_type='text/html')
 p.context.route('https://**/*',article)
 hits=[
  {'title':'Mưa rào về chiều tại miền Đông Nam Bộ','url':'https://www.vnexpress.net/mua','text':'Trời nhiều mây, nhiệt độ ban ngày khoảng 27–31°C. Mưa rào có thể xuất hiện vào cuối ngày.','published':'2026-12-29T20:00:00Z'},
  {'title':'Thời tiết tại Đồng Nai trong ngày','url':'https://tuoitre.vn/du-bao','text':'Gió nhẹ vào sáng sớm. Nhiệt độ giảm nhẹ vào chiều tối, một số khu vực có mưa.'},
  {'title':'Bản tin dự báo mưa cuối ngày','url':'https://news.google.com/rss/articles/demo','publisher':'Thanh Niên','published':'2026-12-30T01:10:00Z','text':'Các khu vực phía nam có khả năng mưa rào và dông cục bộ.'},
  {'title':'Dự báo chi tiết theo giờ','url':'https://vietnamnet.vn/du-bao','text':'Theo dõi dự báo trong ngày trước khi di chuyển và chuẩn bị áo mưa nếu ra ngoài muộn.'}
 ]
 s.next=lambda req:['Sáng nay ở **Đồng Nai** trời nhiều mây, nhiệt độ khoảng **27–31°C**. [1]\n\n',.2,
  'Chiều tối có thể có mưa rào. Nếu mày đi xe máy, nên mang theo áo mưa. [2, 3]']
 field=loc('textarea[aria-label="Nhắn ChatAI"]')
 field.fill('Thời tiết Đồng Nai hôm nay thế nào?')
 btn(p,'Gửi tin nhắn').click()
 expect(loc('.web-busy')).to_have_text('Đang tìm kiếm trên web...')
 expect(loc('.web-busy svg')).to_be_visible()
 assert loc('.web-busy span').evaluate('node=>getComputedStyle(node).animationName')!='none'
 snap('search')
 assert pending
 pending.pop().fulfill(json={'results':hits})
 expect(loc('.sources-trigger')).to_be_visible()
 assert loc('.inline-cite').all_inner_texts()==['vnexpress.net','tuoitre.vn','Thanh Niên']
 assert len(requests)==1 and not outbound
 snap('answer')
 summary=loc('.web-done summary')
 summary.click()
 expect(loc('.web-query')).to_contain_text('Đồng Nai')
 assert loc('.web-trace a').count()==4
 snap('expanded')
 summary.click()
 chip=loc('.web-cite').first
 chip.hover()
 expect(chip).to_have_attribute('title',hits[0]['title'])
 with p.expect_popup() as window:chip.click()
 new=window.value
 new.wait_for_load_state()
 assert new.url==hits[0]['url']
 assert new.evaluate('window.opener===null')
 new.close()
 p.bring_to_front()
 log('OK web search, status disclosure, three direct chips and safe new tab. No background icon requests.')
 btn(p,'Nguồn').click()
 panel=loc('.web-panel[open]')
 expect(panel).to_be_visible()
 expect(panel.locator('.web-row')).to_have_count(4)
 expect(panel.locator('.web-row').first).to_contain_text('30/12/2026')
 expect(panel.locator('.web-row').nth(1).locator('small')).to_have_count(0)
 expect(panel.locator('.web-row').nth(2)).to_contain_text('Thanh Niên')
 snap('panel')
 with p.expect_popup() as window:panel.locator('.web-row a').nth(1).click()
 new=window.value
 new.wait_for_load_state()
 assert new.url==hits[1]['url']
 new.close()
 p.bring_to_front()
 btn(p,'Đóng danh sách nguồn').click()
 expect(loc('.sources-trigger')).to_be_focused()
 btn(p,'Giao diện tối').click()
 expect(loc('html')).to_have_attribute('data-theme','night')
 snap('dark')
 btn(p,'Nguồn').click()
 snap('night-panel')
 p.keyboard.press('Escape')
 expect(panel).to_have_count(0)
 for width,height in [(360,650),(414,778),(768,720),(1366,768)]:
  p.set_viewport_size(dict(width=width,height=height))
  expect(summary).to_be_visible()
  assert p.evaluate("document.documentElement.scrollWidth<=innerWidth"),width
  btn(p,'Nguồn').click()
  p.wait_for_timeout(300)
  box=panel.bounding_box()
  assert box['x']>=-1 and box['y']>=-1 and box['x']+box['width']<=width+1 and box['y']+box['height']<=height+1,box
  assert panel.locator('.web-panel-list').evaluate('e=>e.scrollWidth<=e.clientWidth+1')
  if width==360:snap('narrow')
  p.keyboard.press('Escape')
  expect(panel).to_have_count(0)
 log('OK list details, date when supplied, four sizes, light/dark, Escape and focus restoration')
 assert len(outbound)==2,outbound
 p.emulate_media(reduced_motion='reduce')
 field.fill('Tin mới nhất về giao thông Đồng Nai?')
 btn(p,'Gửi tin nhắn').click()
 expect(loc('.web-busy')).to_be_visible()
 assert loc('.web-busy span').evaluate('n=>getComputedStyle(n).animationName')=='none'
 s.next=lambda req:['Mình chưa thể xác nhận tình hình giao thông hiện tại.']
 pending.pop().abort('internetdisconnected')
 expect(loc('.feedback')).to_have_count(2)
 badge=loc('.web-offline').last
 expect(badge).to_have_text('Đang ngoại tuyến — trả lời bằng kiến thức cục bộ')
 assert badge.bounding_box()['y']<loc('.answer .rich').last.bounding_box()['y']
 snap('offline')
 log('OK reduced motion, offline badge placed before the local answer')
 assert not errors,errors
if __name__=='__main__':
 with fixture() as s,browser(1200,785) as p:
  try:run(p,s)
  except:
   log(p.locator('body').inner_text()[-540:])
   raise
