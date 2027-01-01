"""Collect browser test helpers in a disposable folder without modifying the old suites."""
import argparse,os,sys,subprocess,tempfile,shutil
from pathlib import Path
work=Path(__file__).resolve().parent.parent
ap=argparse.ArgumentParser()
ap.add_argument('--out',type=Path,required=True)
ap.add_argument('--port',type=int,default=18187)
ap.add_argument('cases',nargs='+',help='Python filename without extension, optionally followed by :arg1:arg2')
opts=ap.parse_args()
out=opts.out.resolve()
out.mkdir(parents=True,exist_ok=True)
env={**os.environ,'CHAT_APP':str(work.parent.parent/'app'),'PYTHONUNBUFFERED':'1'}
failed=[]
with tempfile.TemporaryDirectory(prefix='chatai-qa-') as name:
 base=Path(name)/"dev"/"work"/"core125"
 base.mkdir(parents=True)
 for sub in ('browser122','check123','pc123','core124','core125','core126','core127'):
  for item in (work/sub).glob('*.py'):
   shutil.copy2(item,base/item.name)
 # On a launcher round trip /api/status contains models in the production
 # Go server. Include one synthetic model in the browser-only test service.
 f=base/'fixture.py'
 fixture=f.read_text().replace('json.dumps(dict(state=state))','json.dumps(dict(state=state,models=[dict(id="vision",Ready=True,Total=500000000,model="Fixture",name="Vision 2B")]))')
 f.write_text(fixture.replace("('127.0.0.1',18186)","('127.0.0.1',"+str(opts.port)+")"))
 h=base/'harness.py'
 h.write_text(h.read_text().replace('127.0.0.1:18186','127.0.0.1:'+str(opts.port)))
 for case in opts.cases:
  if (out/'halt').exists():break
  script,*args=case.split(':')
  if not script.isidentifier() or not (base/(script+'.py')).is_file():raise SystemExit('Invalid case '+script)
  log=out/(case.replace(':','-')+'.log')
  print('Start',case,flush=True)
  with log.open('w') as f:
   result=subprocess.run([sys.executable,script+'.py',*args],cwd=base,env=env,stdout=f,stderr=subprocess.STDOUT)
  ok=not result.returncode and 'JS Error ' not in log.read_text()
  if not ok:failed.append(case)
  print('PASS' if ok else 'FAIL',case,flush=True)
 if failed:raise SystemExit('Failed: '+', '.join(failed))
