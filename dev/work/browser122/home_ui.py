from fixture import *
def verify(p,s):
 load(p)
 for w,h in [(1920,1080),(1366,768),(1024,650),(900,600),(768,560),(640,570),(390,844),(350,580)]:
  p.set_viewport_size(dict(width=w,height=h))
  p.wait_for_timeout(180)
  for i,name in [(0,'Trò chuyện'),(4,'Phân tích'),(1,'Gia sư')]:
   p.locator('.reply-mode>button').click()
   menu=p.locator('.reply-picker')
   menu.wait_for()
   rect=menu.bounding_box()
   assert rect['y']>=0 and rect['y']+rect['height']<=h+1,rect
   p.locator('#choose-mode>button').nth(i).click()
   expect(p.locator('.reply-mode>button')).to_have_attribute('title',re.compile('^'+name))
  p.locator('.reply-mode>button').click()
  btn(p,'Chi tiết').click()
  btn(p,'Đính kèm').click()
  expect(btn(p,'Tải tệp lên')).to_be_visible()
  p.keyboard.press('Escape')
  log('OK',w,h,'home, mode top / bottom / middle, length and attachment picker')
if __name__=='__main__':
 with fixture() as s,browser() as p:
  p.set_default_timeout(5000)
  try:verify(p,s)
  except:p.screenshot(path='results/home-fail.png');raise
