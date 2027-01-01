"""Deliberate latency, launch cancellation and concurrent local tabs using a fake status service."""
from fixture import *
import sys
class Launcher(Fixture):
 def do_GET(self):
  if self.path!='/api/status':return super().do_GET()
  s=self.server
  s.calls+=1
  s.active+=1
  s.peak=max(s.peak,s.active)
  state=s.state.copy()
  time.sleep(s.delay)
  s.active-=1
  models=[dict(name='Mini 0.6B',id='mini',model='Mini',Have=10,Total=10,Ready=True),dict(name='Vision 8B',id='pro',model='Vision',Have=0,Total=7000000000,Ready=False)]
  try:self.send(json.dumps(dict(models=models,state=state,check=None)),'application/json')
  except (BrokenPipeError,ConnectionResetError):pass
 def do_POST(self):
  s=self.server
  obj=json.loads(self.rfile.read(int(self.headers['Content-Length'])))
  s.posts.append((self.path,obj,self.headers.get('X-ChatAI-Session')))
  if self.path=='/api/start':
   s.state.update(ID=obj['ID'],Phase='loading',Session='one',Note='Đang nạp thử')
  elif self.path=='/api/stop':
   if s.state['Session']!=self.headers.get('X-ChatAI-Session'):
    self.send_error(409);return
   s.state.update(ID='',Phase='idle',Session='',Note='')
  self.send('true','application/json')

def check(p,s):
 p.goto(url+'/start.html')
 p.wait_for_timeout(2750)
 log('Status takes',s.delay,'seconds. Model buttons',p.locator('#models .model').count(),'calls',s.calls,'peak simultaneous',s.peak)
 if '--before' in sys.argv:return
 assert s.peak==1
 expect(p.locator('#models .model')).to_have_count(2)
 expect(p.locator('#go')).to_be_enabled()
 p.locator('#cpu').click()
 expect(p.locator('#cpu')).to_have_attribute('aria-pressed','true')
 p.locator('#models .model').last.click()
 p.locator('#go').click()
 expect(p.locator('#go')).to_have_text('Dừng tác vụ')
 assert s.posts[0][1]=={'CPU':True,'ID':'pro'},s.posts
 s.delay=0.01
 p.locator('#go').click()
 expect(p.locator('#go')).to_contain_text('Tải và mở')
 assert s.posts[1][2]=='one' and s.state['Phase']=='idle'
 log('OK device preference and selected model sent, cancel clears loading state')
 s.state.update(Phase='ready',ID='mini',Session='two',Device='CPU')
 expect(p.locator('#back')).to_be_visible()
 # Simulate an intervening stop and restart of the very same model.
 s.state.update(Session='three')
 p.locator('#back').click()
 expect(p.locator('#go')).to_be_enabled()
 assert s.state['Session']=='three' and s.state['Phase']=='ready'
 assert s.posts[-1][2]=='two'
 p.locator('#back').click()
 expect(p.locator('#back')).to_be_hidden()
 assert s.posts[-1][2]=='three' and s.state['Phase']=='idle'
 log('OK stale stop refused, fresh session stop allowed')
 p.locator('#help').click()
 btn(p,'Đã hiểu').click()
 p.locator('#exit').click()
 expect(p.locator('#title')).to_have_text('Đã tắt ChatAI')
 expect(p.locator('#go')).to_be_hidden()
 log('OK help and exit')

if __name__=='__main__':
 with Server(('127.0.0.1',18186),Launcher) as s,browser() as p:
  s.state=dict(ID='',Phase='idle',Device='',Session='',P=0,Note='')
  s.calls=s.active=s.peak=0
  s.delay=1.2
  s.posts=[]
  threading.Thread(target=s.serve_forever,daemon=True).start()
  errors=[]
  p.on('pageerror',lambda e:errors.append(str(e)))
  try:check(p,s)
  finally:s.shutdown()
  assert not errors,errors
