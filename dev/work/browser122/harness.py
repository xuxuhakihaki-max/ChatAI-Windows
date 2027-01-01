from playwright.sync_api import sync_playwright
import time,subprocess,os,sys,json,pathlib,contextlib,signal,httpx,traceback,datetime
from pathlib import Path
APP=Path(os.environ.get('CHAT_APP',Path(__file__).resolve().parents[3]/'app')).resolve()
Path('results/p1').mkdir(exist_ok=True,parents=True)
url='http://127.0.0.1:18186'
client=httpx.Client(base_url=url,trust_env=False,timeout=400,headers={'Origin':url})
def log(*a): print(time.strftime('%H:%M:%S'), *a, flush=True)
def req(endpoint,data={}): return client.post('/api/'+endpoint,json=data)
def status(): return client.get('/api/status').json()['state']
def launch(name):
 req('stop')
 assert req('start',dict(ID=name,CPU=True)).status_code==200
 for i in range(240):
  s=status()
  if s['Phase']=='ready':log('Loaded',s);return
  if s['Phase']=='error':raise RuntimeError(s)
  time.sleep(1)
 raise RuntimeError('failed to load '+name)
@contextlib.contextmanager
def server(name='test/base'):
 proc=subprocess.Popen([name,'--no-browser'],stdout=subprocess.DEVNULL,start_new_session=True)
 try:
  for _ in range(50):
   try:
    if client.get('/api/id').is_success:break
   except Exception:pass
   time.sleep(.1)
  yield proc
 finally:
  if proc.poll()==None:
   try:req('exit');proc.wait(8)
   except:os.killpg(proc.pid,signal.SIGKILL);proc.wait()
@contextlib.contextmanager
def browser(width=1380,height=850):
 with sync_playwright() as p:
  b=p.chromium.launch(executable_path=os.environ.get('TEST_CHROMIUM') or None,args=['--no-sandbox','--disable-dev-shm-usage','--disable-gpu','--disable-software-rasterizer','--no-zygote','--single-process'])
  context=b.new_context(viewport={'width':width,'height':height},accept_downloads=True)
  page=context.new_page()
  page.set_default_timeout(18000)
  page.on('pageerror',lambda err:log('JS Error',err))
  page.on('console',lambda m:log('browser',m.text[:200]) if m.type=='error' else None)
  try:yield page
  finally:b.close()
def ask(p,q,timeout=250):
 n=p.locator('.feedback').count()
 assert not p.locator('[title="Dừng trả lời"]').count()
 p.locator('textarea[aria-label="Nhắn ChatAI"]').fill(q)
 p.locator('button[title="Gửi tin nhắn"]').click()
 p.wait_for_function('n=>!document.querySelector(\'[title="Dừng trả lời"]\') && document.querySelectorAll(".feedback").length>n',arg=n,timeout=timeout*1000)
 a=p.locator('.answer').last
 return a.locator('.rich').first.inner_text() if a.locator('.rich').count() else a.inner_text()
def upload(p,files):
 p.locator('input[type=file][multiple]').first.set_input_files([{'name':k,'mimeType':'text/plain','buffer':v.encode()} for k,v in files.items()])
 p.locator('.filechips').wait_for()
def fresh(p):
 p.get_by_role("button",name='Cuộc trò chuyện mới',exact=True).first.click()
 p.locator('.landing').wait_for()
