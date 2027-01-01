"""Verify prompt context selection separately from generation accuracy."""
from perf_ui import *
def run(p,s,n):
 errors=[]
 p.on('pageerror',lambda e:errors.append(str(e)))
 load(p)
 rec=workload(n)
 entries=rec['chats'][0]['messages']
 entries[0]['text']='Bài tập buổi đầu của nhóm là sắp xếp thẻ. Màu chủ đạo là xanh lơ.'
 k=n//3
 entries[k*2]['text']='Khách hàng Sao Khuê đặt mã đối chiếu là NK-7834, họp vào thứ tư.'
 entries[k*2+1]['text']='Đã nhận thông tin cho Sao Khuê.'
 entries[-17]['text']='Sao Khuê có mã SAI-111.'
 entries[-17]['stopped']=True
 entries[-19]['text']='Sao Khuê có mã SAI-222.'
 entries[-19]['failed']=True
 entries[-2]['text']='Bài kế tiếp là vòng lặp. Mã vừa nhập LOP-99.'
 restore(p,rec)
 start=time.perf_counter()
 p.locator('.histtitle').first.click()
 expect(p.locator('.bubble').last).to_contain_text('LOP-99')
 ms=(time.perf_counter()-start)*1000
 times=[]
 field=p.locator('textarea[aria-label="Nhắn ChatAI"]')
 for c in "1234567890abcd":
  start=time.perf_counter()
  field.press(c)
  p.evaluate('document.body.offsetHeight')
  times.append((time.perf_counter()-start)*1000)
 log('pairs',n,'visible',p.locator('.bubble').count(),'open ms',round(ms),'key+layout ms median',round(median(times)),'max',round(max(times)))
 assert p.locator('.bubble').count()<=20
 field.fill('Mã đối chiếu của khách hàng Sao Khuê là gì? Ghi lại màu chủ đạo ở buổi đầu.')
 p.locator('button[title="Gửi tin nhắn"]').click()
 expect(p.locator('.bubble').last).to_contain_text('Sao Khuê')
 expect(p.locator('.answer .rich').last).to_have_text('Xin chào.',timeout=15000)
 p.locator('[title="Dừng trả lời"]').wait_for(state='detached')
 assert s.posts
 prompt=str(s.posts[-1]['messages'])
 log('prompt messages',len(s.posts[-1]['messages']),'earlier matching fact', 'NK-7834' in prompt,'opening fact','xanh lơ' in prompt,'last pair','LOP-99' in prompt,'bad turns included','SAI-' in prompt)
 for term in ['NK-7834','xanh lơ','LOP-99']:assert term in prompt,term
 assert not errors and 'SAI-' not in prompt
 assert len(export(p)['chats'][0]['messages'])==n*2+2
 log('OK all turns exported, no page errors')
if __name__=='__main__':
 with fixture() as s,browser() as p:run(p,s,int(sys.argv[1]) if len(sys.argv)>1 else 500)
