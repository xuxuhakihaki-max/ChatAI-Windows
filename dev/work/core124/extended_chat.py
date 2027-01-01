"""Many sends in one already large conversation. Synthetic SSE, real Chromium and IndexedDB."""
from perf_ui import *
from statistics import median
def run(p,s,n,turns):
 failures=[]
 p.on('pageerror',lambda exc:failures.append(str(exc)))
 p.on('crash',lambda *_:failures.append('crash'))
 p.set_default_timeout(30000)
 load(p)
 rec=workload(n)
 messages=rec['chats'][0]['messages']
 messages[n//2*2]['text']='Ký hiệu lô hàng Trúc Mai là ZP-8032.'
 messages[n//2*2+1]['text']='Đã nhận ký hiệu ZP-8032.'
 restore(p,rec)
 title=p.locator('.histtitle').first
 field=p.locator('textarea[aria-label="Nhắn ChatAI"]')
 title.click()
 expect(p.locator('.bubble').last).to_contain_text(str(n),timeout=20000)
 p.evaluate('''() => { window.keyTimes=[]; document.addEventListener('input', ev=>{
   if(!ev.target.matches('textarea[aria-label="Nhắn ChatAI"]'))return;
   const t=performance.now();
   queueMicrotask(()=>{ void document.body.offsetHeight; window.keyTimes.push(performance.now()-t) });
 },true) }''')
 s.next=lambda req:['Lời đáp '+str(len(s.posts)),0.08,' hoàn tất.']
 start=time.monotonic()
 total=[];liveNodes=[];counts=[]
 for i in range(1,turns+1):
  if Path('results/halt').exists():return
  stamp=time.monotonic()
  q='Mã ký hiệu lô hàng Trúc Mai là gì?' if i%10==0 else 'Nội dung kiểm tra lượt '+str(i)
  field.fill(q)
  p.locator('button[title="Gửi tin nhắn"]').click()
  target='Lời đáp '+str(i)+' hoàn tất.'
  expect(p.locator('.answer .rich').last).to_have_text(target,timeout=35000)
  p.locator('[title="Dừng trả lời"]').wait_for(state='detached')
  if i%10==0:assert 'ZP-8032' in str(s.posts[-1]['messages']),i
  assert len(s.posts)==i and not failures,(len(s.posts),i,failures)
  assert len(s.posts[-1]['messages'])<=24
  total.append(round((time.monotonic()-stamp)*1000))
  counts.append(p.locator('.bubble').count())
  assert counts[-1]<=20
  liveNodes.append(p.locator('*').count())
  if i%10==0:
   log('OK',i,'pairs added, context restored, median ms',median(total[-10:]),'nodes',liveNodes[-1])
 times=p.evaluate('window.keyTimes')
 field.fill('Câu còn đang gõ')
 before=export(p)
 assert len(before['chats'][0]['messages'])==2*(n+turns)
 p.reload()
 title.click()
 expect(field).to_have_value('Câu còn đang gõ',timeout=18000)
 expect(p.locator('.answer .rich').last).to_have_text(target,timeout=18000)
 after=export(p)
 assert after['chats']==before['chats']
 assert after['chats'][0]['messages'][:n*2]==before['chats'][0]['messages'][:n*2]
 assert all(after['chats'][0]['messages'][i]['text']==m['text'] for i,m in enumerate(messages))
 assert not failures
 log('OK',n+turns,'pairs, exported/reloaded, context, next draft retained. Max visible pairs',max(counts),'max DOM nodes',max(liveNodes),'input microtask ms median',round(median(times),1),'max',round(max(times),1),'elapsed seconds',round(time.monotonic()-start,1))
if __name__=='__main__':
 with fixture() as s,browser() as p:run(p,s,int(sys.argv[1]),int(sys.argv[2]))
