"""Two real browser contexts and Go LAN HTTP paths, with a simulated phone IP.
All requests stay in the local fixture. No Windows app or external site opens."""
import base64,io,json,os,re
from pathlib import Path
from playwright.sync_api import sync_playwright,expect
from PIL import Image
import zxingcpp

PC='http://127.0.0.1:18186'
PHONE='http://192.168.50.24:18186'
MP3=Path(os.environ['QA_MP3']).read_bytes()
def shot(p,name):
 if os.environ.get('QA_SHOTS'):p.screenshot(path=str(Path(os.environ['QA_SHOTS'])/(name+'.png')))
def browser_test(browser):
 pc=browser.new_context(permissions=['clipboard-read','clipboard-write'],viewport={'width':1060,'height':800}).new_page()
 def new_phone(width=390):
  return browser.new_context(proxy={'server':PC},is_mobile=True,has_touch=True,device_scale_factor=1,viewport={'width':width,'height':804}).new_page()
 phone=new_phone()
 errs=[];tts=[];clips=[];commands=[]
 for p in [pc,phone]:
  p.set_default_timeout(10000)
  p.on('pageerror',lambda e:errs.append(str(e)))
 def btn(p,name):return p.get_by_role('button',name=name,exact=True)
 def enable():
  pc.locator('[data-lan-open]').click()
  expect(pc.locator('.lan-dialog')).to_be_visible()
  pc.locator('#lan-enable').click()
  expect(pc.locator('#lan-enable')).to_have_attribute('aria-checked','true')
  expect(pc.locator('#lan-code')).to_be_visible()
 def decode():
  raw=pc.locator('#lan-code').screenshot()
  code=zxingcpp.read_barcode(Image.open(io.BytesIO(raw)))
  assert code,'unreadable QR'
  assert code.text==pc.locator('#lan-link').input_value() and code.text.startswith(PHONE+'/#join=')
  return code.text
 def audio(r):
  assert r.request.headers.get('x-chatai-model')=='mini'
  tts.append(r.request.post_data_json['text'])
  r.fulfill(content_type='audio/mpeg',body=MP3)
 def voice(r):
  if r.request.url.endswith('/status'):return r.fulfill(json={'model':'ggml-base.bin'})
  clip=base64.b64decode(r.request.post_data_json['pcm'])
  assert 8000<len(clip)<=960000 and max(clip)>30
  clips.append(len(clip));r.fulfill(json={'text':'Mở Zalo' if len(clips)>1 else 'Xin chào ChatAI'})
 phone.route('**/api/tts',audio)
 phone.route('**/api/voice/*',voice)
 phone.on('request',lambda r:commands.append(r.post_data_json['text']) if r.url.endswith('/api/quick') else None)
 phone.add_init_script("""window.audioCount=0;
 const base=AudioBufferSourceNode.prototype.start
 AudioBufferSourceNode.prototype.start=function(...args){document.documentElement.dataset.plays=String(++window.audioCount);return base.apply(this,args)}
 """)
 try:
  pc.goto(PC)
  expect(pc.locator('#title')).to_contain_text('sẵn sàng')
  enable()
  pc.wait_for_timeout(250);shot(pc,'lan-pc')
  code=decode()
  pc.locator('#lan-copy').click()
  assert pc.evaluate('navigator.clipboard.readText()')==code
  pin=pc.locator('#lan-digits').text_content()
  assert re.fullmatch('[0-9]{4}',pin)
  print('PASS PC switch, real QR decode, copy and PIN')
  phone.goto(code)
  phone.wait_for_url(PHONE+'/chatai.html',timeout=10000)
  field=phone.get_by_role('textbox',name='Nhắn ChatAI')
  expect(field).to_be_visible()
  assert phone.evaluate("window.ChatAIPhone && !isSecureContext && typeof crypto.randomUUID==='function' && !location.hash && !document.cookie")
  shot(phone,'phone-start')
  assert len(phone.context.cookies())==1
  for width in [320,360,390,430]:
   phone.set_viewport_size({'width':width,'height':804})
   phone.wait_for_timeout(130)
   for selector in ['.composerbar','.send','.voice-enter','.composerbar .audio']:
    box=phone.locator(selector).bounding_box()
    assert box and box['x']>=0 and box['x']+box['width']<=width+1 and box['y']+box['height']<=805,(width,selector,box)
   assert phone.evaluate('document.documentElement.scrollWidth<=innerWidth')
   if width==320:shot(phone,'phone-320')
  phone.set_viewport_size({'width':390,'height':804})
  print('PASS QR sign-in over HTTP, private session cookie, 320/360/390/430 px')
  field.fill('Xin chào bạn')
  btn(phone,'Gửi tin nhắn').tap()
  expect(phone.locator('.answer').last).to_contain_text('PC đã nhận câu hỏi.')
  expect(phone.locator('html')).to_have_attribute('data-plays','1')
  assert tts==['PC đã nhận câu hỏi.']
  shot(phone,'phone-chat')
  btn(phone,'Tắt tiếng phản hồi').tap()
  field.fill('đóng tab')
  btn(phone,'Gửi tin nhắn').tap()
  expect(phone.locator('.answer').last).to_contain_text('chỉ khả dụng trên Windows')
  assert len(tts)==1 and commands==['đóng tab']
  print('PASS authenticated chat stream, phone MP3 decode and playback, mute, quick command reached Linux handler')
  sample={'name':'voice.mp3','mimeType':'audio/mpeg','buffer':MP3}
  with phone.expect_file_chooser() as pick:btn(phone,'Nhập bằng giọng nói').tap()
  pick.value.set_files(sample)
  expect(field).to_have_value('Xin chào ChatAI')
  btn(phone,'Bật tiếng phản hồi').tap()
  btn(phone,'Chế độ giọng nói').tap()
  expect(btn(phone,'Ghi âm')).to_be_visible()
  phone.wait_for_timeout(360);shot(phone,'phone-voice')
  with phone.expect_file_chooser() as pick:btn(phone,'Ghi âm').tap()
  pick.value.set_files(sample)
  expect(phone.locator('.vm-reply')).to_contain_text('chỉ khả dụng trên Windows')
  expect(phone.locator('html')).to_have_attribute('data-plays','2')
  assert len(clips)==2 and commands==['đóng tab','Mở Zalo'] and len(tts)==2
  btn(phone,'Đóng chế độ giọng nói').tap()
  expect(field).to_have_value('Xin chào ChatAI')
  print('PASS two PCM uploads with mock transcripts, Voice Mode command and phone playback, draft retained')
  another=new_phone(360)
  another.set_default_timeout(8500)
  another.goto(PHONE)
  expect(another.locator('#pin')).to_be_visible()
  shot(another,'phone-pin')
  another.locator('#pin').fill('1111' if pin!='1111' else '2222')
  another.locator('form button').tap()
  expect(another.locator('#notice')).to_contain_text('chưa đúng')
  another.locator('#pin').fill(pin)
  another.locator('form button').tap()
  expect(another.locator('textarea[aria-label="Nhắn ChatAI"]')).to_be_visible()
  assert another.evaluate("fetch('/api/lan').then(r=>r.status)")==403
  print('PASS incorrect PIN rejected, correct PIN opens second device, management blocked')
  pc.locator('.lan-close').click()
  pc.goto(PC+'/chatai.html')
  pc.locator('[data-lan-open]').click()
  expect(pc.locator('#lan-users')).to_contain_text('2 phiên')
  pc.locator('#lan-pin').click()
  expect(pc.locator('#lan-pin')).to_have_attribute('aria-checked','false')
  assert another.evaluate("fetch('/api/status').then(r=>r.status)")==401
  phone.goto(code)
  expect(phone.locator('#notice')).to_contain_text('QR mới')
  phone.goto(decode())
  expect(phone.locator('textarea[aria-label="Nhắn ChatAI"]')).to_be_visible()
  phone.locator('.modelBtn').tap()
  btn(phone,'Ngắt kết nối điện thoại').tap()
  expect(phone.locator('#guide')).to_contain_text('mã QR')
  pc.locator('#lan-enable').click()
  expect(pc.locator('#lan-enable')).to_have_attribute('aria-checked','false')
  assert phone.evaluate("fetch('/api/status').then(r=>r.status)")==403
  expect(pc.locator('textarea[aria-label="Nhắn ChatAI"]')).to_be_visible()
  assert not errs,errs
  print('PASS PIN-off requires full link, old sessions and old QR revoked, logout, LAN disabled, PC still available, no page errors')
 except:
  shot(phone,'phone-failure');shot(pc,'pc-failure')
  print('Browser errors',errs,'Phone page',phone.locator('body').inner_text()[:390])
  raise
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path=os.environ.get('TEST_CHROMIUM') or None,args=['--no-sandbox','--disable-dev-shm-usage','--disable-gpu','--disable-background-networking'])
 try:browser_test(b)
 finally:b.close()
