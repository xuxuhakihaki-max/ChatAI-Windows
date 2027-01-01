"""Run against the compiled Go server. Restart same real model from a second client."""
from browser_ui import *
def run(p):
 errors=[]
 p.on('pageerror',lambda e:errors.append(str(e)))
 launch('mini')
 load(p)
 old=status()['Session']
 assert p.evaluate('window.ChatAIState.Session')==old
 assert client.post('/api/stop',headers={'X-ChatAI-Session':old},json={}).is_success
 launch('mini')
 new=status()['Session']
 assert old!=new
 codes=[]
 p.on('response',lambda r:codes.append((r.status,r.request.headers.get('x-chatai-session'))) if r.url.endswith('/v1/chat/completions') else None)
 ask(p,'Hãy nhắc lại từ Ánh.',35)
 assert codes==[(409,old)],codes
 expect(p.locator('.answer').last).to_contain_text('Phiên mô hình đã đổi')
 p.evaluate("window.dispatchEvent(new Event('focus'))")
 expect(p.locator('.pc-chip')).to_have_text('Mở lại mô hình')
 p.locator('.pc-chip').click()
 p.locator('#go').click()
 btn(p,'Thử lại').click(timeout=12000)
 expect(p.locator('.feedback')).to_have_count(1,timeout=120000)
 expect(p.locator('[title="Dừng trả lời"]')).not_to_be_visible(timeout=120000)
 assert codes==[(409,old),(200,new)] and not errors
 assert status()['Session']==new
 log('OK same model restart, stale chat denied and current retry streamed after launcher return')
if __name__=='__main__':
 with server('run/chat'),browser() as p:run(p)
