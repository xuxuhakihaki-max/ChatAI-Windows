"""Use only the short-lived browser WASM Python sandbox for generated solutions.
The host parses a limited AST for review. It never executes generated Python."""
import ast
from fixture import *
def sample(text):
 lines=text.splitlines()
 start=next((i for i,x in enumerate(lines) if x.lstrip().startswith('def xoa_trung(')),None)
 if start is None:return
 for n in range(len(lines),start,-1):
  try:parsed=ast.parse('\n'.join(lines[start:n]))
  except (SyntaxError,ValueError):continue
  if not parsed.body:continue
  func=parsed.body[0]
  if type(func)!=ast.FunctionDef or func.name!='xoa_trung':continue
  for node in ast.walk(func):
   if isinstance(node,(ast.Import,ast.ImportFrom,ast.With,ast.Global,ast.Nonlocal,ast.ClassDef,ast.Try,ast.While,ast.Lambda)):return
   if isinstance(node,ast.Attribute) and node.attr not in {'copy','add','append','count','fromkeys','keys','index','remove','sort'}:return
   if isinstance(node,ast.Name) and node.id.startswith('_'):return
   if isinstance(node,ast.Call) and isinstance(node.func,ast.Name) and node.func.id not in {'list','set','len','dict','range','enumerate','sorted','tuple','any','all','reversed','zip','print'}:return
  return '\n'.join(lines[start:start+func.end_lineno])
def verify(p):
 p.goto(url+'/chatai.html')
 p.locator('.landing').wait_for()
 out=Path('results/code-check.json')
 cache=json.loads(out.read_text()) if out.exists() else {}
 for f in sorted(Path('results/p1').glob('122standard-*.jsonl')):
  for raw in f.read_text().splitlines():
   r=json.loads(raw)
   if r['key']!='fn':continue
   model=r['model']
   if model in cache and cache[model].get('answer')==r['answer']:continue
   src=sample(r['answer'])
   if not src:log('manual review needed',model);continue
   src+="""

import json
report=[]
for ds in [[], [3], [3,3,1,1,2], [3,8,3,1,8,2,1], ["b","a","b","b","a","d"]]:
    original=ds.copy()
    answer=xoa_trung(ds)
    expected=list(dict.fromkeys(original))
    report.append(dict(test=original,expected=expected,got=answer,unchanged=ds==original,ok=ds==original and answer==expected and type(answer)==list))
print(json.dumps(report,ensure_ascii=False))
"""
   res=p.evaluate("""async source=>{
    const lib=await import('./plus.js')
    return await lib.runCode('python',source,'',new AbortController().signal)
   }""",src)
   if res['exit']!=0:log('WASM error',model,res['stderr'][:200]);continue
   report=json.loads(res['stdout'].splitlines()[-1])
   cache[model]=dict(code=src,answer=r['answer'],report=report)
   out.write_text(json.dumps(cache,ensure_ascii=False,indent=2))
   log('WASM',model,sum(1 for case in report if case['ok']),'of',len(report),'cases correct and input preserved')
if __name__=='__main__':
 with fixture(),browser() as p:verify(p)
