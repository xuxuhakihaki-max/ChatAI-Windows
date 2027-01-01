"""Prepare the unmodified standard library and cap the memory of CPython/WASI."""
import io,hashlib,sys,zipfile,pathlib
source=pathlib.Path(sys.argv[1])
target=pathlib.Path(__file__).resolve().parents[2]/'app'
if hashlib.sha256(source.read_bytes()).hexdigest()!='b14b2a33a64ab8b48cc21ab0fcc87d6164de8b60edb174d75a031ccea5112a81':raise ValueError('Archive CPython 3.14.11 incorrect')
def leb(r):
 n=0
 for i in range(5):
  x=r.read(1)[0];n|=(x&127)<<(7*i)
  if x<128:return n
 raise ValueError()
def encode(n):return bytes([n]) if n<128 else bytes([(n&127)|128])+encode(n>>7)
def limit(b):
 r=io.BytesIO(b)
 out=bytearray(r.read(8));seen=False
 while tag:=r.read(1):
  data=r.read(leb(r))
  if tag==b'\x05':
   d=io.BytesIO(data)
   assert leb(d)==1
   flag=leb(d)
   assert flag in (0,1)
   low=leb(d)
   high=min(1536,leb(d) if flag else 1536)
   assert high>low and not d.read()
   data=bytes([1,1])+encode(low)+encode(high);seen=True
  out+=tag+encode(len(data))+data
 assert seen
 return out
with zipfile.ZipFile(source) as zin, zipfile.ZipFile(target/'pythonlib.zip','w',compression=zipfile.ZIP_DEFLATED,compresslevel=8) as zout:
 for f in zin.namelist():
  if f.startswith('lib/') and not f.endswith('/'):zout.writestr(f,zin.read(f))
  if f=='python.wasm':(target/f).write_bytes(limit(zin.read(f)))
