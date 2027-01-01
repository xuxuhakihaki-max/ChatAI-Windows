from fixture import *
def shoot(p):
 errors=[]
 p.on("pageerror",lambda e:errors.append(str(e)))
 p.on("response",lambda r:errors.append(r.url) if r.status>=400 else None)
 load(p)
 def snap(name):
  p.evaluate('document.fonts.ready')
  p.wait_for_timeout(240)
  assert not p.locator('img[src*="cloud"],img[src*="brand"],.mascot').count()
  p.screenshot(path='results/brand-'+name+'.png')
 snap('start')
 p.set_viewport_size(dict(width=390,height=844))
 snap('small')
 p.set_viewport_size(dict(width=1366,height=768))
 log('header',p.locator('header button').evaluate_all('bs=>bs.map(b=>b.title)'))
 p.locator('header button[title*="tối"]').first.click()
 snap('night')
 s.next=lambda req:['Bạn có thể dùng **vòng lặp** để duyệt từng phần tử.\n\n~~~js\nfor (const n of [2, 4, 7]) {\n  console.log(n);\n}\n~~~\n\nKết quả sẽ lần lượt là 2, 4 và 7.']
 ask(p,'Cho mình ví dụ về vòng lặp trong JavaScript.')
 snap('chat-night')
 p.locator('header button[title*="sáng"]').first.click()
 snap('chat')
 p.locator('.open-code').first.click()
 snap('studio')
 assert not errors,errors
 log('OK wordmark, responsive home, day/night switch, chat, code and split editor')
if __name__=='__main__':
 with fixture() as s,browser(1366,768) as p:
  p.set_default_timeout(4000)
  shoot(p)
