"""Real DOM, AudioWorklet and MP3 decoder. Synthetic microphone, app and chat."""
from voice_ui import *
def run126(p,s):
 p.set_default_timeout(12000)
 p.add_init_script(MIC + """
 window.played=0;window.paused=0
 const play=HTMLMediaElement.prototype.play, pause=HTMLMediaElement.prototype.pause
 HTMLMediaElement.prototype.play=function(){
  this.addEventListener('playing',()=>window.played++,{once:true})
  return play.call(this)
 }
 HTMLMediaElement.prototype.pause=function(){if(!this.paused)window.paused++;return pause.call(this)}
 """)
 errors=[];requests=[];commands=[];clips=[];late=[]
 p.on('pageerror',lambda e:errors.append(str(e)))
 sample=Path(os.environ['QA_MP3']).read_bytes()
 def tts(r):
  assert set(r.request.post_data_json)=={'text'}
  requests.append(r.request.post_data_json['text'])
  if len(requests)==3:late.append(r);return
  r.fulfill(body=sample,content_type='audio/mpeg')
 def quick(r):
  commands.append(r.request.post_data_json['text'])
  r.fulfill(json={'handled':True,'text':'Đã mở ứng dụng cho bạn.'})
 def mic(r):
  if r.request.url.endswith('/status'):return r.fulfill(json={'model':'ggml-small-q5_1.bin'})
  pcm=base64.b64decode(r.request.post_data_json['pcm'])
  clips.append(len(pcm))
  r.fulfill(json={'text':['Mở ứng dụng Zalo','Đóng tab này','Xin chào bạn','Mở Gmail','Mở TikTok','Mở Facebook'][len(clips)-1]})
 p.route('**/api/voice/*',mic)
 p.route('**/api/quick',quick)
 p.route('**/api/tts',tts)
 load(p)
 l=p.locator
 def phase(q):expect(l('.voice-window[open]')).to_have_attribute('data-phase',q)
 def speak():
  phase('listen');expect(l('.vm-hint')).to_contain_text('Ngừng nói');p.wait_for_timeout(370)
  btn(p,'Gửi đoạn vừa nói').click()
 def stopped():assert p.evaluate('mics.every(m=>m.readyState==="ended")')
 enter=btn(p,'Chế độ giọng nói')
 enter.click();speak();phase('speak')
 expect(l('.vm-reply')).to_have_text('Đã mở ứng dụng cho bạn.')
 p.wait_for_function('played===1 && mics.length===2')
 p.evaluate('silence()')
 p.wait_for_timeout(310)
 p.evaluate('audio.at(-1).gain.gain.value=.15')
 phase('listen')
 assert p.evaluate('paused===1 && mics.length===2')
 p.wait_for_timeout(390)
 p.evaluate('silence()')
 phase('speak')
 p.wait_for_function('played===2')
 assert commands==['Mở ứng dụng Zalo','Đóng tab này'] and len(clips)==2 and clips[-1]>35000 and not s.posts
 log('PASS MP3 playback + captions, interruption using same microphone, next command, clips',clips)
 if os.getenv('QA_SHOTS'):p.screenshot(path=os.environ['QA_SHOTS']+'/voice126.png')
 btn(p,'Tắt tiếng phản hồi').click();phase('done');stopped()
 assert p.evaluate('paused===2')
 p.keyboard.press('Escape')
 enter.click()
 expect(btn(p,'Bật tiếng phản hồi')).to_have_attribute('aria-pressed','false')
 speak();phase('done');stopped()
 assert len(requests)==2 and not p.evaluate('spoken') and len(s.posts)==1
 expect(l('.vm-reply')).to_have_text('Xin chào.')
 log('PASS mute during playback, preference restored, no TTS for muted model answer')
 btn(p,'Bật tiếng phản hồi').click()
 l('.vm-orb').click();speak();phase('speak')
 p.wait_for_timeout(200);assert late
 p.keyboard.press('Escape');stopped()
 late[0].fulfill(body=sample,content_type='audio/mpeg')
 p.wait_for_timeout(200);assert p.evaluate('played===2')
 log('PASS pending response cannot restart audio after Escape')
 p.evaluate("Object.defineProperty(navigator,'onLine',{value:false,configurable:true})")
 enter.click();speak();phase('speak')
 phase('done');stopped()
 assert p.evaluate('spoken')==['Đã mở ứng dụng cho bạn.'] and len(requests)==3
 p.keyboard.press('Escape')
 log('PASS offline local vi-VN fallback, no network speech request')
 p.evaluate("Object.defineProperty(navigator,'onLine',{value:true,configurable:true})")
 enter.click();speak();phase('speak');p.wait_for_function('played===3')
 phase('done');stopped()
 assert not errors,errors
 assert not p.evaluate('document.querySelector(".vm-shell").scrollWidth>innerWidth')
 log('PASS natural audio end, no microphone leaks or JS errors')
if __name__=='__main__':
 with fixture() as s,browser(1100,780) as p:
  run126(p,s)
