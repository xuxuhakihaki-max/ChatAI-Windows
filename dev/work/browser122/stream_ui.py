from fixture import *
def stream(p,s):
 issues=[]
 p.on('pageerror',lambda err:issues.append(str(err)))
 load(p)
 field=p.locator('textarea[aria-label="Nhắn ChatAI"]')
 def send(q):
  field.fill(q);btn(p,'Gửi tin nhắn').click()
 def idle():
  p.locator('[title="Dừng trả lời"]').wait_for(state='detached')
 s.next=lambda req:['Đã nhận một phần',0.15,None]
 send('Nếu chưa đủ thì sao?')
 p.get_by_text('Thử lại',exact=True).last.wait_for()
 expect(p.locator('.rich').last).to_contain_text('Đã nhận một phần')
 expect(p.locator('.rich').last).to_contain_text('Kết nối bị ngắt')
 s.next=lambda req:['Đã nhận đủ!']
 btn(p,'Thử lại').click()
 p.get_by_text('Đã nhận đủ!',exact=True).last.wait_for()
 assert len(s.posts)==2
 expect(p.locator('.history-pager span').last).to_have_text('2/2')
 log('OK interrupted stream is incomplete, partial remains, retry creates version 2/2')
 def long(req):
  yield '**Bản tạm**\n\n[Xem](https://example.org)\n\n<img src=x onerror="alert(1)">\n\n~~~js\nlet k = 1;\n~~~\n\n'
  for i in range(100):
   yield '- Dòng kiểm tra '+str(i)+'\n'
   yield .035
 s.next=long
 send('Hãy kể tiếp câu chuyện đã nghe')
 p.locator('.live-answer strong').wait_for()
 assert p.locator('.live-answer img,.live-answer a[href],.live-answer .codebar').count()==0
 p.locator('.live-answer pre>code').wait_for()
 field.fill('Câu đang soạn')
 p.wait_for_function('()=>document.querySelector(".thread").scrollTop>420')
 p.locator('.thread').evaluate('e=>e.scrollTop=2')
 end=btn(p,'Xuống cuối cuộc trò chuyện')
 end.wait_for()
 p.wait_for_timeout(440)
 assert p.locator('.thread').evaluate('e=>e.scrollTop')<20
 p.screenshot(path='results/live.png')
 end.click()
 expect(end).not_to_be_visible()
 btn(p,'Dừng trả lời').click()
 idle()
 expect(field).to_have_value('Câu đang soạn')
 expect(p.locator('.hint').last).to_have_text('Đã dừng.')
 assert p.locator('.rich .open-code').count()==1
 assert p.locator('.rich img').count()==0
 log('OK safe rendered Markdown during streaming, manual scroll stable, jump, stop, preserve next input')
 s.next=lambda req:['Câu trả lời khác.']
 fresh(p)
 expect(field).to_have_value('')
 ask(p,'Hội thoại thứ hai')
 assert 'Dòng kiểm tra' not in str(s.posts[-1])
 field.fill('nháp câu sau')
 p.locator('.histtitle').filter(has_text='Nếu chưa đủ').first.click()
 expect(field).to_have_value('Câu đang soạn')
 p.locator('.histtitle').filter(has_text='Hội thoại thứ hai').first.click()
 expect(field).to_have_value('nháp câu sau')
 log('OK unsent text isolated across two chats')
 s.next=lambda req:['dòng 1',1.5,'dòng 2']
 send('Đang hỏi gì?')
 p.locator('.live-answer').wait_for()
 p.keyboard.press('Escape');idle()
 assert 'dòng 2' not in p.locator('.rich').last.inner_text()
 s.next=lambda req:['OK']
 ask(p,'Nội dung khác')
 assert 'dòng 1' not in str(s.posts[-1])
 log('OK Escape stops generation and stopped turns excluded from next prompt')
 assert not issues,issues
if __name__=='__main__':
 with fixture() as s,browser() as p:
  p.set_default_timeout(7000)
  try:stream(p,s)
  except:log('FAIL',p.locator('body').inner_text()[-580:]);p.screenshot(path='results/live-fail.png');raise
