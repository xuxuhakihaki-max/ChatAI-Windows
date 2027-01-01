from harness import *
with server('run/chat'),browser(1366,768) as p:
 errors=[]
 p.on('pageerror',lambda e:errors.append(str(e)))
 p.on('response',lambda r:errors.append(r.url) if r.status>=400 else None)
 p.goto(url);p.locator('.model').first.wait_for()
 for w,h in [(1366,768),(390,844),(1920,1080)]:
  p.set_viewport_size(dict(width=w,height=h))
  p.wait_for_timeout(270)
  p.screenshot(path=f'results/brand-launcher-{w}.png')
  log(w,p.evaluate('({width:document.body.scrollWidth,height:document.body.scrollHeight})'))
  assert p.evaluate('document.body.scrollWidth<=window.innerWidth')
  assert p.locator('.model').count()==5
  assert not p.locator('img').count()
  p.locator('.model').nth(3).click()
  p.locator('#cpu').click()
  p.locator('#auto').click()
 p.locator('#check-open').click();p.locator('#check-close').click()
 assert not errors,errors
 log('OK chooser, 5 models, processor and diagnostics dialog')
