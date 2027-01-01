from fixture import *
def run(p,s):
 load(p)
 trigger=p.locator('.reply-mode>button')
 prompt=p.locator('textarea[aria-label="Nhắn ChatAI"]')
 trigger.focus();p.keyboard.press('ArrowDown')
 expect(p.locator('.reply-picker>button').first).to_be_focused()
 p.keyboard.press('ArrowDown');p.keyboard.press('Enter')
 expect(trigger).to_have_attribute('title','Gia sư · Cân bằng')
 trigger.press('ArrowUp')
 p.keyboard.press('End');p.keyboard.press('Enter')
 expect(trigger).to_have_attribute('title','Gia sư · Chi tiết')
 trigger.click();p.keyboard.press('Escape')
 expect(trigger).to_be_focused()
 log('OK keyboard mode, focus, length, Esc')
 for role in ['Trò chuyện','Gia sư','Lập trình','Viết lách','Phân tích']:
  for style in ['Ngắn gọn','Cân bằng','Chi tiết']:
   trigger.click()
   p.locator('.reply-picker>button').filter(has_text=role).first.click()
   trigger.click()
   btn(p,style).click()
   expect(trigger).to_have_attribute('title',role+' · '+style)
   ask(p,'Tôi muốn tìm hiểu về quang hợp',20)
   contents=s.posts[-1]['messages'][0]['content']
   for name,mark in [('Gia sư','gia sư'),('Lập trình','Khi lập trình'),('Viết lách','Biên tập văn bản'),('Phân tích','Tách dữ kiện')]:
    assert (mark in contents)==(name==role),(name,role,contents)
  log('OK',role,'3 levels, system prompt isolated')
 p.reload()
 expect(trigger).to_have_attribute('title','Phân tích · Chi tiết')
 log('OK reload preserves preference')
if __name__=='__main__':
 with fixture() as s,browser() as p:
  try:run(p,s)
  except:log('FAIL',p.locator('body').inner_text()[-400:]);raise
