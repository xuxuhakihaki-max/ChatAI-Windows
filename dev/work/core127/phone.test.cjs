const {test}=require('node:test')
const assert=require('node:assert/strict')
const api=import('../../../src/ui/phone.js')

test('private HTTP generates compatible IDs without randomUUID',async()=>{
 const {localUUID}=await api
 const ids=new Set(Array.from({length:250},()=>localUUID()))
 assert.equal(ids.size,250)
 for(const id of ids)assert.match(id,/^[\da-f]{8}-[\da-f]{4}-4[\da-f]{3}-[89ab][\da-f]{3}-[\da-f]{12}$/)
})
test('phone recordings reject absent, empty and oversized files before opening an audio context',async()=>{
 const {phonePCM}=await api
 for(const f of [null,{size:0},{size:12*1024*1024+1}]){
  await assert.rejects(phonePCM(f,new AbortController().signal),/30 giây/)
 }
})
test('audio file is converted to mono PCM on the browser and closes the decoder after errors or cancel',async()=>{
 const {phonePCM}=await api
 const old=global.window
 let closed=0,seconds=1
 global.window={AudioContext:class{
  async decodeAudioData(){
   return {duration:seconds,sampleRate:48000,getChannelData:c=>{assert.equal(c,0);return new Float32Array(48000).fill(.12)}}
  }
  async close(){closed++}
 }}
 try{
  const signal=new AbortController()
  const file={size:5000,arrayBuffer:async()=>new ArrayBuffer(5000)}
  assert.equal(Buffer.from(await phonePCM(file,signal.signal),'base64').length,32000)
  seconds=31;await assert.rejects(phonePCM(file,signal.signal),/30 giây/)
  signal.abort();await assert.rejects(phonePCM(file,signal.signal),{name:'AbortError'})
  assert.equal(closed,3)
 }finally{global.window=old}
})
test('phone sound preference survives reopening and does not opt in again after muting',async()=>{
 const {phoneSound,setPhoneSound}=await api
 const storage=new Map(),events=[]
 const oldWindow=global.window,oldStorage=global.localStorage
 global.window={dispatchEvent:e=>events.push(e.detail)}
 global.localStorage={getItem:k=>storage.get(k),setItem:(k,v)=>storage.set(k,v)}
 try{
  assert.equal(phoneSound(),true)
  setPhoneSound(false);assert.equal(phoneSound(),false)
  setPhoneSound(true);assert.equal(phoneSound(),true)
  assert.deepEqual(events,[false,true])
 }finally{global.window=oldWindow;global.localStorage=oldStorage}
})
test('direct mobile commands keep their original text and are posted only to the PC quick endpoint',async()=>{
 const {couldOpen,openQuick}=await import('../../../app/plus.js')
 const oldWindow=global.window,oldFetch=global.fetch
 global.window={ChatAIPhone:true,ChatAIState:{Session:'fixture',ID:'mini'}}
 const commands=['mở YouTube phát bài Bình minh','mở Zalo','đóng tab','tắt Chrome']
 const sent=[]
 global.fetch=async(path,opts)=>{
  assert.equal(path,'/api/quick');assert.equal(opts.method,'POST')
  assert.equal(opts.headers['X-ChatAI-Session'],'fixture')
  sent.push(JSON.parse(opts.body))
  return {ok:true,json:async()=>({handled:true,text:'Đã gửi lệnh.'})}
 }
 try{
  for(const c of commands){assert.ok(couldOpen(c));assert.equal((await openQuick(c)).via,'Windows')}
  assert.deepEqual(sent,commands.map(text=>({text})))
 }finally{global.window=oldWindow;global.fetch=oldFetch}
})
