"""Cross-model round trip on the real launcher. Public synthetic text only.
Usage with harness.py, Chromium and the instrumented Linux bundle in run/:
python switch_real.py mini four pro nova mini
"""
from browser_ui import *
def workers():
 out=set()
 for exe in Path('/proc').glob('[0-9]*/exe'):
  try:
   if exe.readlink().name=='llama-server':out.add(int(exe.parent.name))
  except OSError:continue
 return out
def switches(p,models):
 issues=[];traffic=[];sessions=set();samples=[]
 p.on('pageerror',lambda e:issues.append(str(e)))
 p.on('crash',lambda *_:issues.append('crash'))
 p.on('request',lambda req:traffic.append(req.post_data_json) if req.url.endswith('/v1/chat/completions') else None)
 p.on('request',lambda req:issues.append('unwanted external query') if req.url.endswith('/api/web') else None)
 p.set_default_timeout(30000)
 p.goto(url+'/')
 marker='LAM-316'
 draft='Câu chờ 0'
 previous=None
 field=p.locator('textarea[aria-label="Nhắn ChatAI"]')
 for i,mid in enumerate(models):
  if Path('results/halt').exists():break
  item=next(m for m in client.get('/api/status').json()['models'] if m['id']==mid)
  assert item['Ready'],mid+' missing files'
  assert status()['Phase']=='idle'
  assert not workers()
  p.locator('#auto').click()
  p.locator('#models button').filter(has_text=item['name']).first.click()
  expect(p.locator('#go')).to_contain_text('Mở '+item['name'])
  start=time.monotonic()
  log('opening',mid)
  p.locator('#go').click()
  p.locator('.landing, .surface .answer').first.wait_for(timeout=292000)
  state=status()
  assert state['Phase']=='ready' and state['ID']==mid and state['Session'] not in sessions
  sessions.add(state['Session'])
  assert len(workers())==1,workers()
  load_s=round(time.monotonic()-start,2)
  if previous:
   code=client.post('/api/stop',headers={'X-ChatAI-Session':previous},json={}).status_code
   assert code==409 and status()['Phase']=='ready'
   expect(field).to_have_value(draft)
   expect(p.locator('.user').first).to_contain_text(marker)
   expect(p.locator('.feedback')).to_have_count(i)
  previous=state['Session']
  prompt='Mã học tập của nhóm Xanh là '+marker+'. Hãy chép đúng mã này, chỉ ghi mã.' if not i else 'Nhóm Xanh có mã học tập nào trong câu hỏi đầu tiên? Chỉ ghi mã, không giải thích.'
  n=len(traffic)
  started=time.monotonic()
  answer=ask(p,prompt,420)
  inference=round(time.monotonic()-started,2)
  assert len(traffic)==n+1 and marker in str(traffic[-1]['messages']),str(traffic[-1])[:200]
  expect(p.locator('.answer').last.locator('.rich')).to_be_visible()
  assert not p.locator('.answer').last.get_by_text('Thử lại',exact=True).count()
  draft='Ghi chú chưa gửi số '+str(i+1)
  field.fill(draft)
  p.locator('.pc-chip').click()
  p.locator('#back').wait_for()
  start=time.monotonic()
  p.locator('#back').click()
  expect(p.locator('#check-open')).to_be_enabled(timeout=50000)
  assert status()['Phase']=='idle' and not workers(),workers()
  assert not issues,issues
  report=dict(id=mid,index=i+1,load=load_s,reply=inference,stop=round(time.monotonic()-start,2),device=state['Device'],sent_marker=True,answered_marker=marker in answer,history_pairs=i+1,released=True)
  samples.append(report)
  log('OK',report)
  with Path('results/switch-live.jsonl').open('a') as f:print(json.dumps(report,ensure_ascii=False),file=f,flush=True)
 p.locator('#exit').click()
 expect(p.locator('#title')).to_have_text('Đã tắt ChatAI')
 log('OK',len(samples),'real generations, no duplicate worker, preserved history and typed text, no JS errors, recall',sum(x['answered_marker'] for x in samples))
if __name__=='__main__':
 with server('run/chat'),browser(1366,820) as p:
  try:switches(p,sys.argv[1:] or ['mini','four','pro','nova','mini'])
  except:
   log('FAILED',p.locator('body').inner_text()[-450:]);raise
