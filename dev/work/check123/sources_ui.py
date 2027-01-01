from fixture import *
from pathlib import Path
import sys
def remove(p,name):
 button=p.locator('aside nav button').filter(has_text='Kho tài liệu').first
 if button.is_visible():button.click()
 else:
  btn(p,'Đính kèm').click()
  btn(p,'Chọn từ kho tài liệu').click()
 p.locator('.filerow').filter(has_text=name).get_by_title('Xóa tệp').click()
 p.locator('dialog button.danger').click()
def run(p,s):
 load(p)
 s.next=lambda req:['Mã đối chiếu là NT-73X. Nguồn [2]']
 upload(p,{'lo.txt':'Lô AN-0083 có mã đối chiếu NT-73X.'})
 answer=ask(p,'Trong tài liệu, lô AN-0083 có mã đối chiếu gì? Chỉ nêu mã và nguồn.',10)
 log('Single excerpt',p.locator('.answer').last.inner_text())
 p.locator('.sourceList button').first.click()
 expect(p.locator('dialog .preview')).to_contain_text('NT-73X')
 p.keyboard.press('Escape')
 if '--before' not in sys.argv:
  expect(p.locator('.missing-cite')).to_have_text('[2]')
  expect(p.locator('.citation-note')).to_contain_text('Không có nguồn [2]')
  assert '[2]' not in str(s.posts[-1]['messages'])
  expect(p.locator('.inline-cite')).to_have_count(0)
 remove(p,'lo.txt')
 if '--before' in sys.argv:
  p.wait_for_timeout(300)
  log('File dialog after deletion?',p.locator('dialog[open] .filerow').count(), 'source buttons',p.locator('.sourceList button').count())
  p.reload()
  log('Files present in backup after reload',len(export(p)['files']))
  return
 expect(p.locator('.sourceList button')).to_have_count(0)
 p.keyboard.press('Escape')
 p.reload()
 assert not export(p)['files']
 log('OK original reply retained, invalid marker warned without substitution, deletion persisted')
 fresh(p)
 upload(p,{'a.txt':'Chi phí đợt A là 300 đồng.','b.txt':'Chi phí đợt B là 900 đồng.'})
 expect(p.locator('.filechips .ellipsis')).to_have_count(2)
 s.next=lambda req:['Tổng theo [1] và **[2]**. Cả hai [1, 2].\n\n','~~~js\nconst ids = [99];\n~~~\n','Mảng `items[15]`, danh sách[0].']
 ask(p,'So sánh chi phí của hai đợt',10)
 a=p.locator('.answer').last
 links=a.locator('.sourceList button')
 names=[b.inner_text().split(']')[-1].strip() for b in links.all()]
 assert len(names)==2,names
 expect(a.locator('.inline-cite')).to_have_count(4)
 expect(a.locator('.missing-cite')).to_have_count(0)
 a.locator('.inline-cite').nth(1).focus()
 p.keyboard.press('Enter')
 expect(p.locator('dialog')).to_contain_text(names[1])
 p.keyboard.press('Escape')
 log('OK four inline markers, keyboard opens exact second source. Code and inline indexes not linked')
 btn(p,'Trả lời lại').last.click()
 expect(p.locator('.history-pager span').last).to_have_text('2/2')
 btn(p,'Sửa và tải xuống').last.click()
 save(p)
 ed=p.locator('.work-edit textarea')
 ed.press('Control+End')
 ed.press('Enter')
 ed.press_sequentially('Ghi chu rieng')
 remove(p,names[0])
 expect(links).to_have_count(1)
 p.keyboard.press('Escape')
 expect(ed).to_have_value(re.compile('Ghi chu rieng'))
 save(p)
 btn(p,'Đóng bản thảo').click()
 expect(a.locator('.citation-note')).to_contain_text('đã bị xóa')
 assert links.first.inner_text().startswith('[2]'),links.first.inner_text()
 expect(links.first).to_contain_text(names[1])
 a.locator('.inline-cite').first.click()
 expect(p.locator('dialog')).to_contain_text(names[1])
 p.keyboard.press('Escape')
 with p.expect_download() as down:btn(p,'Xuất trò chuyện').click()
 md=down.value.path().read_text(encoding='utf-8-sig')
 assert '[2] '+names[1] in md and names[0] not in md,md
 log('OK stable source [2] in UI, and exported Markdown after removal of [1]')
 data=export(p)
 assert [f['name'] for f in data['files']]==[names[1]]
 assert names[0] not in json.dumps(data['chats'],ensure_ascii=False)
 assert data['notebooks'][0]['refs'][0]['sourceNo']==2
 assert len(data['notebooks'][0]['refs'])==1
 assert 'Ghi chu rieng' in data['notebooks'][0]['text']
 chat=data['chats'][0]
 for path in [chat,*chat['variants']]:
  assert path['messages'][0]['lostFile']
  assert len(path['messages'][1]['refs'])==1
  assert path['messages'][1]['refs'][0]['sourceNo']==2
 restore(p,data)
 p.locator('.histrow').first.click()
 expect(p.locator('.sourceList button')).to_have_count(1)
 assert p.locator('.sourceList button').first.inner_text().startswith('[2]')
 btn(p,'Phiên bản trước').last.click()
 expect(p.locator('.history-pager span').last).to_have_text('1/2')
 assert p.locator('.sourceList button').first.inner_text().startswith('[2]')
 log('OK edited document, backup, restore and old answer paths keep only surviving excerpt under [2]')

if __name__=='__main__':
 with fixture() as s,browser() as p:
  errors=[]
  p.on('pageerror',lambda e:errors.append(str(e)))
  p.set_default_timeout(6000)
  try:run(p,s)
  except:
   log(p.locator('body').inner_text()[-650:])
   raise
  assert not errors,errors
