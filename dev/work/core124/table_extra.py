"""Exercise grouped counts and sums through actual document workers."""
from table_ui import *
def run(p,s):
 errors=[]
 p.on('pageerror',lambda e:errors.append(str(e)))
 load(p)
 for name,sep,codec in [('ban.csv',';','utf-8-sig'),('ban.tsv','\t','utf-16')]:
  data='Vùng;Mặt hàng;Doanh thu\r\nNam;Trà;0\r\nBắc;Mận;-0,4\r\nNam;Trà;\r\nNam;"Bánh\nngọt";0,3\r\n;Trà;0,1\r\n'
  attach(p,name,data.replace(';',sep).encode(codec))
  def rows(question,want):
   ask(p,question,25)
   got=p.locator('.answer').last.locator('tbody tr').all_inner_texts()
   assert got==want,(question,got)
  rows('Đếm số dòng theo từng vùng',['Nam\t3','Bắc\t1','(Trống)\t1'])
  rows('Đếm ô trống cột Doanh thu theo vùng',['Nam\t1','Bắc\t0','(Trống)\t0'])
  rows('Đếm số ô có dữ liệu trong cột Doanh thu theo cột Vùng',['Nam\t2','Bắc\t1','(Trống)\t1'])
  rows('Đếm số giá trị khác nhau của cột Mặt hàng theo vùng',['Nam\t2','Bắc\t1','(Trống)\t1'])
  rows('Tính tổng Doanh thu theo từng Vùng',['Nam\t0,3\t2','Bắc\t-0,4\t1','(Trống)\t0,1\t1'])
  assert 'là 0.' in ask(p,'Tổng doanh thu',15)
  log('OK',name,codec,'all 6 operations, no inference')
  fresh(p)
 assert not s.posts and not errors,(len(s.posts),errors)
if __name__=='__main__':
 with fixture() as s,browser() as p:run(p,s)
