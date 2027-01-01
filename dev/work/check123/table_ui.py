"""CSV/TSV integration via the working app, UI events, real workers, disposable profile."""
from fixture import *
import sys
def attach(p,name,content):
 data=content if isinstance(content,bytes) else content.encode()
 p.locator('input[type=file][multiple]').first.set_input_files([{'name':name,'mimeType':'text/plain','buffer':data}])
 expect(p.locator('.filechips .ellipsis')).to_have_count(1)
def baseline(p,s):
 for fname,txt,q,expected in [
  ('kho.csv','Khu vực,Tiền\nNam,12500\nBắc,28000\nBắc,14000\nNam,12500','Tính tổng cột Tiền theo cột Khu vực',['Nam 25.000 2','Bắc 42.000 2']),
  ('don.csv','Hàng,Doanh thu\n"Trà, sen",10500\nCà phê,18000\nNước,10000','Tính tổng cột Doanh thu',['38.500','3 dòng']),
  ('cuoi.tsv','Quầy\tGiá\nA\t30\nB\t\n','Tính tổng cột Giá',['30','bỏ qua 1 ô trống']),
  ('giong.csv','Sp,Gia,Giá\nA,10,23\nB,29,25','Tính tổng cột Giá',['48']),
  ('dong.csv','\nKhu vực;Tiền\nA;10,5\nB;5,3','Tính tổng cột Tiền',['15,8'])
 ]:
  attach(p,fname,txt)
  response=' '.join(ask(p,q,10).split())
  log(fname,response)
  if '--before' not in sys.argv:
   for x in expected: assert x in response,(x,response)
  fresh(p)
 assert len(s.posts)==0,s.posts
 log('Requests to model',len(s.posts))

if __name__=='__main__':
 with fixture() as s,browser() as p:
  errors=[]
  p.on('pageerror',lambda e:errors.append(str(e)))
  p.set_default_timeout(8500)
  load(p)
  baseline(p,s)
  assert not errors,errors
