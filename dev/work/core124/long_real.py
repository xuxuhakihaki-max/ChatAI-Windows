"""End-to-end IndexedDB reload and recall from real, long histories."""
from perf_ui import *
from switch_real import workers
def recall(p,mid,n):
 errors=[];sent=[]
 p.on('pageerror',lambda e:errors.append(str(e)))
 p.on('request',lambda r:sent.append((r.headers,r.post_data_json['messages'])) if r.url.endswith('/v1/chat/completions') else None)
 assert req('start',dict(ID=mid,CPU=True)).status_code==200
 start=time.monotonic()
 while status()['Phase']!='ready':
  assert status()['Phase']=='loading' and time.monotonic()-start<315
  time.sleep(.8)
 log('loaded',mid)
 load(p)
 rec=workload(n)
 turns=rec['chats'][0]['messages']
 for i in range(n):
  turns[i*2]['text']='Bài '+str(i+1)
  turns[i*2+1]['text']='Đã đọc.'
 k=n//3
 marker='NK-7834'
 turns[2*k]['text']='Mã đối chiếu của khách hàng Sao Khuê là '+marker+'.'
 turns[2*k+1]['text']='Đã nhận mã '+marker+' cho Sao Khuê.'
 turns[-17].update(text='Sao Khuê có mã SAI-111.',stopped=True)
 turns[-19].update(text='Sao Khuê có mã SAI-222.',failed=True)
 restore(p,rec)
 p.locator('.histtitle').first.click()
 expect(p.locator('.bubble').last).to_have_text('Bài '+str(n))
 p.locator('textarea[aria-label="Nhắn ChatAI"]').fill('Mã đối chiếu của khách hàng Sao Khuê là gì? Chỉ ghi đúng mã.')
 btn(p,'Gửi tin nhắn').click()
 expect(p.locator('.bubble').last).to_contain_text('Sao Khuê')
 p.locator('[title="Dừng trả lời"]').wait_for(state='detached',timeout=420000)
 expect(p.locator('.answer .rich').last).not_to_have_text('Đã đọc.')
 answer=p.locator('.answer .rich').last.inner_text()
 assert len(sent)==1
 headers,messages=sent[0]
 assert marker in str(messages) and 'SAI-' not in str(messages)
 assert int(headers['x-chatai-history-pairs'])*2==len(messages)-2
 log(mid,'pairs',n,'sent',len(messages),'answer',repr(answer[:135]),'recall',marker in answer)
 p.reload()
 p.locator('.histtitle').first.click()
 expect(p.locator('.answer .rich').last).not_to_have_text('Đã đọc.')
 data=export(p)
 snap=data['chats'][0]['messages']
 assert len(snap)==n*2+2 and snap[2*k]['text']==turns[2*k]['text']
 assert snap[-1]['text'].strip() and not snap[-1].get('failed')
 assert not errors,errors
 assert req('stop').is_success
 assert status()['Phase']=='idle' and not workers()
 log('OK reload, context markers, history size',len(snap),'model stopped')
if __name__=='__main__':
 with server('run/chat'),browser() as p:recall(p,sys.argv[1],int(sys.argv[2]))
