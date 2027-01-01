"""A fresh ephemeral browser imports a synthetic 250-turn record and types into it."""
from fixture import *
from statistics import median
def workload(n):
 def msg(i,role,text):return dict(id=role+str(i),ts=i+1,role=role,text=text)
 msgs=[]
 for i in range(n):
  msgs.extend([msg(i,'user','Câu hỏi thực hành '+str(i+1)),msg(i,'assistant','**Lời giải '+str(i+1)+'**\n\nBạn có thể đọc từng số và kiểm tra lại kết quả.\n\n~~~js\nfor(let i=0; i<5; i++){console.log(i+'+str(i)+')}\n~~~\n\nGiải thích thêm một ví dụ nhỏ.\n')])
 return dict(v=1,rev=1,chats=[dict(id='synthetic',title='Bộ thực hành',ts=1,pinned=False,messages=msgs,docs=[])],memory=[],files=[],notebooks=[],projects=[])
def measure(p,s,n):
 load(p)
 restore(p,workload(n))
 h=p.locator('.histtitle').filter(has_text='Bộ thực hành').first
 h.wait_for()
 start=time.perf_counter()
 h.click()
 p.locator('.thread').wait_for(timeout=60000)
 p.wait_for_function('n=>document.querySelector(".bubble:last-of-type")||document.querySelector(".bubble")',arg=n,timeout=30000)
 expect(p.locator('.bubble').last).to_have_text('Câu hỏi thực hành '+str(n))
 log('visible',p.locator('.bubble').count(),'of',n,'DOM nodes',p.locator('*').count(),'open ms',round(1000*(time.perf_counter()-start)))
 p.wait_for_timeout(400)
 f=p.locator('textarea[aria-label="Nhắn ChatAI"]')
 f.click()
 samples=[]
 for x in 'Hello, ChatAI!':
  t=time.perf_counter();p.keyboard.press(x)
  p.evaluate('document.body.offsetHeight')
  samples.append(round(1000*(time.perf_counter()-t)))
 expect(f).to_have_value('Hello, ChatAI!')
 log('key+layout ms median',median(samples),'max',max(samples),'samples',samples)
 if p.locator('.more-history').count():
  t=p.locator('.thread')
  t.evaluate('e=>e.scrollTop=0')
  original=p.locator('.bubble').first
  idx=int(original.inner_text().split()[-1])
  before=original.bounding_box()['y']
  btn(p,'Xem tin nhắn cũ hơn').click()
  p.wait_for_timeout(350)
  prev=p.get_by_text('Câu hỏi thực hành '+str(idx),exact=True)
  after=prev.bounding_box()['y']
  assert abs(after-before)<8,(after,before)
  log('OK earlier turns load without viewport jump',round(after-before,1))
  p.locator('.user').first.hover()
  p.locator('.user').first.get_by_title('Sửa câu hỏi').click()
  a=p.locator('.question-edit textarea')
  a.fill('Bài thực hành mới');a.press('Control+Enter')
  expect(p.locator('.bubble').last).to_have_text('Bài thực hành mới')
  p.locator('.user').last.hover()
  btn(p,'Phiên bản trước').click()
  expect(p.locator('.bubble').last).to_have_text('Câu hỏi thực hành '+str(n))
  btn(p,'Xuống cuối cuộc trò chuyện').click()
  expect(p.locator('.bubble').last).to_be_in_viewport()
  assert len(export(p)['chats'][0]['messages'])==n*2
  log('OK edit and restore early version; all',n*2,'messages exported')
if __name__=='__main__':
 with fixture() as s,browser() as p:measure(p,s,int(sys.argv[1]) if len(sys.argv)>1 else 250)
