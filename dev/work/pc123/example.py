"""Check an example returned by a model in disposable CPython WASM only."""
from fixture import *
from verify_code import sample
import ast
def review(p,data):
 src=sample(data['answer'])
 if not src:
  log('No reviewable function')
  return
 suffix=data['answer'].split(src,1)[1].splitlines()
 # Only simple assignments, function call and print. Never execute on host.
 example=None
 for end in range(len(suffix),0,-1):
  try:
   tail='\n'.join(suffix[:end])
   tree=ast.parse(tail)
  except (SyntaxError,ValueError):continue
  if not tree.body:continue
  if not all(isinstance(n,(ast.Module,ast.Assign,ast.List,ast.Name,ast.Load,ast.Store,ast.Constant,ast.Call,ast.Expr,ast.Tuple)) for n in ast.walk(tree)):continue
  calls=[n for n in ast.walk(tree) if type(n)==ast.Call]
  if not all(isinstance(n.func,ast.Name) and n.func.id in ('print','xoa_trung') for n in calls):continue
  if not {'print','xoa_trung'}=={n.func.id for n in calls}:continue
  example=src+'\n'+tail
  break
 if not example:
  log('Example needs manual review')
  return
 result=p.evaluate("""async source=>{
 const lib=await import('./plus.js')
 return await lib.runCode('python',source,'',new AbortController().signal)
 }""",example)
 log(data['model'],'WASM example exit',result['exit'],'stdout',result['stdout'][:200],'stderr',result['stderr'][:230])
if __name__=='__main__':
 with fixture(),browser() as p:
  load(p)
  for f in sys.argv[1:]:
   for line in Path(f).read_text().splitlines():
    data=json.loads(line)
    if data.get('key')=='fn':review(p,data)
