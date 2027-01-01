"""Public query, real Go search, Chromium, local llama.cpp. No request interception."""
from browser_ui import *
def run(p,model):
 issues=[]
 p.on('pageerror',lambda e:issues.append(str(e)))
 load(p)
 el=p.locator('textarea[aria-label="Nhắn ChatAI"]')
 q='Thời tiết Hà Nội hôm nay?' if model=='pro' else 'Tin tức công nghệ Việt Nam mới nhất?'
 el.fill(q)
 expect(p.locator('.web-preview')).to_contain_text('Thời tiết Hà Nội' if model=='pro' else 'công nghệ Việt Nam')
 events=[]
 p.on('response',lambda r:events.append((r.url.split('/')[-1],r.status)) if r.url.endswith(('/api/web','/v1/chat/completions')) else None)
 log('start live web via',model)
 answer=ask(p,q,380)
 log('completed',events,'answer chars',len(answer),'web links',p.locator('.web-row a').count())
 assert events==[('web',200),('completions',200)],events
 assert 3<=p.locator('.web-row a').count()<=4
 p.locator('.web-sources').scroll_into_view_if_needed()
 p.screenshot(path='results/auto-'+model+'.png')
 log('origins',p.locator('.web-row a').evaluate_all("links=>links.map(v=>v.hostname)"))
 btn(p,'Xem trích đoạn 1').click()
 expect(p.locator('.preview a')).to_have_attribute('href',p.locator('.web-row a').first.get_attribute('href'))
 p.keyboard.press('Escape')
 data=export(p)
 assert data['chats'][0]['messages'][-1]['webStatus']=='online'
 assert all(v.get('kind')=='web' and len(v['text'])<=360 for v in data['chats'][0]['messages'][-1]['refs'])
 assert not issues,issues
 Path('results/live-answer-'+model+'.txt').write_text(answer)
 log('OK live response and sources, preview, backup; no page error')
if __name__=='__main__':
 model=sys.argv[1] if len(sys.argv)>1 else 'vision'
 with server('run/chat'),browser() as p:
  launch(model)
  try:run(p,model)
  except:
   log('Fail state',p.locator('.answer .hint').all_text_contents())
   p.screenshot(path='results/auto-fail.png')
   raise
