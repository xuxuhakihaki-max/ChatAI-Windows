"""Start the real Go launcher in a scratch directory and switch actual local models."""
from browser_ui import *
import sys
def exercise(p,models):
 errors=[]
 p.on('pageerror',lambda e:errors.append(str(e)))
 p.set_default_timeout(24000)
 p.goto(url+'/')
 expect(p.locator('#models .model')).to_have_count(5,timeout=25000)
 session=None
 for index,model in enumerate(models):
  p.locator('#auto').click()
  expect(p.locator('#auto')).to_have_attribute('aria-pressed','true')
  label=next(x['name'] for x in client.get('/api/status').json()['models'] if x['id']==model and x['Ready'])
  p.locator('#models .model').filter(has_text=label).first.click()
  expect(p.locator('#go')).to_contain_text('Mở '+label)
  p.locator('#go').click()
  p.locator('.landing, .surface .answer').first.wait_for(timeout=235000)
  actual=status()
  assert actual['Phase']=='ready' and actual['ID']==model and actual['Session']!=session
  if session:
   # Old browser tabs have cached an earlier run. Server-side guard 
   # must reject the stale request even if both IDs are identical.
   code=client.post('/api/stop',headers={'X-ChatAI-Session':session},json={}).status_code
   assert code==409 and status()['Phase']=='ready'
   log('OK stale stop blocked at server, current process remained available')
  session=actual['Session']
  log('OK launch via UI',model,actual['Device'],actual['Note'])
  if not index:
   upload(p,{'chi.tsv':'Khu vực\tTiền\nĐông\t5000\nTây\t9988\nĐông\t100\nTây\t\n'})
   a=ask(p,'Tính tổng cột Tiền theo Khu vực',30)
   assert '5.100' in a and '9.988' in a and 'bỏ qua 1 ô trống' in a,a
   log('OK TSV totals using Go static assets and workers')
  else:
   expect(p.locator('.rich').last).to_contain_text('9.988')
   log('OK resumed selected chat on return to the launcher')
  p.locator('.pc-chip').click()
  p.locator('#back').wait_for()
  p.locator('#back').click()
  expect(p.locator('#check-open')).to_be_enabled(timeout=35000)
  assert status()['Phase']=='idle'
  log('OK stop from UI returned idle')
 p.locator('#exit').click()
 expect(p.locator('#title')).to_have_text('Đã tắt ChatAI')
 assert not errors,errors
 log('OK no JS errors and launcher exited')
if __name__=='__main__':
 with server('run/chat'),browser(1366,768) as p:
  try:exercise(p,sys.argv[1:] or ['mini','mini','vision'])
  except:
   log(p.locator('body').inner_text()[-530:])
   raise
