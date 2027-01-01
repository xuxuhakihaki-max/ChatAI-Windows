import {agentUI,watchVoiceStop,bindVoiceGuard} from './agent.jsx'
import {recordingInput,phonePCM,setPhoneSound} from './phone.js'
import {hear,readReply,captions,mobileMicAvailable,releaseMobileMic} from './voice-audio.js'

// The desktop server alone decides whether a typed or spoken command is valid.
async function post(path,data,signal){
 const state=window.ChatAIState
 const response=await fetch('/api/'+path,{method:'POST',cache:'no-store',signal,
  headers:{'Content-Type':'application/json','X-ChatAI-Session':state.Session||'','X-ChatAI-Model':state.ID},
  body:JSON.stringify(data)})
 if(!response.ok)throw Error((await response.text()).trim().slice(0,210)||'Không thể kết nối ChatAI trên máy.')
 return response.json()
}
export {mobileMicAvailable}
export async function transcribePhone(file,signal){
 const pcm=file?await phonePCM(file,signal):await hear(signal,{},()=>{},()=>{})
 if(!pcm)throw Error('Chưa nghe rõ. Hãy thử lại.')
 const result=await post('voice/listen',{pcm},signal)
 if(!result.text?.trim())throw Error('Chưa nghe rõ. Hãy thử lại.')
 return result.text
}
export function couldOpen(text){
 text=text.normalize("NFC")
 return text.length<=4096&&!/[\r\n\0]/.test(text)&&/^(?:(?:hãy|hay)\s+)?(?:(?:mở|mo|đóng|dong|tắt|tat)\s+\S|(?:phát|phat|bật|bat)\s+.+\s+you\s*tube[.!?…\s]*$|(?:tìm|tim)(?: kiếm| kiem)?(?: trên| tren)? (?:google|you tube|youtube)[\s:：])/iu.test(text.trim())
}
export async function openQuick(text,signal,permit){
 const data=await post('quick',{text:text.normalize('NFC'),permit},signal)
 return data.handled?{via:'Windows',text:data.text}:null
}
export function voiceUI(React){
 const {createElement:h,useState,useRef,useLayoutEffect}=React
 const Agent=agentUI(React)
 const art={
  sound:'M3 9v6h4l5 4V5L7 9zM15 9a4 4 0 0 1 0 6M18 6a8 8 0 0 1 0 12',
  silent:'M3 9v6h4l5 4V5L7 9zM16 10l5 5m0-5-5 5',
  phone:'M8 2h8a2 2 0 0 1 2 2v16a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2M11 18h2',
  wave:'M3 10v4M7.5 6v12M12 3v18M16.5 7v10M21 9.5v5',
  mic:'M9 5a3 3 0 0 1 6 0v7a3 3 0 0 1-6 0zM5 10v2a7 7 0 0 0 14 0v-2M12 19v3',
  muted:'m3 3 18 18M9 9v3a3 3 0 0 0 4.8 2.4M10 2.8A3 3 0 0 1 15 5v5M5 10v2a7 7 0 0 0 11.7 5.2M19 10v2l-.2 1.6M12 19v3',
  close:'M6 6l12 12M18 6 6 18',
  headset:'M3 14v-2a9 9 0 1 1 18 0v3M3 13h3a1 1 0 0 1 1 1v5a1 1 0 0 1-1 1H5a2 2 0 0 1-2-2zM21 13h-3a1 1 0 0 0-1 1v5a1 1 0 0 0 1 1h1a2 2 0 0 0 2-2z',
  download:'M12 3v12m-5-5 5 5 5-5M4 16v4h16v-4'
 }
 function Icon({name='wave',size=21}){
  return <svg aria-hidden="true" width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth={name==='wave'?2.45:1.85} strokeLinecap="round" strokeLinejoin="round"><path d={art[name]}/></svg>
 }
 function Mode({send,close}){
  const [manual,setManual]=useState(()=>!!window.ChatAIPhone&&!mobileMicAvailable())
  const recorder=useRef(null),recordFile=useRef(null)
  const box=useRef(null),orb=useRef(null),latest=useRef(send)
  latest.current=send
  const [sound,setSound]=useState(()=>{try{return localStorage.getItem('chatai.voice.sound')!=='off'}catch{return true}})
  const s=useRef({live:false,sound,auto:false,muted:false,phase:'start',ready:false,op:null,control:{mobile:!!window.ChatAIPhone}}).current
  const [ui,set]=useState({phase:'start',note:'',said:'',reply:'',auto:false,muted:false,model:'',pct:0})
  const change=data=>{if(s.live){Object.assign(s,data);set(prev=>({...prev,...data}))}}
  function reset(){
   clearTimeout(s.next);clearInterval(s.poll)
   s.op?.abort();s.op=null
   s.reader?.abort();s.monitor?.abort()
   s.reader=null;s.monitor=null;s.arm=null
  }
  function shutdown(){
   if(!s.live)return
   s.live=false;reset();releaseMobileMic(s.control)
   if(box.current?.open)box.current.close()
  }
  function dismiss(){shutdown();close()}
  function begin(){
   reset()
   s.op=new AbortController()
   return s.op.signal
  }
  function fail(err,signal){
   if(signal.aborted||!s.live)return
   releaseMobileMic(s.control);s.control.continuous=false
   change({phase:'error',note:err.message||'Chưa thể sử dụng micro.',auto:false})
  }
  async function configure(model){
   const signal=begin()
   change({phase:model?'install':'start',note:'',pct:0})
   try{
    if(model)s.poll=setInterval(async()=>{
     try{
      const status=await post('voice/status',{},signal)
      if(!signal.aborted&&s.phase==='install')change({pct:status.percent})
     }catch{}
    },900)
    const data=await post('voice/'+(model?'install':'status'),{model},signal)
    if(signal.aborted)return
    clearInterval(s.poll)
    if(!data.model){change({phase:'setup',ready:false});return}
    change({ready:true,model:data.model.includes('small')?'Small':data.model.includes('base')?'Base':'Tiny'})
    listen()
   }catch(err){if(!signal.aborted)clearInterval(s.poll);fail(err,signal)}
  }
  async function recorded(event){
   const file=event.target.files?.[0]
   event.target.value=''
   if(!file||!s.live||!s.ready)return
   const signal=begin()
   change({phase:'think',note:'Đang đọc bản ghi trên điện thoại…',said:'',reply:''})
   try{
    const pcm=await phonePCM(file,signal)
    if(!signal.aborted)await submit(pcm,signal)
   }catch(err){fail(err,signal)}
  }
  function pickRecording(fromFile=false){
   reset()
   change({phase:'record',note:'',muted:false})
   const input=fromFile===true?recordFile.current:recorder.current
   input?.click()
  }
  async function listen(){
   if(!s.live||!s.ready||s.muted)return
   if(manual){change({phase:'record',note:''});return}
   if(document.hidden){change({phase:'paused',muted:true,auto:false});return}
   const signal=begin()
   s.control.continuous=!!window.ChatAIPhone&&s.auto
   change({phase:'permission',note:'',voiced:false})
   try{
    const pcm=await hear(signal,s.control,voiced=>{
     if(!signal.aborted)change({phase:'listen',voiced,...(voiced?{said:'',reply:''}:{})})
    },level=>orb.current?.style.setProperty('--energy',level.toFixed(3)))
    if(signal.aborted)return
    await submit(pcm,signal)
   }catch(err){fail(err,signal)}
  }
  async function submit(pcm,signal){
    if(!pcm){releaseMobileMic(s.control);change({phase:'idle',note:'Chưa nghe rõ. Chạm vào quả cầu để thử lại.',auto:false});return}
    change({phase:'think',note:'Đang nhận giọng nói trên máy…'})
    const {text,stopped}=await post('voice/listen',{pcm},signal)
    if(signal.aborted)return
    if(!text?.trim()){releaseMobileMic(s.control);change({phase:'idle',note:'Chưa nghe rõ. Chạm vào quả cầu để thử lại.',auto:false});return}
    change({phase:'think',note:'',said:text,reply:''})
    let result
    if(stopped)result='Đã dừng Agent.'
    else{
     const unbind=window.ChatAIAgent&&!manual?bindVoiceGuard(signal,()=>{
      if(s.muted||signal.aborted)return
      const monitor=watchVoiceStop(s.control,signal,(pcm,stopSignal)=>post('voice/listen',{pcm,watch:true},stopSignal),
       ()=>change({note:'Hãy bấm Dừng hoặc Esc nếu micro không hoạt động.'}))
      s.monitor=monitor
      return monitor
     }):null
     try{result=await latest.current(text,signal)}
     finally{unbind?.();if(!signal.aborted){s.monitor?.abort();s.monitor=null}}
    }
    if(signal.aborted)return
    if(!result)throw Error('Chưa gửi được. Đóng chế độ giọng nói và kiểm tra đoạn chat.')
    const parts=captions(result)
    if(!s.sound){finishReply(parts[0],true);return}
    const reader=s.reader=new AbortController()
    change({phase:'speak',reply:parts[0],note:''})
    // Capture a new sentence without restarting the mic or losing its lead-in.
    let interrupted=false
    s.arm=()=>{
     if(manual||signal.aborted||reader.signal.aborted||s.muted||document.hidden)return
     s.monitor?.abort()
     const monitor=s.monitor=new AbortController()
     const capture=hear(monitor.signal,s.control,started=>{
      if(!started||signal.aborted||monitor.signal.aborted||s.muted)return
      interrupted=true
      s.monitor=null
      reader.abort()
      change({phase:'listen',voiced:true,said:'',reply:'',note:''})
     },level=>{if(interrupted)orb.current?.style.setProperty('--energy',level.toFixed(3))},true)
     signal.addEventListener('abort',()=>monitor.abort(),{once:true})
     capture.then(pcm=>{
      if(!signal.aborted&&interrupted&&!monitor.signal.aborted){
       const next=begin()
       return submit(pcm,next).catch(err=>fail(err,next))
      }
     }).catch(err=>{if(interrupted)fail(err,signal)})
    }
    s.arm()
    let ok=false
    try{
     ok=await readReply(parts,reader.signal,reply=>change({reply}))
    }catch{}
    if(signal.aborted||interrupted)return
    s.monitor?.abort()
    s.monitor=null;s.reader=null;s.arm=null
    finishReply(s.reply,ok||!s.sound)
  }
  function finishReply(reply,ok){
    if(!s.auto||s.muted)releaseMobileMic(s.control)
    change({phase:s.muted?'paused':'done',reply,note:ok?'':'Chưa có giọng đọc tiếng Việt khả dụng. Xem phụ đề bên trên.'})
    if(s.auto&&!s.muted)s.next=setTimeout(()=>{if(s.auto&&!s.muted)listen()},ok?520:Math.min(7000,1800+reply.length*29))
  }
  function toggleSound(){
   s.sound=!s.sound;setSound(s.sound)
   setPhoneSound(s.sound)
   if(!s.sound){if(s.phase!=='think')s.monitor?.abort();s.reader?.abort();if(['speak','done'].includes(s.phase))change({note:''})}
  }
  function toggleMic(){
   const muted=!s.muted
   change({muted})
   if(muted){s.monitor?.abort();releaseMobileMic(s.control)}
   else if(s.phase==='speak')s.arm?.()
   if(['think','speak'].includes(s.phase))return
   if(muted){reset();change({phase:'paused',note:''})}
   else listen()
  }
  function toggleAuto(){
   const auto=!s.auto
   change({auto});s.control.continuous=auto&&!!window.ChatAIPhone
   if(!auto&&s.phase==='done')releaseMobileMic(s.control)
   if(auto&&!s.muted&&['idle','done'].includes(s.phase))listen()
   if(!auto)clearTimeout(s.next)
  }
  function action(){
   if(manual&&s.phase!=='error'){pickRecording();return}
   if(s.phase==='listen')s.control.finish?.()
   else if(s.phase==='speak'){if(s.muted)change({muted:false});listen()}
   else if(s.phase==='paused')toggleMic()
   else if(s.phase==='error')configure()
   else if(s.phase==='idle'||s.phase==='done')listen()
  }
  useLayoutEffect(()=>{
   s.live=true
   box.current.showModal()
   window.speechSynthesis?.getVoices()
   configure()
   const hide=()=>{if(manual)return;if(document.hidden&&s.live&&s.ready&&!s.muted){
     if(s.phase==='speak'||(s.phase==='think'&&s.said)){s.monitor?.abort();releaseMobileMic(s.control);change({auto:false,muted:true});return}
     if(s.phase==='think'){reset();releaseMobileMic(s.control);change({auto:false,muted:true,phase:'paused',note:''});return}
     toggleMic()
   }}
   document.addEventListener('visibilitychange',hide)
   const exit=()=>shutdown()
   window.addEventListener('pagehide',exit)
   return ()=>{document.removeEventListener('visibilitychange',hide);window.removeEventListener('pagehide',exit);shutdown()}
  },[])
  const phase=ui.phase
  const title={record:'Gửi lời nói đến PC',start:'Đang chuẩn bị',setup:'Nhận giọng nói tiếng Việt',install:'Đang tải Whisper',permission:'Đang mở micro',listen:'Đang nghe',think:'Đang xử lý',speak:'Đang phản hồi',done:'Đã trả lời',paused:'Đã tắt micro',error:'Chưa thể tiếp tục',idle:'Tạm dừng'}[phase]
  const enable=ui.ready&&!['install','setup','start','error'].includes(phase)
  const prompt={record:'Trình duyệt chưa cho dùng mic trực tiếp. Kiểm tra HTTPS và quyền micro hoặc chọn bản ghi tối đa 30 giây.',speak:manual?'Chạm để dừng đọc và nói tiếp':ui.muted?'Chạm để bật micro và nói tiếp':'Nói tiếp hoặc chạm vào quả cầu để ngắt lời',listen:ui.voiced?'Ngừng nói để gửi hoặc chạm vào quả cầu':'Nói một câu để bắt đầu',permission:'Cho phép sử dụng micro khi trình duyệt hỏi.',done:manual?'Ghi âm để nói tiếp hoặc chọn một tệp âm thanh':ui.auto?'Sắp nghe tiếp…':'Chạm vào quả cầu để nói tiếp',paused:'Bật micro để tiếp tục',error:'Chạm vào quả cầu để thử lại'}[phase]
  const soundName=sound?'Tắt tiếng phản hồi':'Bật tiếng phản hồi'
  const micName=ui.muted?'Bật micro':'Tắt micro'
  return <dialog ref={box} className="voice-window" data-phase={phase} aria-label="Chế độ giọng nói"
   onCancel={e=>{e.preventDefault();dismiss()}} onKeyDown={e=>e.stopPropagation()}>
   <div className="vm-shell">
    <header className="vm-head">
     <div><Icon size={20}/>ChatAI<span>Giọng nói</span></div>
     {window.ChatAIAgent&&<Agent.Stop/>}
     <button type="button" className="vm-close" aria-label="Đóng chế độ giọng nói" title="Đóng (Esc)" onClick={dismiss}><Icon name="close" size={23}/></button>
    </header>
    {manual&&<input hidden type="file" accept="audio/*,.m4a,.mp3,.wav" ref={recordFile} onChange={recorded} aria-label="Chọn tệp ghi âm"/>}
    {manual&&<input hidden type="file" ref={recorder} {...recordingInput()} onChange={recorded} aria-label="Bản ghi cho Voice Mode"/>}
    <div className="vm-stage">
     <button className="vm-orb" ref={orb} aria-label={phase==='listen'?'Gửi đoạn vừa nói':phase==='error'?'Thử lại':'Nói tiếp'} type="button" disabled={!['record','listen','idle','paused','done','error','speak'].includes(phase)} onClick={action}>
      <span className="vm-visual"><span className="vm-core"><i/><i/><i/></span></span>
     </button>
     <div className="vm-copy" aria-live="polite">
      <h2>{title}</h2>
      {phase==='setup'&&<p>{window.ChatAIPhone?'Hãy mở Voice Mode trên PC để tải Whisper trước, rồi thử lại.':'Tải Whisper một lần để dùng ngoại tuyến. Âm thanh được xử lý ngay trên máy.'}</p>}
      {phase==='install'&&<div className="vm-progress"><progress value={ui.pct} max="100"/><span>{ui.pct}%</span></div>}
      {ui.said&&<p className="vm-said">{ui.said}</p>}
      {ui.reply&&<p className="vm-reply">{ui.reply}</p>}
      {(ui.note||prompt)&&<p className="vm-hint">{ui.note||prompt}</p>}
     </div>
    </div>
    <footer className="vm-footer">
     {phase==='setup'&&window.ChatAIPhone?<button type="button" className="vm-primary" onClick={()=>configure()}>Kiểm tra lại</button>:phase==='setup'?<div className="vm-buttons vm-setup">
      <button type="button" className="vm-primary" onClick={()=>configure('small')}><Icon name="download" size={18}/>Tải Small · 190 MB</button>
      <button type="button" onClick={()=>configure('base')}>Tải Base · 60 MB</button>
     </div>:phase==='install'?<button type="button" onClick={()=>{reset();change({phase:'setup'})}}>Dừng tải</button>:
      phase==='error'?<div className="vm-buttons"><button type="button" className="vm-primary" onClick={action}>Thử lại</button>{window.ChatAIPhone&&s.ready&&!manual&&<button type="button" className="vm-upload-option" onClick={()=>{reset();setManual(true);change({phase:'record',note:'',muted:false})}}>Dùng bản ghi</button>}</div>:
      <div className="vm-buttons">
       {manual&&<button type="button" className="vm-from-file" disabled={!enable||phase==='think'} onClick={()=>pickRecording(true)}>Chọn tệp</button>}
       {manual?<button className="vm-primary vm-record"  type="button" disabled={!enable||phase==='think'} onClick={()=>pickRecording()}><Icon name="mic"/>Ghi âm</button>:<button aria-label={micName} title={micName} type="button" className={'vm-mic'+(ui.muted?' off':'')} disabled={!enable} onClick={toggleMic}><Icon name={ui.muted?'muted':'mic'} size={23}/></button>}
       <button type="button" aria-label={soundName} title={soundName} aria-pressed={sound} className={'vm-sound'+(sound?'':' off')} onClick={toggleSound}><Icon name={sound?'sound':'silent'} size={23}/></button>
       {!manual&&<button type="button" className="vm-auto" aria-pressed={ui.auto} disabled={!enable} onClick={toggleAuto}><Icon name="headset" size={20}/>Rảnh tay<span/></button>}
      </div>}
     <small>{ui.model?'Whisper '+ui.model+(window.ChatAIPhone?' trên PC · ':' trên máy · ')+(sound?'Gửi phụ đề cho Microsoft để đọc khi có mạng':'Đã tắt giọng đọc'):phase==='install'?'Có thể tiếp tục tải sau':'Whisper · Tiếng Việt'}</small>
    </footer>
   </div>
  </dialog>
 }
 return {Mode,Icon}
}

