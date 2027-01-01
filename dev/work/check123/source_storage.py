from sources_ui import *
def check(p,s):
 load(p)
 upload(p,{'goc.txt':'Đơn DL-225, giao thứ năm.'})
 s.next=lambda obj:['Giao thứ năm [1].']
 ask(p,'Giao khi nào?',12)
 expect(p.locator('.inline-cite')).to_have_count(1)
 original=export(p)
 q=p.context.new_page()
 q.set_default_timeout(9000)
 load(q)
 # Cancel must not alter the linked answer.
 p.locator('aside nav button').filter(has_text='Kho tài liệu').first.click()
 p.get_by_title('Xóa tệp').first.click()
 btn(p,'Hủy').click()
 expect(p.locator('.inline-cite')).to_have_count(1)
 assert original['files']==export(p)['files']
 log('OK cancelling file deletion preserves file and linked answer')
 ask(q,'Tin mới ở thẻ khác',12)
 other=export(q)
 remove(p,'goc.txt')
 p.get_by_text('Dữ liệu đã thay đổi.',exact=False).wait_for()
 expect(p.locator('.inline-cite')).to_have_count(1)
 p.reload()
 now=export(p)
 assert now['files']==original['files'] and now['chats']==other['chats']
 q.close()
 log('OK stale deletion blocked; file and new chat survived, verified by reloading')
 btn(p,'Chat tạm thời').click()
 upload(p,{'tam.txt':'Văn bản TẠM-88.'})
 ask(p,'Văn bản ghi gì?',12)
 expect(p.locator('.sourceList button')).to_have_count(1)
 remove(p,'tam.txt')
 expect(p.locator('dialog[open]')).to_be_visible()
 p.keyboard.press('Escape')
 expect(p.locator('.sourceList button')).to_have_count(0)
 p.reload()
 final=export(p)
 assert final['files']==now['files'] and final['chats']==now['chats'] and final['rev']==now['rev'],final['rev']
 log('OK removal of temporary file did not write to persistent storage')
if __name__=='__main__':
 with fixture() as s,browser() as p:
  errors=[]
  p.on('pageerror',lambda e:errors.append(str(e)))
  p.set_default_timeout(7000)
  try:check(p,s)
  except:
   log(p.locator('body').inner_text()[-390:])
   raise
  assert not errors,errors
