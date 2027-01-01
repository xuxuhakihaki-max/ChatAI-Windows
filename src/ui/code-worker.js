import {runtimeHint} from './runtime.js'
// One short-lived Worker per run. No host evaluation, device files or network imports.
import {WASI, Directory, PreopenDirectory, File, OpenFile, ConsoleStdout} from '@bjorn3/browser_wasi_shim'
import {unzipSync} from 'fflate'
import {newQuickJSWASMModuleFromVariant,newVariant} from 'quickjs-emscripten-core'
import variant from '@jitl/quickjs-wasmfile-release-sync'
const utf8=new TextEncoder(), bytes=new TextDecoder()
let stdout='',stderr='',used=0
function put(text,error=false){
 const portion=String(text).slice(0,Math.max(0,24000-used))
 if(error)stderr+=portion
 else stdout+=portion
 used+=portion.length
 if(used>=24000)throw Error('Đã dừng vì đầu ra vượt 24.000 ký tự.')
}
async function load(name){
 const r=await fetch(new URL(name,location.href))
 if(!r.ok)throw Error('Thiếu thành phần '+name+'. Hãy giải nén đầy đủ.')
 return await r.arrayBuffer()
}
async function python(src,input){
 const [wasm,lib]=await Promise.all([load('python.wasm'),load('pythonlib.zip')])
 const root=new Map()
 for(const [path,data] of Object.entries(unzipSync(new Uint8Array(lib)))){
  let d=root,parts=path.split('/'),leaf=parts.pop()
  for(const key of parts){
   if(!d.has(key))d.set(key,new Directory(new Map()))
   d=d.get(key).contents
  }
  d.set(leaf,new File(data,{readonly:true}))
 }
 const errorBytes=new TextDecoder()
 const fds=[
   new OpenFile(new File(utf8.encode(input),{readonly:true})),
   new ConsoleStdout(buf=>put(bytes.decode(buf,{stream:true}))),
   new ConsoleStdout(buf=>put(errorBytes.decode(buf,{stream:true}),true)),
   new PreopenDirectory('/',root)
 ]
 const wasi=new WASI(['python','-S','-B','-X','utf8','-c',src],['PYTHONHOME=/','PYTHON_COLORS=0','NO_COLOR=1','PYTHONUTF8=1','PYTHONIOENCODING=utf-8','PYTHONDONTWRITEBYTECODE=1'],fds,{debug:false})
 const imports={...wasi.wasiImport}
 for(const key of ['sock_accept','sock_recv','sock_send','sock_shutdown','fd_allocate','fd_pwrite','fd_filestat_set_size','path_create_directory','path_link','path_rename','path_symlink','path_unlink_file','path_remove_directory']){
  imports[key]=()=>76
 }
 const write=imports.fd_write
 imports.fd_write=(fd,...rest)=>(fd===1||fd===2)?write(fd,...rest):76
 const {instance}=await WebAssembly.instantiate(wasm,{wasi_snapshot_preview1:imports})
 postMessage({phase:'running'})
 const code=wasi.start(instance)
 put(bytes.decode());put(errorBytes.decode(),true)
 return code
}
async function javascript(src,input){
 const mod=await newQuickJSWASMModuleFromVariant(newVariant(variant,{wasmBinary:await load('quickjs.wasm')}))
 const ctx=mod.newContext()
 ctx.runtime.setMemoryLimit(32<<20)
 ctx.runtime.setMaxStackSize(640<<10)
 const until=performance.now()+2500
 ctx.runtime.setInterruptHandler(()=>performance.now()>until)
 function install(name,fn){
  const h=ctx.newFunction(name,fn)
  ctx.setProp(ctx.global,name,h);h.dispose()
 }
 install('__print',(x)=>{put(ctx.getString(x))})
 install('__error',(x)=>{put(ctx.getString(x),true)})
 const h=ctx.newString(input);ctx.setProp(ctx.global,'__stdin',h);h.dispose()
 function evaluate(src,file){
  const result=ctx.evalCode(src,file)
  if(result.error){
   const e=ctx.dump(result.error);result.error.dispose()
   if(e?.message==='interrupted')throw Error('Đã dừng sau 2,5 giây. Kiểm tra điều kiện kết thúc vòng lặp.')
   throw Error([e.name?e.name+': '+e.message:String(e),e.stack].filter(Boolean).join('\n'))
  }
  result.value.dispose()
 }
 postMessage({phase:'running'})
 try{
  evaluate('('+function(){
   const raw=globalThis.__stdin, stream=raw.split(/\r?\n/)
   let position=0
   const get=()=>position<stream.length?stream[position++]:null
   const write=globalThis.__print, err=globalThis.__error
   function fmt(x){
    if(x!==null && typeof x==='object'){try{return JSON.stringify(x)}catch{}}
    return String(x)
   }
   const print=(...x)=>write(x.map(fmt).join(' ')+'\n')
   globalThis.console={log:print,info:print,debug:print,table:print,dir:print,warn:print,error:(...x)=>err(x.map(fmt).join(' ')+'\n'),assert:(ok,...x)=>{if(!ok)throw Error(x.join(' ')||'Assertion failed')}}
   globalThis.print=print
   globalThis.prompt=(s='')=>{if(s)write(String(s));return get()}
   globalThis.readline=get
   globalThis.process={stdin:{},stdout:{write:s=>write(String(s))},stderr:{write:s=>err(String(s))},argv:['node','main.js']}
   globalThis.require=(name)=>{
    const id=name.replace(/^node:/,'')
    if(id==='fs')return {readFileSync:fd=>{if(fd!==0)throw Error('Chỉ có dữ liệu đầu vào (fd 0).');return raw}}
    if(id==='readline'||id==='readline/promises')return {createInterface:()=>({
     question:(s,cb)=>{const ans=globalThis.prompt(s)??'';if(cb)cb(ans);else return Promise.resolve(ans)},
     close(){}, on:(ev,cb)=>{if(ev==='line'){let line;while((line=get())!=null)cb(line)} if(ev==='close')cb()}
    })}
    throw Error('Thư viện '+name+' không có trong chế độ chạy thử.')
   }
  }.toString()+')()','runtime')
  evaluate(src,'main.js')
  for(let i=0;ctx.runtime.hasPendingJob()&&i<1000;i++){
   const result=ctx.runtime.executePendingJobs(1)
   if(result.error){const e=ctx.dump(result.error);result.error.dispose();throw Error(e?.message||String(e))}
  }
  return 0
 }finally{ctx.dispose()}
}
self.onmessage=async e=>{
 const {lang,code,stdin}=e.data
 try{
  if(typeof code!=='string'||code.length>100000||typeof stdin!=='string'||stdin.length>16000)throw Error('Đoạn mã hoặc dữ liệu quá dài.')
  const start=performance.now()
  const exit=await (lang==='python'?python:javascript)(code,stdin)
  postMessage({phase:'done',stdout,stderr,exit,ms:Math.round(performance.now()-start)})
 }catch(err){
  const message=err?.message||'Chưa chạy được mã.'
  const hint=runtimeHint(lang,message)
  postMessage({phase:'done',stdout,stderr:([stderr,message,hint].filter(Boolean).join('\n\n')).trim().slice(0,25000),exit:1})
 }
}
