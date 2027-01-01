// Audio is sent only to the local Go process, as signed 16 kHz mono PCM.
export function encodeMic(frames,rate){
 const n=frames.reduce((sum,f)=>sum+f.length,0)
 const data=new Float32Array(n)
 let k=0
 for(const frame of frames){data.set(frame,k);k+=frame.length}
 const ratio=rate/16000,length=Math.min(480000,Math.floor(n/ratio))
 const result=new Uint8Array(2*length),view=new DataView(result.buffer)
 let pos=0
 for(let i=0;i<length;i++){
  const next=Math.min(n,Math.floor((i+1)*ratio))
  let value=0,count=0
  while(pos<next){value+=data[pos++];count++}
  const v=count?value/count:(data[pos]||0)
  view.setInt16(2*i,Math.round(Math.max(-1,Math.min(1,v))*32767),true)
 }
 let str=''
 for(let i=0;i<result.length;i+=8192)str+=String.fromCharCode(...result.subarray(i,i+8192))
 return btoa(str)
}

// Keep a short pre-roll, require several voiced blocks, then wait for a
// pause. Bound retained data and never submit a microphone left in silence.
export function segmenter(rate,barge=false,emergency=false){
 const frames=[]
 let armed=!barge
 let started=false,samples=0,voiced=0,quiet=0,noise=0.002
 return {
  frames,
  push(chunk){
   let sum=0
   for(const x of chunk)sum+=x*x
   const level=Math.sqrt(sum/chunk.length)
   const voicedNow=level>Math.max(barge ? .019:.008,Math.min(.038,noise*2.8))
   // Do not recognize the initial speaker transient as a new utterance.
   if(!armed&&quiet>=.10*rate)armed=true
   samples+=chunk.length
   frames.push(chunk)
   if(!started){
    if(!voicedNow) noise=noise*.94+level*.06
    while(frames.length>Math.ceil(.45*rate/chunk.length))frames.shift()
    voiced=armed&&voicedNow?voiced+chunk.length:Math.max(0,voiced-chunk.length*.65)
    if(voiced>=(emergency ? .16 : barge ? .13:.09)*rate){started=true;samples=frames.length*chunk.length}
   }
   quiet=voicedNow?0:quiet+chunk.length
   return {level,started,done:started&&(quiet>(emergency?.32:.93)*rate||samples>=(emergency?3.5:29)*rate),idle:!started&&samples>(barge?120:20)*rate}
  }
 }
}

// Keep one mic permission and track for a mobile conversation. Audio is
// disconnected and the track is disabled during transcription and inference.
export function mobileMicAvailable(){
 return !!(window.isSecureContext && navigator.mediaDevices?.getUserMedia &&
  (window.AudioContext||window.webkitAudioContext) && window.AudioWorkletNode)
}
export function releaseMobileMic(control){
 const stream=control.stream
 control.stream=null
 if(stream)for(const track of stream.getTracks()){track.onended=null;track.stop()}
}
const modules=new WeakMap()
function loadPCM(context){
 if(!modules.has(context))modules.set(context,context.audioWorklet.addModule('./voice-pcm.js').catch(err=>{modules.delete(context);throw err}))
 return modules.get(context)
}
export function hear(signal,control,onReady,onLevel,barge=false,emergency=false){
 return new Promise((resolve,reject)=>{
  let context,mic,source,node,done=false,deadline,shared=false
  const stopTracks=s=>s?.getTracks().forEach(track=>track.stop())
  function close(){
   done=true;clearTimeout(deadline);control.finish=null
   signal.removeEventListener('abort',cancel)
   if(node){node.port.onmessage=null;node.port.close();node.disconnect()}
   source?.disconnect()
   if(control.mobile&&mic&&control.stream===mic){
    for(const track of mic.getAudioTracks()){track.onended=null;track.enabled=false}
   }else stopTracks(mic)
   if(!shared)context?.close().catch(()=>{})
   onLevel(0)
  }
  function fail(error){if(!done){close();if(control.mobile)releaseMobileMic(control);reject(error)}}
  // A normal end of the barge-in monitor only parks the phone stream.
  // Mute, shutdown, errors and non-continuous turns release it explicitly.
  const cancel=()=>{if(!done){close();reject(new DOMException('Đã dừng','AbortError'))}}
  if(signal.aborted)return cancel()
  signal.addEventListener('abort',cancel,{once:true})
  async function start(){
   const Context=window.AudioContext||window.webkitAudioContext
   if(!navigator.mediaDevices?.getUserMedia||!Context||!window.AudioWorkletNode)
    throw Error('Hãy mở ChatAI bằng Chrome hoặc Edge tại 127.0.0.1.')
   if(window.ChatAIPhone)unlockPhoneSpeaker()
   const reuse=control.stream?.getAudioTracks().some(t=>t.readyState==='live')
   const stream=reuse?control.stream:await navigator.mediaDevices.getUserMedia({audio:{channelCount:1,echoCancellation:true,noiseSuppression:true,autoGainControl:true},video:false})
   if(done){stopTracks(stream);return}
   mic=stream
   if(control.mobile)control.stream=stream
   for(const track of stream.getAudioTracks())track.enabled=true
   for(const track of stream.getTracks())track.onended=()=>fail(Error('Micro đã ngắt. Kiểm tra thiết bị rồi thử lại.'))
   shared=!!(window.ChatAIPhone&&phoneOutput&&phoneOutput.state!=='closed')
   context=shared?phoneOutput:new Context()
   deadline=setTimeout(()=>fail(Error('Chạm Thử lại để bật âm thanh và cấp quyền micro.')),10000)
   const rate=context.sampleRate
   await loadPCM(context)
   if(done)return
   await context.resume()
   if(done)return
   clearTimeout(deadline)
   const audio=segmenter(rate,barge,emergency)
   let started=false,spoken=false
   function finish(){
    if(done)return
    close()
    resolve(started&&audio.frames.length*audio.frames[0].length>=rate*.25?encodeMic(audio.frames,rate):'')
   }
   control.finish=finish
   node=new AudioWorkletNode(context,'chatai-frames')
   node.onprocessorerror=()=>fail(Error('Không đọc được micro. Hãy thử lại.'))
   node.port.onmessage=({data})=>{
    if(done)return
    const info=audio.push(data)
    started=info.started
    onLevel(Math.min(1,info.level*7))
    if(started&&!spoken){spoken=true;onReady(true)}
    if(info.done||(info.idle&&!control.continuous))finish()
   }
   source=context.createMediaStreamSource(mic)
   source.connect(node);node.connect(context.destination)
   const timeout=()=>{if(!done&&control.continuous&&!barge)deadline=setTimeout(timeout,50500);else finish()}
   deadline=setTimeout(timeout,barge?151000:50500)
   onReady(false)
  }
  start().catch(err=>{
   if(window.ChatAIPhone&&['NotAllowedError','SecurityError'].includes(err.name))fail(Error('Điện thoại đang chặn micro. Cho phép micro trong trình duyệt và kiểm tra chứng chỉ HTTPS theo hướng dẫn trên PC.'))
   else if(err.name==='NotAllowedError')fail(Error('Chưa có quyền micro. Cho phép micro trong trình duyệt và Cài đặt Windows.'))
   else if(err.name==='NotFoundError'||err.name==='NotReadableError')fail(Error('Không mở được micro. Kiểm tra thiết bị và ứng dụng đang sử dụng nó.'))
   else fail(err)
  })
 })
}

function cleanReply(value){
 const text=String(value||'').replace(/```[\s\S]*?```/g,' ').replace(/\[([^\]]+)\]\([^)]+\)/g,'$1')
  .replace(/\[\d+(?:[,;]\s*\d+)*\]/g,'').replace(/https?:\/\/\S+|[*#_>~`]/g,' ').replace(/\s+/g,' ').replace(/ +([.,!?…])/g,'$1').trim()
 if(!text)return 'Xem câu trả lời trong đoạn chat.'
 return text
}
export function briefReply(value){
 const text=cleanReply(value)
 if(text.length<=220)return text
 const lead=text.slice(0,217)
 const end=Math.max(lead.lastIndexOf('. '),lead.lastIndexOf('! '),lead.lastIndexOf('? '))
 return end>=65?lead.slice(0,end+1):lead.replace(/\s+\S*$/,'')+'…'
}
export function speakLocal(text,signal){
 const synth=window.speechSynthesis
 const voice=synth?.getVoices().find(v=>v.localService&&/^vi(?:-|_|$)/i.test(v.lang))
 if(!voice||signal.aborted||!window.SpeechSynthesisUtterance)return null
 return new Promise(resolve=>{
  const u=new window.SpeechSynthesisUtterance(text)
  u.voice=voice;u.lang=voice.lang
  let finished=false
  const timeout=setTimeout(()=>cancel(),35000)
  function end(ok){
   if(finished)return
   finished=true;clearTimeout(timeout)
   signal.removeEventListener('abort',cancel)
   u.onend=u.onerror=null
   resolve(ok)
  }
  function cancel(){end(false);synth.cancel()}
  signal.addEventListener('abort',cancel,{once:true})
  u.onend=()=>end(true);u.onerror=()=>end(false)
  try{synth.speak(u)}catch{end(false)}
 })
}


// Read consecutive short captions. Keep full answers, citations and code in chat.
export function captions(value){
 let text=cleanReply(value)
 const parts=[]
 while(text.length>210){
  const lead=text.slice(0,210)
  let end=Math.max(...['. ','! ','? ','… '].map(mark=>lead.lastIndexOf(mark)))
  if(end<55)end=lead.lastIndexOf(' ')
  if(end<1)end=/[\ud800-\udbff]/.test(lead.at(-1))?208:209
  parts.push(text.slice(0,end+1).trim())
  text=text.slice(end+1).trim()
 }
 if(text)parts.push(text)
 return parts
}
function playBlob(blob,signal){
 if(signal.aborted)return false
 return new Promise(resolve=>{
  const player=new Audio()
  const url=URL.createObjectURL(blob)
  let ended=false
  const timer=setTimeout(()=>finish(false),48000)
  function finish(ok){
   if(ended)return
   ended=true
   clearTimeout(timer);signal.removeEventListener('abort',cancel)
   player.onended=player.onerror=null
   player.pause();player.removeAttribute('src');player.load()
   URL.revokeObjectURL(url)
   resolve(ok)
  }
  const cancel=()=>finish(false)
  signal.addEventListener('abort',cancel,{once:true})
  player.onended=()=>finish(true)
  player.onerror=cancel
  player.src=url
  player.play().catch(cancel)
 })
}
async function readOnline(text,signal){
 const req=new AbortController()
 const cancel=()=>req.abort()
 const timer=setTimeout(cancel,8500)
 signal.addEventListener('abort',cancel,{once:true})
 let blob
 try{
  const state=window.ChatAIState
  const result=await fetch('/api/tts',{method:'POST',signal:req.signal,cache:'no-store',
   headers:{'Content-Type':'application/json','X-ChatAI-Session':state.Session||'','X-ChatAI-Model':state.ID},
   body:JSON.stringify({text})})
  if(result.status!==200||!/^audio\/mpeg\b/i.test(result.headers.get('content-type')||''))return false
  blob=await result.blob()
 }finally{
  clearTimeout(timer);signal.removeEventListener('abort',cancel)
 }
 if(blob.size<128||blob.size>2097152)return false
 if(window.ChatAIPhone&&!signal.aborted){
  try{if(await mobilePlayback(blob,signal))return true}catch{}
 }
 return playBlob(blob,signal)
}
export async function readReply(parts,signal,show){
 // Do not split a sensitive string across cloud requests.
 let online=navigator.onLine!==false&&!/(?:@|(?:\d[ .-]?){8}|mật khẩu|password|bearer |số tài khoản|cccd|cmnd|mã otp|api[ _-]?key|private key|secret key|sk-[a-z\d_-]{8})/i.test(parts.join(' '))
 for(const text of parts){
  if(signal.aborted)return false
  show(text)
  if(online){
   try{if(await readOnline(text,signal))continue}catch{}
   online=false
  }
  if(signal.aborted||!await speakLocal(text,signal))return false
 }
 return true
}

// Start a reusable Web Audio context on a trusted gesture. Mobile browsers
// may reject a fresh audio element after a long model/network response.
let phoneOutput
export function unlockPhoneSpeaker(){
 if(!window.ChatAIPhone)return
 try{
  const Context=window.AudioContext||window.webkitAudioContext
  if(!Context)return
  if(!phoneOutput||phoneOutput.state==='closed')phoneOutput=new Context()
  if(phoneOutput.state!=='running')phoneOutput.resume().catch(()=>{})
 }catch{}
}
async function mobilePlayback(blob,signal){
 const ac=phoneOutput
 if(!ac||ac.state!=='running'||signal.aborted)return false
 const buffer=await ac.decodeAudioData(await blob.arrayBuffer())
 if(signal.aborted||ac.state!=='running')return false
 return new Promise(resolve=>{
  const src=ac.createBufferSource()
  src.buffer=buffer;src.connect(ac.destination)
  const timeout=setTimeout(()=>finish(false),Math.min(90000,buffer.duration*1000+4000))
  function finish(ok){
   clearTimeout(timeout);signal.removeEventListener('abort',cancel)
   src.onended=null
   try{src.stop()}catch{}
   src.disconnect();resolve(ok)
  }
  const cancel=()=>finish(false)
  signal.addEventListener('abort',cancel,{once:true})
  src.onended=()=>finish(true)
  try{src.start()}catch{finish(false)}
 })
}
