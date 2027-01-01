"""Check the bundled llama.cpp release's actual prompt limits on local Mini.
Run inside the disposable Linux QA workspace, with Mini in run/models.
"""
from pathlib import Path
import json,subprocess,os,socket,time,httpx
model=next(Path('run/models').glob('Qwen3-0.6*.gguf')).resolve()
with socket.socket() as sock:
 sock.bind(('127.0.0.1',0))
 port=sock.getsockname()[1]
engine=Path('run/engine').resolve()
cmd=[str(engine/'llama-server'),'-m',str(model),'--alias','chatai','--host','127.0.0.1','--port',str(port),'--no-ui','--no-ui-mcp-proxy','--no-slots','--offline','--reasoning','off','-np','1','-t','3','-c','12288','-b','512','-ub','256','--cache-ram','0','--log-disable','--device','none','-ngl','0','--no-mmproj-offload']
with subprocess.Popen(cmd,cwd=engine,stdout=subprocess.DEVNULL) as proc:
 try:
  h=httpx.Client(base_url='http://127.0.0.1:'+str(port),timeout=160,trust_env=False)
  for i in range(180):
   if proc.poll()!=None:raise RuntimeError('llama-server failed to open')
   try:
    if h.get('/v1/models').status_code==200:break
   except httpx.ConnectError:pass
   time.sleep(0.5)
  props=h.get('/props').json()
  print('context',props.get('default_generation_settings',{}).get('n_ctx'))
  for name,chunk in [('vi','Hãy giải thích ngắn gọn những nguyên tắc của lập trình. '),('utf8','🍊🐬🌏'),('digits','0123456789'),('code','a+b[i]={x:3};\n')]:
   def repeat(n):return (chunk*(n//len(chunk)+1))[:n]
   payload=dict(model='chatai',messages=[dict(role='system',content='Trợ lý.'),dict(role='user',content=repeat(7000)),dict(role='assistant',content=repeat(7000)),dict(role='user',content='Chào bạn')],max_tokens=12,stream=True,chat_template_kwargs=dict(enable_thinking=False))
   r=h.post('/apply-template',json=payload)
   assert r.is_success,r.text[:120]
   r=h.post('/tokenize',json=dict(content=r.json()['prompt'],add_special=True,parse_special=True))
   assert r.is_success,r.text[:120]
   n=len(r.json()['tokens'])
   print(name,'14000 characters',n,'tokens')
   if n>12288:
    with h.stream('POST','/v1/chat/completions',json=payload) as got:
     print(name,'status',got.status_code,got.read()[:310] if got.status_code!=200 else next(got.iter_lines())[:210])
 finally:
  proc.kill()
  proc.wait()
