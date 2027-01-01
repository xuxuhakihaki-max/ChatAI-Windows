from harness import *
from tasks import buildcases
import re
version=sys.argv[1]
names=sys.argv[2:]
def norm(v):return re.sub(r'(?<=\d)[.,\s](?=\d{3}\b)','',v.strip().casefold())
def score(text,checks,avoid):
 return all(norm(k) in norm(text) for k in checks) and not any(norm(k) in norm(text) for k in avoid)
def strict_grade(row):
 if row['key'] not in {'shipping','format','sales','stock'}:return
 row['keyword_match']=row.pop('passed',None)
 row['scoring']='functional'
 try:
  check=Path(__file__).resolve().with_name('grade-p0.cjs')
  proc=subprocess.run(['node',str(check)],input=json.dumps(row)+'\n',capture_output=True,text=True,timeout=7,check=True)
  details=json.loads(proc.stdout)
  row['checks']=details
  row['passed']=details['passed']
 except (OSError,ValueError,KeyError,subprocess.SubprocessError):
  row['passed']=None
  row['checks']={'reason':'Không chấm được. Kiểm tra Node và thư viện trong package-lock.json.'}

def run(name):
 out=Path(f'results/{version}-{name}.jsonl')
 done={json.loads(line)['key'] for line in out.read_text().splitlines()} if out.exists() else set()
 cases=buildcases()
 if len(done)==len(cases):return
 info=next(i for i in json.load(open('build/ChatAI/src/models.json')) if i['id']==name)
 t=time.time()
 while not all(Path('test/models/'+f['name']).is_file() for f in info['files']):
  if time.time()-t>1500:raise RuntimeError('model timeout')
  time.sleep(4)
 with server('test/base' if version=='base' else 'next/next'):
  launch(name)
  with browser() as p:
   p.goto(url+'/chatai.html')
   p.locator('.landing').wait_for()
   def route(r):
    data=r.request.post_data_json
    data['seed']=20261227
    data['max_tokens']=min(430,data.get('max_tokens',430))
    r.continue_(post_data=json.dumps(data,ensure_ascii=False))
   p.route('**/v1/chat/completions',route)
   for case in cases:
    if case['key'] in done:continue
    if Path('results/pause-'+version).exists():return
    log(version,name,case['key'])
    try:
     fresh(p)
     if case['files']:upload(p,case['files'])
     start=time.perf_counter()
     ans=ask(p,case['q'])
     via=p.locator('.answer .author').last.inner_text()
     refs=p.locator('.answer').last.locator('.sourceList button').all_text_contents()
     ok=score(ans,case['expected'],case['negative'])
     second=''
     if case['follow']:
      second=ask(p,case['follow'][0])
      ok=ok and score(second,case['follow'][1],[])
     result=dict(key=case['key'],passed=ok if case['expected'] else None,via=via,text=ans,second=second,refs=refs,elapsed=round(time.perf_counter()-start,2))
     if case['key']=='shipping':
      # Read the program instead of labels and toolbar captions.
      snippets=p.locator('.answer').last.locator('.rich pre code').all_text_contents()
      if snippets:result['text']='\n'.join('~~~javascript\n'+src+'\n~~~' for src in snippets).replace('~~~','`'*3)
     strict_grade(result)
     with out.open('a') as f:print(json.dumps(result,ensure_ascii=False),file=f)
     log(result['passed'],ans[:90].replace('\n',' '),round(result['elapsed']))
    except Exception as e:
     log('Failure',case['key'],str(e)[:300],p.locator('body').inner_text()[-500:]);traceback.print_exc()
     if status()['Phase']!='ready':raise
     p.reload();p.locator('.landing').wait_for()
  req('stop')
for name in names:
 if Path('results/pause-'+version).exists():break
 try:run(name)
 except Exception:traceback.print_exc()
