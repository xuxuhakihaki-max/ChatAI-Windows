const {test}=require('node:test')
const assert=require('node:assert/strict')
const audio=import('../../../src/ui/voice-audio.js')
test('command prefilter accepts explicit desktop actions, leaves Auto Web Search alone',async()=>{
 const {couldOpen}=await import('../../../app/plus.js')
 for(const input of ['Mở bài nhạc Bình minh trên YouTube','phát học Python trên youtube','bật học Go YouTube','Mở ứng dụng Visual Studio Code','mở trang chủ NVIDIA','mở abc.com','mở web kiểm tra tốc độ mạng','đóng tab','đóng tab này','tắt tab hiện tại','Tắt Zalo','đóng Chrome'])assert.ok(couldOpen(input),input)
 for(const input of ['Giúp tôi viết code để mở Zalo','thời tiết hôm nay','phát triển phần mềm','Bật thông báo','đóng tab\nmở Chrome','hãy cho biết cách tắt Zalo'])assert.equal(couldOpen(input),false,input)
})
test('long captions preserve prose, omit raw code, citations, URLs and Markdown',async()=>{
 const {captions}=await audio
 const input='Hôm nay trời đẹp. '.repeat(75).trim()
 const code=String.fromCharCode(96).repeat(3)
 const parts=captions(input+' [3] https://example.vn '+code+'python\nsecret'+code)
 assert.ok(parts.length>1&&parts.every(t=>t.length<=210))
 assert.equal(parts.join(' '),input)
 assert.deepEqual(captions('[Ứng dụng](https://example.com) **đã mở**.'),['Ứng dụng đã mở.'])
})
test('barge-in rejects startup transients and clicks but keeps the next onset',async()=>{
 const {segmenter}=await audio
 const s=segmenter(16000,true)
 const sample=x=>s.push(new Float32Array(320).fill(x))
 for(let j=0;j<20;j++)assert.equal(sample(.3).started,false)
 for(let j=0;j<16;j++)assert.equal(sample(.001).started,false)
 assert.equal(sample(.2).started,false)
 for(let j=0;j<10;j++)sample(.001)
 for(let j=0;j<6;j++)assert.equal(sample(.2).started,false)
 assert.ok(sample(.2).started)
 assert.ok(s.frames.length>8)
 let result
 for(let j=0;j<50;j++)result=sample(.001)
 assert.equal(result.done,true)
})
test('local fallback, offline and sensitive replies do not send cloud speech requests',async()=>{
 const {readReply}=await audio
 const spoken=[],shown=[]
 let calls=0
 const original=global.fetch
 const n=Object.getOwnPropertyDescriptor(global,'navigator')
 global.window={ChatAIState:{ID:'mini'},SpeechSynthesisUtterance:class{constructor(text){this.text=text}},
  speechSynthesis:{getVoices:()=>[{lang:'vi-VN',localService:true}],speak(u){spoken.push(u.text);u.onend()},cancel(){}}}
 Object.defineProperty(global,'navigator',{configurable:true,value:{onLine:true}})
 global.fetch=async()=>{calls++;throw Error('offline')}
 const run=parts=>readReply(parts,new AbortController().signal,t=>shown.push(t))
 try{
  assert.ok(await run(['Mở ứng dụng.','Câu tiếp theo.']))
  assert.equal(calls,1)
  assert.ok(await run(['Số tài khoản của bạn','123456789']))
  navigator.onLine=false
  assert.ok(await run(['Không có mạng.']))
  assert.equal(calls,1);assert.deepEqual(shown,spoken);assert.equal(spoken.length,5)
 }finally{
  global.fetch=original;delete global.window
  if(n)Object.defineProperty(global,'navigator',n);else delete global.navigator
 }
})
test('aborting a pending utterance never falls through to local playback',async()=>{
 const {readReply}=await audio
 const original=global.fetch
 const n=Object.getOwnPropertyDescriptor(global,'navigator')
 Object.defineProperty(global,'navigator',{configurable:true,value:{onLine:true}})
 global.window={ChatAIState:{ID:'mini'},get speechSynthesis(){throw Error('stale readout')}}
 const op=new AbortController()
 let cancelled=false
 global.fetch=async(path,opts)=>{
  assert.equal(path,'/api/tts')
  assert.deepEqual(JSON.parse(opts.body),{text:'Đang nói'})
  return new Promise((res,rej)=>opts.signal.addEventListener('abort',()=>{cancelled=true;rej(Error('cancel'))}))
 }
 try{
  const out=readReply(['Đang nói'],op.signal,()=>{})
  op.abort()
  assert.equal(await out,false)
  assert.ok(cancelled)
 }finally{
  global.fetch=original;delete global.window
  if(n)Object.defineProperty(global,'navigator',n);else delete global.navigator
 }
})
