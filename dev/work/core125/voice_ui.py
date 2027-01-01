"""Real Chromium and AudioWorklet. Local generated signal, mocked transcript,
offline voice, web, model and app launch. No real mic, speaker or external app."""
from fixture import *
import base64

MIC = r"""
window.mics=[];window.audio=[];window.spoken=[]
window.deny=false
Object.defineProperty(navigator.mediaDevices,'getUserMedia',{configurable:true,value:async()=>{
 if(window.deny)throw new DOMException('denied','NotAllowedError')
 const ac=new AudioContext(),out=ac.createMediaStreamDestination(),osc=ac.createOscillator(),gain=ac.createGain()
 osc.connect(gain).connect(out);osc.frequency.value=260
 gain.gain.value=.12;osc.start();await ac.resume()
 window.audio.push({ac,osc,gain});window.mics.push(out.stream.getAudioTracks()[0]);return out.stream
}})
window.silence=()=>{window.audio.at(-1).gain.gain.value=0}
window.hasLocal=true
Object.defineProperty(window,'SpeechSynthesisUtterance',{value:class{constructor(t){this.text=t}}})
Object.defineProperty(window,'speechSynthesis',{value:{
 getVoices:()=>[{lang:'vi-VN',localService:window.hasLocal}],
 speak(u){window.spoken.push(u.text);this.job=setTimeout(()=>u.onend?.(),1200)},
 cancel(){clearTimeout(this.job)}
}})
"""

def run(p,s):
 p.set_default_timeout(11000)
 p.add_init_script(MIC)
 errors=[]; launches=[]; clips=[]; web=[]; hold=[]; installs=[]
 p.on('pageerror',lambda e:errors.append(str(e)))
 model=''
 transcript='Mở YouTube.'
 def quick(r):
  obj=r.request.post_data_json
  assert set(obj)=={'text'}
  launches.append(obj['text'])
  r.fulfill(json={'handled':True,'text':'Đã mở YouTube.' if 'YouTube' in obj['text'] else 'Đã mở trang tìm kiếm trên Google.'})
 def speech(r):
  nonlocal model
  if r.request.url.endswith('/status'):return r.fulfill(json={'model':model,'percent':0})
  if r.request.url.endswith('/install'):
   installs.append(r.request.post_data_json['model'])
   model='ggml-small-q5_1.bin'
   return r.fulfill(json={'model':model})
  pcm=base64.b64decode(r.request.post_data_json['pcm'])
  assert 8000<=len(pcm)<=960000 and len(pcm)%2==0 and max(pcm)>5
  clips.append(len(pcm))
  if transcript=='BLOCK':hold.append(r);return
  r.fulfill(json={'text':transcript})
 def refs(r):
  web.append(r.request.post_data_json)
  r.fulfill(json={'results':[{'url':'https://example.org/news','title':'Bản tin thời tiết','text':'Thời tiết hôm nay có nắng.'}]})
 p.route("**/api/quick",quick)
 p.route("**/api/voice/*",speech)
 p.route("**/api/web",refs)
 load(p)
 l=p.locator
 def snap(key):
  if os.getenv('QA_SHOTS'):p.screenshot(path=str(Path(os.environ['QA_SHOTS'])/(key+'.png')))
 def phase(q):
  expect(l('.voice-window[open]')).to_have_attribute('data-phase',q)
 def listen():
  phase('listen')
  expect(l('.vm-hint')).to_contain_text('Ngừng nói')
  p.wait_for_timeout(390)
 def stopped():
  assert p.evaluate('window.mics.every(x=>x.readyState==="ended")')
 field=l('textarea[aria-label="Nhắn ChatAI"]')
 enter=btn(p,'Chế độ giọng nói')
 snap('chat')
 query='tìm trên Google C++ & C# / bài 1?'
 ask(p,query,12)
 expect(l('.answer').last).to_contain_text('Google')
 assert launches==[query] and not s.posts and not web
 log('OK typed command, no model or automatic web call')
 field.fill('Bản nháp cần giữ')
 enter.click()
 phase('setup')
 snap('setup')
 btn(p,'Tải Small · 190 MB').click()
 listen()
 assert installs==['small']
 snap('listen')
 btn(p,'Tắt micro').click()
 phase('paused');stopped()
 assert not clips
 btn(p,'Bật micro').click()
 listen()
 p.evaluate('silence()')
 phase('speak')
 snap('speak')
 phase('done');stopped()
 expect(l('.vm-said')).to_have_text('Mở YouTube.')
 expect(l('.vm-reply')).to_contain_text('Đã mở YouTube')
 assert launches==[query,transcript] and len(clips)==1
 assert p.evaluate('spoken')==['Đã mở YouTube.']
 btn(p,'Đóng chế độ giọng nói').click()
 expect(field).to_have_value('Bản nháp cần giữ')
 expect(l('.feedback')).to_have_count(2)
 log('OK install prompt, mute, silence detection, local speech, commands in voice history, preserved draft',clips)
 btn(p,'Giao diện tối').click()
 transcript='Thời tiết Hà Nội hôm nay?'
 s.next=lambda req:[0.7,'Hà Nội có nắng. [1]']
 enter.click()
 listen()
 snap('dark')
 btn(p,'Rảnh tay').click()
 expect(btn(p,'Rảnh tay')).to_have_attribute('aria-pressed','true')
 btn(p,'Gửi đoạn vừa nói').click()
 phase('think')
 snap('processing')
 phase('speak')
 expect(l('.vm-reply')).to_have_text('Hà Nội có nắng.')
 listen()
 assert len(web)==1 and len(s.posts)==1
 btn(p,'Rảnh tay').click()
 p.keyboard.press('Escape')
 expect(l('.voice-window')).to_have_count(0);stopped()
 expect(l('.web-cite')).to_have_count(1)
 expect(field).to_have_value('Bản nháp cần giữ')
 log('OK hands-free rearmed after speech, spoken question preserved Auto Web Search + citation, Escape stopped track')
 p.evaluate('window.hasLocal=false')
 transcript='Xin chào bạn'
 s.next=lambda req:['Chào bạn.']
 enter.click();listen()
 btn(p,'Gửi đoạn vừa nói').click()
 phase('done')
 expect(l('.vm-hint')).to_contain_text('Chưa có giọng đọc')
 assert len(p.evaluate('spoken'))==2
 btn(p,'Đóng chế độ giọng nói').click()
 log('OK no network TTS when local Vietnamese voice is unavailable')
 transcript='BLOCK'
 enter.click();listen()
 btn(p,'Gửi đoạn vừa nói').click()
 phase('think')
 p.wait_for_timeout(120)
 assert hold
 btn(p,'Đóng chế độ giọng nói').click()
 hold[0].fulfill(json={'text':'Mở YouTube'})
 p.wait_for_timeout(330)
 assert len(launches)==2
 stopped()
 p.evaluate('window.deny=true')
 enter.click()
 phase('error')
 expect(l('.vm-hint')).to_contain_text('quyền micro')
 p.keyboard.press('Escape')
 expect(l('.voice-window')).to_have_count(0)
 log('OK abandoned transcript never launches, denied microphone handled')
 p.set_viewport_size({'width':360,'height':670})
 p.evaluate('window.deny=false')
 enter.click();listen()
 snap('mobile')
 assert p.evaluate("document.querySelector('.vm-shell').scrollWidth<=innerWidth")
 p.keyboard.press('Escape')
 stopped()
 expect(l('.feedback')).to_have_count(4)
 snap('mobile-chat')
 assert p.evaluate("document.querySelector('.composerbar').getBoundingClientRect().right <= innerWidth && document.querySelector('.send').getBoundingClientRect().right <= innerWidth")
 p.set_viewport_size({'width':1240,'height':805})
 p.reload()
 l('.histtitle').filter(has_text='tìm trên Google').first.click()
 expect(l('.feedback')).to_have_count(4)
 expect(l('.answer').nth(1)).to_contain_text('Đã mở YouTube')
 expect(field).to_have_value('Bản nháp cần giữ')
 assert len(launches)==2 and not errors,errors
 log('OK compact and dark layouts, four restored pairs, no auto-execution on restore, no JS errors')

if __name__=='__main__':
 with fixture() as s,browser(1240,805) as p:
  try:run(p,s)
  except:
   if os.getenv('QA_SHOTS'):p.screenshot(path=str(Path(os.environ['QA_SHOTS'])/'failure.png'))
   log(p.locator('body').inner_text()[:760])
   raise

