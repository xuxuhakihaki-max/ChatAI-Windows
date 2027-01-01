from table_ui import *

def exercise(p,s):
 load(p)
 rows='Mã\tGiá\n'+'A\t1\nB\t2\n'*55000
 attach(p,'lon.tsv',rows)
 q='Tính tổng cột Giá theo cột Mã'
 inputbox=p.locator('textarea[aria-label="Nhắn ChatAI"]')
 inputbox.fill(q)
 btn(p,'Gửi tin nhắn').click()
 p.get_by_text('Đang tính trên toàn bộ bảng…',exact=True).first.wait_for(timeout=4000)
 start=time.monotonic()
 btn(p,'Dừng trả lời').click(timeout=4000)
 p.get_by_text('Đã dừng trả lời.',exact=True).wait_for()
 log('OK canceled worker from stop button, ms to show stop',round((time.monotonic()-start)*1000))
 p.evaluate('window.gaps=[];window.timer=setInterval(()=>gaps.push(performance.now()),20)')
 start=time.monotonic()
 inputbox.fill(q)
 btn(p,'Gửi tin nhắn').click()
 btn(p,'Dừng trả lời').wait_for()
 inputbox.fill('Đang gõ tiếp')
 p.locator('[title="Dừng trả lời"]').wait_for(state='detached',timeout=35000)
 expect(inputbox).to_have_value('Đang gõ tiếp')
 result=' '.join(p.locator('.answer').last.inner_text().split())
 ticks=p.evaluate('clearInterval(window.timer);window.gaps')
 assert 'A 55.000 55000' in result and 'B 110.000 55000' in result,result
 assert len(ticks)>2
 log('OK repeated request, 110000 records, preserved draft, time ms',round((time.monotonic()-start)*1000),'ticks',len(ticks),'max interval ms',round(max(a-b for a,b in zip(ticks[1:],ticks))))
 inputbox.fill('Đếm số dòng')
 btn(p,'Gửi tin nhắn').click()
 p.locator('[title="Dừng trả lời"]').wait_for(state='detached',timeout=35000)
 assert '110000 dòng dữ liệu' in p.locator('.answer').last.inner_text()
 assert not s.posts
 log('OK exact count, no inference request')
 data=export(p)
 assert sum(x['pages'][0]['text']==rows for x in data['files'])==1
 log('OK 440K TSV bytes in backup, no tab lost')

if __name__=='__main__':
 with fixture() as s,browser() as p:
  errors=[]
  p.on('pageerror',lambda e:errors.append(str(e)))
  p.set_default_timeout(9000)
  try:exercise(p,s)
  except:
   log(p.locator('body').inner_text()[-520:])
   raise
  assert not errors,errors
