"""Production loopback server with a synthetic, 16kHz Vietnamese mono stream.
The completions and web responses are deliberate fixtures. No microphone access."""
from pathlib import Path
from playwright.sync_api import sync_playwright,expect
import os,base64,json,sys
data=base64.b64encode(Path(sys.argv[1]).read_bytes()).decode()
with sync_playwright() as ctx:
 browser=ctx.chromium.launch(executable_path=os.environ.get("TEST_CHROMIUM") or None,args=['--no-sandbox','--disable-dev-shm-usage','--disable-gpu','--no-zygote','--single-process'])
 page=browser.new_page()
 page.set_default_timeout(65000)
 errors=[]
 page.on('pageerror',lambda e:errors.append(str(e)))
 page.on('console',lambda m:print('console',m.text[:150]) if m.type=='error' else None)
 page.route("**/api/web",lambda r:r.fulfill(json={'results':[{'title':'Thời tiết Hà Nội','text':'Phản hồi mô phỏng','url':'https://example.org/weather'}]}))
 msg=json.dumps({'choices':[{'delta':{'content':'Đây là câu trả lời thử nghiệm. [1]'},'finish_reason':None}]})
 page.route("**/v1/chat/completions",lambda r:r.fulfill(content_type="text/event-stream",body="data: "+msg+"\n\ndata: [DONE]\n\n"))
 page.goto("http://127.0.0.1:18186/chatai.html")
 page.evaluate("""str=>{
  const bin=atob(str)
  const raw=new Uint8Array(bin.length)
  for(let i=0;i<bin.length;i++)raw[i]=bin.charCodeAt(i)
  Object.defineProperty(navigator.mediaDevices,'getUserMedia',{value:async()=>{
   const pcm=new Int16Array(raw.buffer),ctx=new AudioContext(),out=ctx.createMediaStreamDestination()
   const src=ctx.createBufferSource(),wave=ctx.createBuffer(1,pcm.length,16000)
   const arr=wave.getChannelData(0)
   for(let i=0;i<pcm.length;i++)arr[i]=pcm[i]/32768
   src.buffer=wave;src.connect(out)
   await ctx.resume()
   src.start(ctx.currentTime+.55)
   window.qa={src,ctx,out}
   return out.stream
  }})
 }""",data)
 page.get_by_role('button',name='Chế độ giọng nói',exact=True).click()
 try:
  expect(page.locator('.vm-said')).to_contain_text('Hà Nội',timeout=65000)
  expect(page.locator('.vm-reply')).to_contain_text('câu trả lời thử nghiệm',timeout=9000)
  print('Recognized:',page.locator('.vm-said').inner_text())
  page.keyboard.press('Escape')
  expect(page.locator('.web-cite')).to_have_count(1)
  assert page.evaluate("qa.out.stream.getTracks().every(t=>t.readyState==='ended')")
  assert not errors,errors
  print("OK Chromium AudioWorklet → loopback Go API → local Whisper Small → chat. Input was synthetic. Web and completion were mocked.")
 except:
  print(page.locator('body').inner_text()[-650:]);raise
 finally:browser.close()
