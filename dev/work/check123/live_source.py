"""Actual Go proxy, local llama.cpp CPU and Chromium. Existing synthetic file, no SSE fixture."""
import sys
from browser_ui import *
from tasks import buildcases
def run(p,model):
 errors=[]
 p.on('pageerror',lambda e:errors.append(str(e)))
 launch(model)
 load(p)
 case=next(x for x in buildcases() if x['key']=='needle')
 upload(p,case['files'])
 starts=time.monotonic()
 reply=ask(p,case['q'],280)
 log('Real reply',model,repr(reply[:600]),'elapsed',round(time.monotonic()-starts,2))
 a=p.locator('.answer').last
 refs=a.locator('.sourceList button')
 assert refs.count()==1 and 'lo.txt' in refs.first.inner_text(),refs.all_inner_texts()
 if a.locator('.inline-cite').count():
  a.locator('.inline-cite').first.click()
 else:refs.first.click()
 expect(p.locator('dialog .preview')).to_contain_text('NT-73X')
 p.keyboard.press('Escape')
 data=export(p)
 msg=data['chats'][0]['messages'][-1]
 log('Original model text',str(msg['text'])[:500])
 assert not msg.get('failed') and not msg.get('stopped')
 assert len(msg['refs'])==1
 log('Contains NT-73X', 'NT-73X' in msg['text'],'valid UI markers',a.locator('.inline-cite').count(),'missing markers',a.locator('.missing-cite').count())
 assert not errors,errors
 assert req('stop').is_success
 log('Device after stop',status()['Phase'])
if __name__=='__main__':
 with server('run/chat'),browser() as p:run(p,sys.argv[1] if len(sys.argv)>1 else 'mini')
