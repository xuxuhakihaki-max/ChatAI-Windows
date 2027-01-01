from table_ui import *

def exercise(p,s):
 load(p)
 attach(p,'phan-tich.csv','"Vùng, miền";"Giá theo ngày"\n"Miền | Trung";-0,2\n"Miền | Trung";0,4\nĐông;\n;3,75'.encode('utf-16'))
 q='Trung bình cột “Giá theo ngày” theo cột "Vùng, miền"'
 answer=ask(p,q,15)
 grid=p.locator('.rich table').last
 actual=grid.locator('tbody tr').all_inner_texts()
 assert actual==['Miền | Trung\t0,1\t2','Đông\t—\t0','(Trống)\t3,75\t1'],actual
 log('OK UTF-16 semicolon, VN decimals, quoted names, literal pipe and empty groups',actual)
 ask(p,'Tính tổng cột X',10)
 expect(p.locator('.rich').last).to_contain_text('Các cột hiện có')
 p.route('**/documents-worker.js',lambda route:route.abort('failed'),times=1)
 inp=p.locator('textarea[aria-label="Nhắn ChatAI"]')
 inp.fill(q);btn(p,'Gửi tin nhắn').click()
 p.get_by_text('Thử lại',exact=True).last.wait_for()
 log('Worker load deliberately blocked once. UI message',p.locator('.rich').last.inner_text())
 inp.fill('Câu tiếp theo')
 btn(p,'Thử lại').last.click()
 expect(p.locator('.rich table').last).to_be_visible()
 expect(p.locator('.rich').last).to_contain_text('Miền | Trung')
 expect(inp).to_have_value('Câu tiếp theo')
 assert len(s.posts)==0
 log('OK retry without re-upload, preserved input')
 fresh(p)
 attach(p,'hong.csv','Tên,Giá\nA,500\nB,12 đồng')
 assert 'thứ 2' in ask(p,'Tính tổng cột Giá',10)
 upload(p,{'so.tsv':'Tên\tGiá\nA\t15'})
 expect(p.locator('.filechips .ellipsis')).to_have_count(2)
 assert 'riêng một tệp' in ask(p,'Tính tổng cột Giá',10)
 assert len(s.posts)==0
 log('OK non-numeric error identifies row and ambiguous table choice never calls model')
 fresh(p)
 attach(p,'khong-hop-le.csv','A,B\n1\n2,3')
 assert 'Chưa tách' in ask(p,'Đếm số dòng',10)
 log('OK malformed table, no partial count')
if __name__=='__main__':
 with fixture() as s,browser() as p:
  errors=[]
  p.on('pageerror',lambda e:errors.append(str(e)))
  p.set_default_timeout(7000)
  try:exercise(p,s)
  except:
   log(p.locator('body').inner_text()[-450:])
   raise
  assert not errors,errors
