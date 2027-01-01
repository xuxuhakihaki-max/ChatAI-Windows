"""Repeated desktop workflows. SSE fixture is local, requests are synthetic.
Real IndexedDB and real app bundle. Leave the same page open over several
heartbeat intervals and alternate stateful actions with ongoing streams."""
from fixture import *
import statistics
def run(p,s,rounds):
 errors=[]; times=[];maxnodes=0
 p.on('pageerror',lambda e:errors.append(str(e)))
 p.on('crash',lambda *args:errors.append('Renderer crashed'))
 load(p)
 field=p.locator('textarea[aria-label="Nhắn ChatAI"]')
 p.set_default_timeout(15000)
 def reply(req):
  for idx in range(16):
   yield 'Từ '+str(idx)+' '
   yield .12
  yield '\n\n**Kết thúc**\n\n~~~js\nconsole.log(20)\n~~~\n'
 s.next=reply
 for j in range(rounds):
  if Path('results/halt').exists():return
  if j:fresh(p)
  title='Luyện tập số '+str(j+1)
  for i in range(9):
   if Path('results/halt').exists():return
   if i in (0,4):
    p.locator('.reply-mode>button').click()
    p.locator('#choose-mode>button').nth((i+j)%5).click()
   q=title+' vòng '+str(i)
   start=time.monotonic()
   field.fill(q)
   btn(p,'Gửi tin nhắn').click()
   p.locator('.live-answer').wait_for()
   times.append(round(1000*(time.monotonic()-start)))
   field.fill('Nội dung sắp gửi '+str(i))
   if i in (2,6):btn(p,'Dừng trả lời').click()
   expect(p.locator('.feedback')).to_have_count(i+1,timeout=18000)
   expect(field).to_have_value('Nội dung sắp gửi '+str(i))
   field.fill('')
   p.wait_for_timeout(350)
  p.locator('.user').nth(5).hover()
  p.locator('.user').nth(5).get_by_title('Sửa câu hỏi').click()
  p.locator('.question-edit textarea').fill(title+' sửa đổi')
  btn(p,'Gửi bản sửa').click()
  expect(p.locator('.feedback')).to_have_count(6,timeout=17000)
  btn(p,'Phiên bản trước').click()
  expect(p.locator('.feedback')).to_have_count(9)
  a=open_book(p);a.fill('print('+str(j)+')');save(p);btn(p,'Đóng bản thảo').click()
  nn=p.locator('*').count()
  maxnodes=max(maxnodes,nn)
  snap=export(p)
  assert len(snap['chats'])==j+1 and len(snap['notebooks'])==j+1
  assert len(snap['chats'][0]['messages'])==18 and len(snap['chats'][0]['variants'])==1
  assert not errors,errors
  log('OK round',j+1,'requests',len(s.posts),'chats',len(snap['chats']),'books',len(snap['notebooks']),'DOM nodes',nn,'send to preview median ms',statistics.median(times[-9:]))
  if (j+1)%5==0:
   p.reload();p.locator('.landing').wait_for()
   check=export(p)
   assert check['chats']==snap['chats'] and check['notebooks']==snap['notebooks']
   log('OK full page reload and JSON export match')
 log('OK soak complete, requests',len(s.posts),'errors',errors,'median send-to-preview',statistics.median(times),'max',max(times),'peak DOM nodes at sample points',maxnodes)
if __name__=='__main__':
 with fixture() as s,browser() as p:
  try:run(p,s,int(sys.argv[1]) if len(sys.argv)>1 else 20)
  except:log('FAIL',p.locator('body').inner_text()[-540:]);raise
