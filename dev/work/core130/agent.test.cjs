const {test}=require('node:test')
const assert=require('node:assert/strict')
const fs=require('node:fs')
const path=require('node:path')
const esbuild=require('esbuild')
const bundle=import('../../../app/plus.js')
test('the new-turn route transmits only NFC user text + epoch, under the chat session',async()=>{
 const {agentRun}=await bundle
 const old=global.fetch,win=global.window
 try{
  global.window={ChatAIState:{Session:'id',ID:'mini'}}
  let routes=[]
  global.fetch=async(url,opt)=>{
   routes.push(url)
   assert.equal(opt.headers['X-ChatAI-Session'],'id')
   assert.equal(opt.headers['X-ChatAI-Model'],'mini')
   if(url.endsWith('/run')){
    assert.deepEqual(JSON.parse(opt.body),{Text:'Mở Zalo',Epoch:0})
    return Response.json({Quick:true})
   }
   return Response.json({Epoch:0})
  }
  const out=await agentRun('Mở Zalo'.normalize('NFD'),new AbortController().signal)
  assert.ok(out.Quick)
  assert.deepEqual(routes,['/api/agent/run','/api/agent/state'])
 }finally{global.fetch=old;global.window=win}
})
test('Dừng aborts the in-flight planner and sends an independent authenticated request',async()=>{
 const {agentRun,emergencyStop}=await bundle
 const old=global.fetch,win=global.window
 try{
  global.window={ChatAIPhone:true,ChatAIState:{Session:'test',ID:'mini'}}
  let aborted=false,stop=false
  global.fetch=(url,opt)=>{
   if(url.endsWith('/run'))return new Promise((resolve,reject)=>opt.signal.addEventListener('abort',()=>{aborted=true;reject(opt.signal.reason)}))
   if(url.endsWith('/stop')){
    assert.ok(!opt.signal.aborted);assert.equal(opt.keepalive,true)
    assert.equal(opt.headers['X-ChatAI-Session'],'test')
    stop=true
   }
   return Promise.resolve(Response.json({Epoch:1,Busy:false}))
  }
  const job=agentRun('Hãy thao tác',new AbortController().signal)
  const sent=emergencyStop()
  assert.ok(aborted&&stop)
  await sent
  assert.match((await job).Text,/dừng/)
 }finally{global.fetch=old;global.window=win}
})
test('already cancelled UI turn never invokes a tool',async()=>{
 const {agentRun}=await bundle
 const old=global.fetch
 let calls=0
 try{
  global.fetch=()=>{calls++;throw Error('unexpected')}
  await assert.rejects(agentRun('ignored',AbortSignal.abort()),{name:'AbortError'})
  assert.equal(calls,0)
 }finally{global.fetch=old}
})
test('Vietnamese stop phrases, case, Unicode and word boundaries',async()=>{
 const {stopWords}=await bundle
 for(const s of ['Dừng lại!', 'DỪNG', 'Thôi', 'hủy', 'Huỷ', 'Stop.', 'Bạn dừng ngay nhé'])assert.ok(stopWords(s.normalize('NFD')))
 for(const s of ['stopwatch','dùng thử','Hướng dẫn sử dụng','giá hôm nay'])assert.equal(stopWords(s),false)
})
test('Voice Stop segmenter ignores a short transient and completes before normal dictation',async()=>{
 const result=await esbuild.build({entryPoints:[path.resolve(__dirname,'../../../src/ui/voice-audio.js')],bundle:true,format:'cjs',write:false})
 const mod={exports:{}}
 new Function('module','exports',result.outputFiles[0].text)(mod,mod.exports)
 const voice=mod.exports.segmenter(16000,false,true),normal=mod.exports.segmenter(16000)
 const loud=new Float32Array(320).fill(.16),silent=new Float32Array(320)
 assert.equal(voice.push(loud).started,false)
 for(let i=0;i<13;i++){voice.push(loud);normal.push(loud)}
 let guard,baseline
 for(let i=0;i<18;i++){guard=voice.push(silent);baseline=normal.push(silent)}
 assert.ok(guard.done&&!baseline.done)
})
test('replay, editing, sources and file prompts are excluded from the tool path',()=>{
 const app=fs.readFileSync(path.resolve(__dirname,'../../../app/app.js'),'utf8')
 assert.ok(app.includes('window.ChatAIAgent&&U.id==="pc"&&!B&&!img&&!chosen&&!turnFiles.length&&!Ct'))
 assert.equal((app.match(/await Plus\.agentRun\(/g)||[]).length,1)
})
test('voice monitor belongs only to its own turn and is released on completion',async()=>{
 const {agentRun,bindVoiceGuard}=await bundle
 const old=global.fetch,win=global.window
 const speech=new AbortController(),monitor=new AbortController()
 let started=0
 const unbind=bindVoiceGuard(speech.signal,()=>{started++;return monitor})
 try{
  global.window={ChatAIState:{Session:'s',ID:'mini'}}
  global.fetch=async()=>Response.json({Epoch:3})
  await agentRun('xin chào',new AbortController().signal)
  assert.equal(started,0)
  await agentRun('giúp tôi',new AbortController().signal,speech.signal)
  assert.equal(started,1);assert.ok(monitor.signal.aborted)
 }finally{unbind();global.fetch=old;global.window=win}
})

test('quick command forwards only the single-use permit with NFC text',async()=>{
 const {openQuick}=await bundle
 const old=global.fetch,win=global.window
 try{
  global.window={ChatAIState:{Session:'s',ID:'mini'}}
  global.fetch=async(url,opts)=>{
   assert.equal(url,'/api/quick')
   assert.deepEqual(JSON.parse(opts.body),{text:'đóng tab',permit:'single-use'})
   return Response.json({handled:true,text:'Đã đóng.'})
  }
  assert.equal((await openQuick('đóng tab'.normalize('NFD'),undefined,'single-use')).via,'Windows')
 }finally{global.fetch=old;global.window=win}
})

test('Dừng waits for busy cleanup without replaying a previous request',async()=>{
 const {emergencyStop}=await bundle
 const old=global.fetch,win=global.window
 try{
  global.window={ChatAIState:{Session:'s',ID:'mini'}}
  const order=[]
  global.fetch=async url=>{
   order.push(url)
   return Response.json({Epoch:9,Enabled:false,Busy:order.length<3})
  }
  await emergencyStop()
  assert.deepEqual(order,['/api/agent/stop','/api/agent/state','/api/agent/state'])
 }finally{global.fetch=old;global.window=win}
})
