"""Static release checks. Pass the original 1.2.3 ZIP as an optional first argument."""
from pathlib import Path
import subprocess,sys,hashlib,struct,zipfile,difflib,json
root=Path(__file__).resolve().parents[3]
def sha(p):
 with p.open('rb') as f:return hashlib.file_digest(f,'sha256').hexdigest()
def pe(p):
 with p.open('rb') as f:
  assert f.read(2)==b'MZ',p
  f.seek(60)
  f.seek(struct.unpack('<I',f.read(4))[0])
  assert f.read(4)==b'PE\0\0',p
  fmt,sec,_,_,_,_,flags=struct.unpack('<HHIIIHH',f.read(20))
  assert fmt==0x8664 and sec>=1 and flags&2,p
  hdr=f.read(240)
  assert struct.unpack_from('<H',hdr)[0]==0x20b,p
  return struct.unpack_from('<H',hdr,68)[0],struct.unpack_from('<II',hdr,128)
def verify():
 exe=root/'ChatAI.exe'
 subsystem,resource=pe(exe)
 assert subsystem==2 and min(resource)>0
 assert b'ChatAI-PC-1.2.4' in exe.read_bytes()
 print('Windows x64 GUI PE32+, resource directory present, release ID, EXE SHA-256',sha(exe))
 checks=json.loads((root/'src/engine.json').read_text())
 for name,digest in checks.items():
  p=root/'engine'/name
  assert sha(p)==digest,name
  if p.suffix.lower() in ['.exe','.dll']:pe(p)
 print('Verified engine manifest and Windows x64 binary headers:',len(checks),'files')
 models=json.loads((root/'src/models.json').read_text())
 mini=next(m for m in models if m['id']=='mini')['files'][0]
 m=root/'models'/mini['name']
 assert m.stat().st_size==mini['size'] and sha(m)==mini['sha']
 assert list((root/'models').glob('*.gguf'))==[m]
 print('Bundled Mini weight verified',m.name)
 assert (root/'app/start.html').read_bytes()==(root/'app/index.html').read_bytes()
 for name in ['app/app.js','app/plus.js','app/start.js','app/check.js','app/documents-worker.js','app/desktop.js','app/code-worker.js','app/quickjs.wasm','ChatAI.png','Them-CUDA.cmd']:
  assert (root/name).stat().st_size>0
 assert (root/'Them-CUDA.cmd').read_bytes().endswith(b'\r\n')
 if len(sys.argv)>1:
  base=Path(sys.argv[1])
  assert sha(base)=='467b65ceb9f9636f66c773e2f4ee86540201ac43c36069806b52a4f42c4b9294'
  with zipfile.ZipFile(base) as z:
   old=lambda path:z.read('ChatAI/'+path)
   names=[k.removeprefix('ChatAI/') for k in z.namelist() if not k.endswith('/')]
   assert all((root/k).is_file() for k in names)
   protected=['src/ui/web.js','src/ui/web-sources.jsx','src/web.go','src/news.go','app/plus.css','app/start.js','src/models.json','src/engine.json','app/chatai.html']
   protected.extend(k for k in names if k.startswith('dev/work/') or k.endswith('_test.go'))
   for k in protected:assert old(k)==(root/k).read_bytes(),k
   diff=list(difflib.unified_diff(old('app/app.js').decode().splitlines(),(root/'app/app.js').read_text().splitlines(),n=0))
   functions=['Plus.planWeb(','Plus.lookupWeb(','Plus.webGuide(','WebSources,','webStatus:','web-preview','web-offline','kind==="web"']
   assert not [x for x in diff if x[:1] in '+-' and any(term in x for term in functions)]
   print('All upstream paths retained. Web sources, original test files, catalog and core search calls unchanged.')
if __name__=='__main__':verify()
