"""Two real browser contexts and Go LAN HTTPS paths, with a simulated phone IP.
All requests stay in the local fixture. No Windows app or external site opens."""
import base64,io,json,os,re
from pathlib import Path
from playwright.sync_api import sync_playwright,expect
from PIL import Image
import zxingcpp

PC='http://127.0.0.1:18186'
PHONE='https://192.168.50.24:18186'
MP3=Path(os.environ['QA_MP3']).read_bytes()
def shot(p,name):
 if os.environ.get('QA_SHOTS'):p.screenshot(path=str(Path(os.environ['QA_SHOTS'])/(name+'.png')))
def direct_mic(p,field,btn,clips,commands,tts):
 # Probe Chromium's actual getUserMedia using a virtual device, then drive
 # speech/quiet windows deterministically through the real AudioWorklet.
 assert p.evaluate("""async()=>{const stream=await navigator.mediaDevices.getUserMedia({audio:true})
 const ok=stream.getAudioTracks()[0].readyState==='live'
 stream.getTracks().forEach(t=>t.stop());return ok}""")
 p.evaluate("""()=>{
  window.vmTracks=[];window.vmGains=[];window.vmStops=0
  const stop=AudioBufferSourceNode.prototype.stop
  AudioBufferSourceNode.prototype.stop=function(...args){window.vmStops++;return stop.apply(this,args)}
  Object.defineProperty(navigator.mediaDevices,'getUserMedia',{configurable:true,value:async()=>{
   const ctx=new AudioContext(),dest=ctx.createMediaStreamDestination(),src=ctx.createOscillator(),gain=ctx.createGain()
   src.connect(gain).connect(dest);gain.gain.value=.13;src.start();await ctx.resume()
   window.vmGains.push({ctx,src,gain});window.vmTracks.push(dest.stream.getAudioTracks()[0])
   return dest.stream
  }})
 }""")
 def phase(state):expect(p.locator('.voice-window')).to_have_attribute('data-phase',state,timeout=11000)
 def vol(x):p.evaluate('x=>vmGains.at(-1).gain.gain.value=x',x)
 def phrase():
  phase('listen')
  expect(p.locator('.vm-hint')).to_contain_text('Ngừng nói')
  p.wait_for_timeout(425)
  vol(0)
 field.fill('')
 btn(p,'Nhập bằng giọng nói').tap()
 p.wait_for_function("vmTracks.length===1")
 p.wait_for_timeout(800)
 vol(0)
 expect(field).to_have_value('Mở Zalo',timeout=10000)
 assert p.evaluate("vmTracks[0].readyState==='ended'")
 field.fill('Nháp điện thoại')
 btn(p,'Chế độ giọng nói').tap()
 phase('listen')
 btn(p,'Rảnh tay').tap()
 expect(btn(p,'Rảnh tay')).to_have_attribute('aria-pressed','true')
 phrase()
 phase('speak')
 p.wait_for_function('window.audioCount>=3 && vmTracks.at(-1).enabled')
 p.wait_for_timeout(220)
 vol(.16)
 phase('listen')
 assert p.evaluate('vmStops>0 && vmTracks.length===2')
 print('PASS direct mic, live PCM to dictation, hands-free, interrupted audio without opening recorder or reacquiring mic')
 p.wait_for_timeout(420)
 vol(0)
 phase('speak')
 phase('listen')
 assert len(clips)==5 and commands[-2:]==['Mở Zalo','Mở Zalo'] and len(tts)==4
 assert p.evaluate('vmTracks.length===2 && vmTracks.at(-1).readyState==="live"')
 shot(p,'phone-handsfree')
 btn(p,'Tắt micro').tap()
 phase('paused')
 assert p.evaluate("vmTracks.every(t=>t.readyState==='ended')")
 btn(p,'Bật micro').tap();phase('listen')
 btn(p,'Đóng chế độ giọng nói').tap()
 expect(field).to_have_value('Nháp điện thoại')
 assert p.evaluate("vmTracks.every(t=>t.readyState==='ended')")
 print('PASS re-armed after reply, stopped tracks on mute/close, draft retained')

def browser_test(browser):
 pc=browser.new_context(permissions=['clipboard-read','clipboard-write'],viewport={'width':1060,'height':800}).new_page()
 def new_phone(width=390):
  return browser.new_context(permissions=['microphone'],is_mobile=True,has_touch=True,device_scale_factor=1,viewport={'width':width,'height':804}).new_page()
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
  marker=pc.context.new_page()
  dest='https://example.org/test-129?a=1&b=2#demo'
  requests=[]
  def capture(r):
   requests.append(r.request.headers)
   r.fulfill(body='<title>Landing</title>',content_type='text/html')
  marker.route('https://example.org/**',capture)
  hop=os.environ['QA_HOP']
  marker.goto(hop)
  expect(marker).to_have_title('CA-'+hop.split('/')[-1][:20])
  marker.wait_for_url(dest,timeout=6500)
  expect(marker).to_have_title('Landing')
  assert len(requests)==1 and 'referer' not in requests[0]
  assert pc.request.get(hop).status==404
  marker.close()
  print('PASS Chromium loopback marker, one-use, escaped query and fragment, no referrer, real navigation to intercepted target')
  pc.goto(PC)
  expect(pc.locator('#title')).to_contain_text('sẵn sàng')
  enable()
  pc.wait_for_timeout(250);shot(pc,'lan-pc')
  code=decode()
  assert 'Nâng cao → Tiếp tục' in pc.locator('.lan-mic-tip').inner_text()
  import hashlib,ssl,socket
  pc.locator('.lan-trust summary').click()
  expect(pc.locator('#lan-fingerprint')).to_be_visible()
  download=pc.request.get(PC+pc.locator('#lan-cert').get_attribute('href'))
  assert download.ok and 'attachment' in download.headers.get('content-disposition','')
  der=download.body()
  assert hashlib.sha256(der).hexdigest().upper()==pc.locator('#lan-fingerprint').inner_text(),(len(der),hashlib.sha256(der).hexdigest().upper(),pc.locator('#lan-fingerprint').inner_text())
  pc.locator('.lan-trust summary').click()
  trust=ssl.create_default_context(cadata=der)
  with socket.create_connection(('127.0.0.2',18186)) as raw:
   with trust.wrap_socket(raw,server_hostname='192.168.50.24') as conn:
    assert ('IP Address','192.168.50.24') in conn.getpeercert()['subjectAltName']
    print('PASS isolated certificate chain verified, IP SAN, fingerprint,',conn.version())
  pc.locator('#lan-copy').click()
  assert pc.evaluate('navigator.clipboard.readText()')==code
  pin=pc.locator('#lan-digits').text_content()
  assert re.fullmatch('[0-9]{4}',pin)
  print('PASS PC switch, real QR decode, copy and PIN')
  phone.goto(code)
  phone.wait_for_url(PHONE+'/chatai.html',timeout=10000)
  field=phone.get_by_role('textbox',name='Nhắn ChatAI')
  expect(field).to_be_visible()
  assert phone.evaluate("window.ChatAIPhone && isSecureContext && typeof crypto.randomUUID==='function' && !location.hash && !document.cookie")
  shot(phone,'phone-start')
  assert len(phone.context.cookies())==1 and phone.context.cookies()[0]['secure'] and phone.context.cookies()[0]['httpOnly']
  for width in [320,360,390,430]:
   phone.set_viewport_size({'width':width,'height':804})
   phone.wait_for_timeout(130)
   for selector in ['.composerbar','.send','.voice-enter','.composerbar .audio']:
    box=phone.locator(selector).bounding_box()
    assert box and box['x']>=0 and box['x']+box['width']<=width+1 and box['y']+box['height']<=805,(width,selector,box)
   assert phone.evaluate('document.documentElement.scrollWidth<=innerWidth')
   if width==320:shot(phone,'phone-320')
  phone.set_viewport_size({'width':390,'height':804})
  print('PASS QR sign-in over HTTPS, private session cookie, 320/360/390/430 px')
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
  # Preserve the file-based path on browsers lacking capture APIs.
  phone.evaluate("window.savedMedia=navigator.mediaDevices.getUserMedia;Object.defineProperty(navigator.mediaDevices,'getUserMedia',{configurable:true,value:undefined})")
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
  phone.evaluate("""Object.defineProperty(navigator.mediaDevices,'getUserMedia',{configurable:true,value:async()=>{throw new DOMException('denied','NotAllowedError')}})""")
  btn(phone,'Chế độ giọng nói').tap()
  expect(phone.locator('.voice-window')).to_contain_text('Điện thoại đang chặn micro')
  expect(phone.locator('.vm-footer').get_by_role('button',name='Thử lại',exact=True)).to_be_visible()
  btn(phone,'Dùng bản ghi').tap()
  expect(btn(phone,'Ghi âm')).to_be_visible()
  btn(phone,'Đóng chế độ giọng nói').tap()
  assert len(clips)==2
  print('PASS denied microphone shows recovery and opt-in recording, no upload')
  phone.evaluate("delete navigator.mediaDevices.getUserMedia")
  direct_mic(phone,field,btn,clips,commands,tts)
  # Additional spoken turn through AudioWorklet, then text via the same authenticated endpoint.
  def spoken_close(r):
   if r.request.url.endswith('/status'):return r.fulfill(json={'model':'ggml-base.bin'})
   assert len(base64.b64decode(r.request.post_data_json['pcm']))>8000
   r.fulfill(json={'text':'Đóng tab vừa mở.'})
  phone.route('**/api/voice/*',spoken_close)
  btn(phone,'Chế độ giọng nói').tap()
  expect(phone.locator('.vm-hint')).to_contain_text('Ngừng nói')
  phone.wait_for_timeout(460)
  phone.evaluate('vmGains.at(-1).gain.gain.value=0')
  expect(phone.locator('.vm-reply')).to_contain_text('chỉ khả dụng trên Windows',timeout=12000)
  assert commands[-1]=='Đóng tab vừa mở.'
  btn(phone,'Đóng chế độ giọng nói').tap()
  btn(phone,'Tắt tiếng phản hồi').tap()
  phone.wait_for_timeout(500)
  field.fill('tắt hẳn trình duyệt')
  with phone.expect_response('**/api/quick') as resp:btn(phone,'Gửi tin nhắn').tap()
  assert resp.value.json()['handled'] and commands[-1]=='tắt hẳn trình duyệt'
  print('PASS spoken transcript and typed browser close both use PC quick commands over authenticated TLS')
  fixture=os.getenv("CHATAI_TEST_BROWSER_SPEECH")
  if fixture and Path(fixture).is_absolute():
   phone.unroute('**/api/voice/*')
   raw=base64.b64encode((Path(fixture)/'input.pcm').read_bytes()).decode()
   phone.evaluate("""data=>{Object.defineProperty(navigator.mediaDevices,'getUserMedia',{configurable:true,value:async()=>{
    const pcm=new Int16Array(Uint8Array.from(atob(data),c=>c.charCodeAt(0)).buffer)
    const ac=new AudioContext(),out=ac.createMediaStreamDestination(),src=ac.createBufferSource()
    src.buffer=ac.createBuffer(1,pcm.length,16000)
    const buf=src.buffer.getChannelData(0)
    for(let i=0;i<pcm.length;i++)buf[i]=pcm[i]/32768
    src.connect(out);await ac.resume();src.start(ac.currentTime+.55)
    window.lastTrack=out.stream.getAudioTracks()[0]
    return out.stream
   }})}""",raw)
   field.fill('')
   btn(phone,'Nhập bằng giọng nói').tap()
   expect(field).to_have_value(re.compile('thời tiết.*Hà Nội'),timeout=80000)
   assert phone.evaluate("window.lastTrack.readyState==='ended'")
   print('PASS audio sample through phone AudioWorklet, paired HTTPS API and actual Whisper Small:',field.input_value())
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
  for text in ('đóng trang web','đóng Chrome','đóng Edge'):
   pc.wait_for_timeout(505)
   pc.get_by_role('textbox',name='Nhắn ChatAI').fill(text)
   with pc.expect_response('**/api/quick') as resp:btn(pc,'Gửi tin nhắn').click()
   assert resp.value.json()['handled'] and resp.value.request.post_data_json=={'text':text}
  print('PASS PC chat routes web, Chrome and Edge close requests to Go')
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
  assert phone.evaluate("fetch('/api/status').then(r=>r.status).catch(()=>0)") in [403,0]
  expect(pc.locator('textarea[aria-label="Nhắn ChatAI"]')).to_be_visible()
  assert not errs,errs
  print('PASS PIN-off requires full link, old sessions and old QR revoked, logout, LAN disabled, PC still available, no page errors')
 except:
  shot(phone,'phone-failure');shot(pc,'pc-failure')
  print('Browser errors',errs,'Phone page',phone.locator('body').inner_text()[:390])
  raise
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path=os.environ.get('TEST_CHROMIUM') or None,args=['--no-sandbox','--disable-dev-shm-usage','--disable-gpu','--disable-background-networking','--no-proxy-server','--use-fake-device-for-media-stream','--use-fake-ui-for-media-stream','--host-resolver-rules=MAP 192.168.50.24 127.0.0.2','--ignore-certificate-errors-spki-list='+os.environ['QA_LAN_SPKI']])
 try:browser_test(b)
 finally:b.close()
