"""Race rapid model changes against startup, inference and an obsolete browser session."""
from switch_real import *
def retire(session):
 start=time.monotonic()
 r=client.post('/api/stop',json={},headers={'X-ChatAI-Session':session})
 assert r.is_success
 assert status()['Phase']=='idle' and not workers(),(status()['Phase'],workers())
 return round(time.monotonic()-start,3)
def begin(mid):
 assert status()['Phase']=='idle'
 r=req('start',{'ID':mid,'CPU':False})
 assert r.is_success
 return r.json()['Session']
def ready(mid):
 start=time.monotonic()
 while time.monotonic()-start<325:
  now=status()
  assert now['ID']==mid and now['Phase']!='error',now.get('Note')
  if now['Phase']=='ready':
   assert len(workers())==1
   return
  time.sleep(.4)
 raise AssertionError('load timeout')
def run():
 prev=''
 for seconds,mid in zip([.05,.45,1.25,.2,.3,.1,.7,.12],['nova','four','pro','mini']*2):
  sid=begin(mid)
  assert sid and sid!=prev
  assert req('start',{'ID':'mini'}).status_code==409
  if prev: assert client.post('/api/stop',json={},headers={'X-ChatAI-Session':prev}).status_code==409
  time.sleep(seconds)
  log('OK cancelled startup',mid,'stop seconds',retire(sid))
  prev=sid
 old=begin('mini');ready('mini')
 headers={'X-ChatAI-Session':old,'X-ChatAI-Model':'mini'}
 body=dict(model='chatai',stream=True,max_tokens=512,temperature=0,messages=[dict(role='user',content='Hãy đếm từ 1 đến 200 bằng chữ tiếng Việt, mỗi số một dòng.')])
 with client.stream('POST','/v1/chat/completions',json=body,headers=headers) as reply:
  assert reply.is_success
  seen=0
  for line in reply.iter_lines():
   if line.startswith('data: ') and line!='data: [DONE]':
    data=json.loads(line[6:])
    if (data.get('choices') or [{}])[0].get('delta',{}).get('content'):seen+=1
    if seen>=2:break
  assert seen>=2
  log('OK stop during real SSE, seconds',retire(old))
 new=begin('four')
 ready('four')
 assert new!=old
 assert client.post('/v1/chat/completions',headers=headers,json=body).status_code==409
 assert client.post('/api/stop',json={},headers=headers).status_code==409
 body.update(stream=False,max_tokens=18,messages=[dict(role='user',content='Chỉ ghi đúng mã TK-582.')])
 reply=client.post('/v1/chat/completions',headers={'X-ChatAI-Session':new,'X-ChatAI-Model':'four'},json=body)
 assert reply.status_code==200
 answer=reply.json()['choices'][0]['message']['content']
 assert answer.strip()
 log('OK new model answered after interruption, correct code','TK-582' in answer,'stop seconds',retire(new))
if __name__=='__main__':
 with server('run/chat'):run()
