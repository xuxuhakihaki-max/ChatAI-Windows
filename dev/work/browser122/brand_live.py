from harness import *
from playwright.sync_api import expect
with server('run/chat'), browser(1366,768) as p:
 errors=[]
 p.on('pageerror',lambda e:errors.append(str(e)))
 p.on('response',lambda r:errors.append(r.url) if r.status>=400 else None)
 launch('mini');p.goto(url+'/chatai.html')
 p.locator('.landing').wait_for()
 p.evaluate('document.fonts.ready')
 expect(p.locator('.brand strong')).to_have_text('ChatAI')
 assert p.locator('.landing img').count()==0
 p.screenshot(path='results/ChatAI-1.2.2.png')
 p.get_by_title('Giao diện tối').click()
 p.wait_for_function("localStorage.getItem('chatai-theme')==='night'")
 p.goto(url+'/')
 p.locator('.model').first.wait_for()
 expect(p.locator('html')).to_have_attribute('data-theme','night')
 p.screenshot(path='results/launcher-night.png')
 expect(p.locator('#check-open')).to_be_disabled()
 p.locator('#go').click()
 p.locator('.landing').wait_for()
 expect(p.locator('html')).to_have_attribute('data-theme','night')
 p.screenshot(path='results/ChatAI-1.2.2-dark.png')
 p.goto(url+'/')
 p.locator('#back').click()
 p.locator('#check-open').click()
 p.screenshot(path='results/check-night.png')
 p.locator('#check-close').click()
 assert not errors,errors
 log('OK Mini real Go launcher, chat, theme roundtrip and assets')
