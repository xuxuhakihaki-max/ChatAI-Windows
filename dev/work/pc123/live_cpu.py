"""End-to-end UI smoke, local Go backend + llama.cpp. Real inference, no intercept."""
from browser_ui import *
def test(p):
 problems=[]
 p.on('pageerror',lambda e:problems.append(str(e)))
 load(p)
 assert client.get('/api/id').text=='ChatAI-PC-1.2.3'
 f=p.locator('textarea[aria-label="Nhắn ChatAI"]')
 f.fill('Viết một câu chuyện dài về chú mèo đi du lịch qua tám thành phố. Mỗi thành phố dành một chương.')
 btn(p,'Gửi tin nhắn').click()
 p.locator('.live-answer').wait_for(timeout=160000)
 btn(p,'Dừng trả lời').click()
 expect(p.locator('.feedback')).to_have_count(1,timeout=12000)
 assert 'Đã dừng' in p.locator('.answer').first.inner_text()
 log('OK live Mini stop on streaming')
 p.locator('.user').first.hover()
 btn(p,'Sửa câu hỏi').click()
 edit=p.locator('.question-edit textarea')
 edit.fill('Chỉ ghi một từ tiếng Việt là Mây.')
 edit.press('Control+Enter')
 p.get_by_text('Chỉ ghi một từ tiếng Việt là Mây.',exact=True).last.wait_for()
 p.locator('button[title="Dừng trả lời"]').wait_for(state='detached',timeout=160000)
 msg=p.locator('.answer').last
 expect(msg.locator('small').first).to_contain_text('Mini')
 log('OK Mini actual edited turn',msg.locator('.rich').inner_text()[:100])
 p.locator('.user').first.hover();btn(p,'Phiên bản trước').click()
 expect(p.locator('.bubble').first).to_contain_text('tám thành phố')
 p.locator('.user').first.hover();btn(p,'Phiên bản sau').click()
 expect(p.locator('.bubble').first).to_contain_text('Mây')
 p.locator('.reply-mode>button').click()
 p.locator('#choose-mode button').filter(has_text='Phân tích').click()
 upload(p,{'kho.txt':'Phiếu 07. Tên mặt hàng là bút chì xanh. Mã sản phẩm MC-342.'})
 answer=ask(p,'Mã sản phẩm trong phiếu 07 là gì? Chỉ ghi mã và số nguồn.',180)
 expect(p.locator('.sourceList button').last).to_contain_text('kho.txt')
 log('OK Mini actual file and references, reply:',answer[:120])
 data=export(p)
 assert len(data['chats'][0]['variants'])==1 and data['options']['role']=='analysis'
 assert not problems,problems
 log('OK live chat/edits/paths/mode/file/backup, no JS errors')
if __name__=='__main__':
 with server('run/chat'),browser() as p:
  launch('mini')
  try:test(p)
  except:log('FAIL',p.locator('body').inner_text()[-490:]);raise
