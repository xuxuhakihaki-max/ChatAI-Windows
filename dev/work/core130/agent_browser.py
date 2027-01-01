"""End-to-end paired browser test. The Go fixture uses fake desktop actions
and a deterministic planner. No real user window, key or file is touched."""
from pathlib import Path
import os
from playwright.sync_api import sync_playwright,expect

pcbase='http://127.0.0.1:18186'
phonebase='https://192.168.50.24:18186'
def shot(p,name):
 if os.environ.get('QA_SHOTS'):p.screenshot(path=str(Path(os.environ['QA_SHOTS'])/(name+'.png')))
def btn(p,name):return p.get_by_role('button',name=name,exact=True)
def submit(p,text):
 field=p.get_by_role('textbox',name='Nhắn ChatAI')
 send=btn(p,'Gửi tin nhắn')
 # Let the prior stream finish clearing its input before filling the next turn.
 expect(send).to_be_visible(timeout=10000)
 expect(field).to_be_editable()
 field.fill(text)
 expect(send).to_be_enabled()
 send.click()
def browser_test(browser):
 pc=browser.new_page(viewport={'width':1200,'height':810},permissions=['microphone'])
 phone=browser.new_page(is_mobile=True,has_touch=True,device_scale_factor=1,viewport={'width':360,'height':800})
 errs=[]
 for page in (pc,phone):
  page.set_default_timeout(16000)
  page.on('pageerror',lambda e:errs.append(str(e)))
  page.route('**/api/tts',lambda r:r.fulfill(content_type='audio/mpeg',body=Path(os.environ['QA_MP3']).read_bytes()))
 try:
  pc.goto(pcbase);pc.locator('[data-lan-open]').click();pc.locator('#lan-enable').click()
  expect(pc.locator('#lan-code')).to_be_visible()
  phone.goto(pc.locator('#lan-link').input_value())
  phone.wait_for_url(phonebase+'/chatai.html')
  pc.goto(pcbase+'/chatai.html')
  btn(pc,'AI Agent').click()
  mode=pc.get_by_role('switch',name='Bật tắt Agent')
  expect(mode).to_have_attribute('aria-checked','false')
  assert pc.locator('.ag-panel select option').count()==5
  pc.locator('.ag-panel select').select_option('qwen3:14b')
  expect(pc.locator('.ag-panel select')).to_have_value('qwen3:14b')
  mode.click()
  expect(mode).to_have_attribute('aria-checked','true')
  shot(pc,'agent-panel')
  btn(pc,'Đóng bảng Agent').click()
  expect(phone.locator('main>header>.ag-stop')).to_be_visible(timeout=8000)
  for width in (320,360,390,430):
   phone.set_viewport_size({'width':width,'height':804})
   for selector in ['.ag-chip','main>header>.ag-stop','.composerbar','.voice-enter']:
    box=phone.locator(selector).bounding_box()
    assert box and box['x']>=0 and box['x']+box['width']<=width+1,(selector,box)
   assert phone.evaluate('document.documentElement.scrollWidth<=innerWidth')
   if width==320:shot(phone,'agent-320')
  phone.locator('main>header>.ag-stop').tap()
  expect(pc.locator('main>header>.ag-stop')).to_be_hidden(timeout=8000)
  print('PASS model switch, PC arm, phone revoke, HTTPS widths 320–430')
  submit(pc,'Xin chào bạn')
  expect(pc.locator('.answer').last).to_contain_text('PC đã nhận câu hỏi.')
  submit(pc,'đóng tab')
  expect(pc.locator('.answer').last).to_contain_text('chỉ khả dụng trên Windows')
  print('PASS typed quick command routed with single-use permit to the Linux stub')
  submit(phone,'Soạn giúp mình một bản nháp nhé')
  expect(pc.locator('.ag-confirm')).to_contain_text('Chào bạn, đây là bản nháp!')
  assert not phone.locator('.ag-confirm').count()
  shot(pc,'agent-confirm')
  btn(pc,'Cho phép một lần').click()
  expect(phone.locator('.answer').last).to_contain_text('Đã nhập bản nháp.')
  btn(phone,'AI Agent').click()
  expect(phone.locator('.ag-panel ol')).to_contain_text('input_control')
  shot(phone,'agent-log')
  btn(phone,'Đóng bảng Agent').tap()
  print('PASS chat fallback, PC-only consent for a phone task, shared action log')
  submit(pc,'Soạn một bản nháp khác nhé')
  btn(pc,'Từ chối').click()
  expect(pc.locator('.answer').last).to_contain_text('từ chối')
  submit(pc,'Bạn cứ chờ ở đây nhé')
  expect(pc.locator('.ag-chip span')).to_contain_text('Bước')
  pc.keyboard.press('Escape')
  expect(pc.locator('.answer').last).to_contain_text('dừng')
  expect(pc.locator('main>header>.ag-stop')).to_be_hidden()
  expect(phone.locator('main>header>.ag-stop')).to_be_hidden(timeout=8000)
  submit(pc,'Xin bạn chờ thêm một chút')
  expect(pc.locator('.ag-chip span')).to_contain_text('Bước')
  expect(phone.locator('main>header>.ag-stop')).to_be_visible(timeout=8000)
  phone.locator('main>header>.ag-stop').tap()
  expect(pc.locator('.answer').last).to_contain_text('ngắt')
  print('PASS denied action, Esc in PC and paired phone Dừng while planner pending')
  expect(pc.locator('main>header>.ag-stop')).to_be_hidden()
  submit(phone,'Bạn chờ thêm chút nữa nhé')
  expect(phone.locator('.ag-chip span')).to_contain_text('Bước')
  expect(pc.locator('main>header>.ag-stop')).to_be_visible(timeout=8000)
  pc.locator('main>header>.ag-stop').click()
  expect(phone.locator('.answer').last).to_contain_text('ngắt')
  submit(phone,'Xin chào lần nữa')
  expect(phone.locator('.answer').last).to_contain_text('PC đã nhận câu hỏi.')
  expect(pc.locator('main>header>.ag-stop')).to_be_hidden(timeout=8000)
  print('PASS phone task, PC stop, immediate phone follow-up after delayed release')
  pc.evaluate("""()=>{ window.vms=[];window.inputGains=[]
   Object.defineProperty(navigator.mediaDevices,'getUserMedia',{configurable:true,value:async()=>{
    const ctx=new AudioContext(),dest=ctx.createMediaStreamDestination(),src=ctx.createOscillator(),gain=ctx.createGain()
    src.connect(gain).connect(dest);gain.gain.value=.13;src.start();await ctx.resume()
    window.vms.push(dest.stream.getAudioTracks()[0])
    window.inputGains.push(gain)
    if(window.vms.length===1)setTimeout(()=>{gain.gain.value=0},1050)
    else gain.gain.value=0
    return dest.stream
   }})}""")
  words=[]
  def audio(r):
   if r.request.url.endswith('/status'):return r.fulfill(json={'model':'ggml-small-q5_1.bin'})
   words.append(len(r.request.post_data_json['pcm']))
   return r.fulfill(json={'text':'Bạn chờ một chút nhé' if len(words)==1 else 'Dừng lại!'})
  pc.route('**/api/voice/*',audio)
  btn(pc,'Chế độ giọng nói').click()
  expect(pc.locator('.vm-head .ag-stop')).to_be_visible(timeout=13000)
  pc.wait_for_function('vms.length>=2 && inputGains.length>=2')
  pc.evaluate("()=>{const mic=inputGains[1];mic.gain.value=.15;setTimeout(()=>{mic.gain.value=0},720)}")
  expect(pc.locator('.vm-reply')).to_contain_text('dừng',timeout=14000)
  assert len(words)>=1 and pc.evaluate('vms.length>=2'),words
  btn(pc,'Đóng chế độ giọng nói').click()
  assert pc.evaluate("vms.every(t=>t.readyState==='ended')")
  print('PASS Voice Mode new speech interrupts pending planner, synthetic PCM, releases mic')
  assert not errs,errs
 except Exception:
  shot(pc,'err-agent-pc');shot(phone,'err-agent-phone')
  print(errs,pc.locator('body').inner_text()[-500:],phone.locator('body').inner_text()[-300:])
  raise
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path=os.environ.get('TEST_CHROMIUM') or None,args=['--no-sandbox','--disable-dev-shm-usage','--disable-gpu','--disable-background-networking','--no-proxy-server','--use-fake-device-for-media-stream','--use-fake-ui-for-media-stream','--host-resolver-rules=MAP 192.168.50.24 127.0.0.2','--ignore-certificate-errors-spki-list='+os.environ['QA_LAN_SPKI']])
 try:browser_test(b)
 finally:b.close()
