from fixture import *
from io import BytesIO
from docx import Document
from reportlab.pdfgen.canvas import Canvas
from reportlab.pdfbase.ttfonts import TTFont
from reportlab.pdfbase import pdfmetrics
def pdf(n):
 pdfmetrics.registerFont(TTFont('Test',os.environ.get('TEST_TTF','/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf')))
 b=BytesIO();c=Canvas(b)
 for i in range(1,n+1):
  c.setFont('Test',12);c.drawString(20,550,'Phiếu TK-84. Hẹn ngày 18 tháng 2 tại Đắk Lắk.' if i==2 else 'Mẫu kiểm tra trang '+str(i));c.showPage()
 c.save();return b.getvalue()
def docx():
 d=Document()
 d.add_paragraph('Biên bản Đắk Lắk · MH-85 · Nguyễn Ngọc Ánh')
 d.add_table(rows=1,cols=1).cell(0,0).text='Đơn giá 458.000 đồng'
 b=BytesIO();d.save(b);return b.getvalue()
def put(p,files):
 p.locator('input[type=file][multiple]').first.set_input_files([{'name':k,'mimeType':'text/plain','buffer':v} for k,v in files.items()])
def test(p,s):
 load(p)
 el=p.locator('textarea[aria-label="Nhắn ChatAI"]')
 el.fill('Đang gõ thử')
 put(p,{'hẹn.pdf':pdf(3),'hợp đồng.docx':docx(),'Tên.csv':'Tên,Giá\nHạnh,23000'.encode('utf-16')})
 expect(p.locator('.filechips .ellipsis')).to_have_count(3,timeout=20000)
 expect(el).to_have_value('Đang gõ thử')
 p.locator('.filechips .ellipsis').nth(1).click()
 p.get_by_text('Đơn giá 458.000 đồng',exact=False).last.wait_for();p.keyboard.press('Escape')
 ask(p,'Ngày hẹn TK-84, tên ở MH-85 và giá ở tệp Tên.csv là gì?',20)
 body=str(s.posts[-1]['messages'])
 for value in ['18 tháng 2 tại Đắk Lắk','trang 2','Nguyễn Ngọc Ánh','Hạnh,23000']:assert value in body,(value,body[-1700:])
 p.locator('.sourceList button').filter(has_text='hẹn.pdf').first.click()
 p.get_by_text('Hẹn ngày 18 tháng 2',exact=False).last.wait_for()
 p.keyboard.press('Escape')
 log('OK real PDF page 2, DOCX (paragraph + table), UTF-16 CSV, actual preview & source buttons')
 fresh(p);el.fill('Vẫn đang soạn')
 for files,error in [
  ({'tốt.txt':b'ok','sai.docx':b'invalid'},'DOCX hỏng'),
  ({'rác.txt':b'\0\0abcdef'},'nhị phân'),({'lớn.txt':b'a'*450001},'450.000'),
  ({'x.exe':b'abc'},'Chỉ nhận PDF'),({'trống.txt':b' '},'không có lớp chữ'),({'rất dài.pdf':pdf(151)},'150 trang')]:
  put(p,files);p.get_by_text(error,exact=False).last.wait_for()
  assert p.locator('.filechips').count()==0
  expect(el).to_have_value('Vẫn đang soạn')
 assert len(export(p)['files'])==3
 log('OK all-or-nothing import, malformed DOCX, binary text, oversized, unsupported, blank & 151-page PDF')
 put(p,{'hủy.pdf':pdf(150)})
 btn(p,'Hủy đọc').click(timeout=6000)
 p.get_by_text('Đã hủy đọc tệp.',exact=True).wait_for()
 expect(el).to_have_value('Vẫn đang soạn')
 assert len(export(p)['files'])==3
 log('OK cancel PDF mid-read; no partial file saved')
 put(p,{'a.tsv':'cột 1\tcột 2\r\nHùng\t7'.encode('utf-8-sig'),'b.py':b'print(42)\n','c.md':'# Luyện tập'.encode()})
 expect(p.locator('.filechips .ellipsis')).to_have_count(3)
 data=export(p)
 assert 'Hùng\t7' in data['files'][0]['pages'][0]['text']
 log('OK TSV tab, UTF-8 BOM, Markdown, Python')
 if el.input_value():p.once("dialog",lambda d:d.accept())
 fresh(p)
 big={f'test{i}.txt':(('Dòng dữ liệu đã kiểm tra để đo độ trễ và khả năng tìm kiếm. \n'*7200)[:434000]+'\nBản ghi cuối KV-'+str(80+i)+' dành cho Ánh Dương.').encode() for i in range(3)}
 put(p,big);expect(p.locator('.filechips .ellipsis')).to_have_count(3,timeout=20000)
 p.evaluate('window.gaps=[];window.timer=setInterval(()=>gaps.push(performance.now()),20)')
 el.fill('Nhắc lại bản ghi KV-81 cuối tệp')
 btn(p,'Gửi tin nhắn').click()
 btn(p,'Dừng trả lời').click(timeout=6000)
 p.locator('[title="Dừng trả lời"]').wait_for(state='detached')
 p.get_by_text('Đã dừng trả lời.',exact=True).wait_for()
 count=len(s.posts)
 start=time.monotonic()
 ask(p,'Nhắc lại bản ghi KV-81 cuối tệp',60)
 assert len(s.posts)==count+1
 assert 'KV-81 dành cho Ánh Dương' in str(s.posts[-1])
 gaps=p.evaluate('clearInterval(timer);gaps')
 log('OK 3 x 434K text search, abort & retry, found final record; round trip ms (fixture)',round(1000*(time.monotonic()-start)),'main heartbeat count',len(gaps),'max ms gap',round(max([0]+[b-a for a,b in zip(gaps,gaps[1:])])))
if __name__=='__main__':
 with fixture() as s,browser() as p:
  p.set_default_timeout(6500)
  try:test(p,s)
  except:log('FAIL',p.locator('body').inner_text()[-690:]);p.screenshot(path='results/files-fail.png');raise
