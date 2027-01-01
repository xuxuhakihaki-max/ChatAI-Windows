import {hear} from './voice-audio.js'

const names=['Auto','qwen3:8b','qwen3:14b','qwen2.5-coder:7b','minicpm-v:latest']
let current={Model:'Auto',Epoch:0,Phase:'Tắt'}
let localRun=null,revision=0,stopping=null
const subscribers=new Set()
const notify=()=>{for(const f of subscribers)f({...current,local:!!localRun})}
const active=()=>!!(localRun||current.Busy||current.Armed||current.Enabled)
async function api(path,body={},signal){
 const s=window.ChatAIState
 const r=await fetch('/api/agent/'+path,{method:'POST',cache:'no-store',signal,keepalive:path==='stop',
  headers:{'Content-Type':'application/json','X-ChatAI-Session':s.Session,'X-ChatAI-Model':s.ID},
  body:JSON.stringify(body)})
 if(!r.ok)throw Error((await r.text()).trim().slice(0,160)||'Chưa kết nối được Agent.')
 return r.json()
}
async function sync(path='state',body={},draining=false){
 if(path==='state'&&stopping&&!draining)return stopping
 const id=++revision
 try{
  const state=await api(path,body,AbortSignal.timeout(4800))
  if(state.Epoch<current.Epoch||(id!==revision&&state.Epoch===current.Epoch))return
  current=state
 }catch(e){
  if(id===revision)current={...current,Note:path==='stop'?'Chưa xác nhận dừng. Hãy nhấn Esc trên PC.':e.message}
 }
 notify()
}
// Stop revokes access immediately, but the previous owner may still be
// releasing memory. Keep the next turn behind that bounded cleanup.
async function stopAndDrain(){
 const deadline=Date.now()+9500
 await sync('stop')
 while(current.Busy&&!current.Enabled&&Date.now()<deadline){
  await new Promise(resolve=>setTimeout(resolve,120))
  await sync('state',{},true)
 }
}
export function emergencyStop(){
 localRun?.abort()
 if(!stopping)stopping=stopAndDrain().finally(()=>{stopping=null})
 return stopping
}
export function stopWords(text){
 return /(?:^|[\s.,!?…:;])(?:dừng|thôi|hủy|huỷ|stop)(?=$|[\s.,!?…:;])/iu.test(text.normalize('NFC'))
}
const voiceGuards=new WeakMap()
export function bindVoiceGuard(signal,start){
 voiceGuards.set(signal,start)
 return ()=>voiceGuards.delete(signal)
}
export async function agentRun(text,signal,voiceSignal){
 if(stopping)await stopping
 if(signal.aborted)throw signal.reason
 const op=new AbortController()
 const abort=()=>{if(localRun===op)emergencyStop()}
 let guard
 localRun=op
 signal.addEventListener('abort',abort,{once:true})
 notify()
 try{
  guard=voiceGuards.get(voiceSignal)?.()
  const out=await api('run',{Text:text.normalize('NFC'),Epoch:current.Epoch},op.signal)
  if(op.signal.aborted)return {Handled:true,Text:'Đã yêu cầu dừng Agent.'}
  if(out.Intent==='AGENT_OFF')await sync()
  return out
 }catch(e){
  if(op.signal.aborted)return {Handled:true,Text:'Đã yêu cầu dừng Agent.'}
  throw e
 }finally{
  guard?.abort()
  signal.removeEventListener('abort',abort)
  if(stopping)await stopping
  if(localRun===op)localRun=null
  notify()
  sync()
 }
}

// Voice Mode keeps a separate, cancellable PCM segmenter during planning.
// Only send audio to the existing authenticated Whisper endpoint. Never
// submit a second command while the first one is in progress.
export function watchVoiceStop(control,signal,listen,onError){
 const monitor=new AbortController()
 const stop=()=>monitor.abort()
 signal.addEventListener('abort',stop,{once:true})
 const task=async()=>{
  try{
   while(!monitor.signal.aborted){
    const pcm=await hear(monitor.signal,control,started=>{
     // Interrupt on sustained speech while PC tools are actually enabled.
     // During classification only a recognized stop word may interrupt.
     if(started&&current.Enabled&&!monitor.signal.aborted)emergencyStop()
    },()=>{},false,true)
    if(!pcm)continue
    const out=await listen(pcm,monitor.signal)
    if(out.stopped||stopWords(out.text||'')){
     if(!monitor.signal.aborted)await emergencyStop()
     break
    }
   }
  }catch(e){if(!monitor.signal.aborted)onError(e)}
  finally{signal.removeEventListener('abort',stop)}
 }
 if(!signal.aborted)task()
 return monitor
}

export function agentUI(React){
 const {createElement:h,useState,useEffect,useRef}=React
 function useStatus(){
  const [state,set]=useState(()=>({...current,local:!!localRun}))
  useEffect(()=>{subscribers.add(set);notify();return ()=>subscribers.delete(set)},[])
  return state
 }
 function Stop({show=false}){
  const s=useStatus()
  if(!show&&!s.local&&!s.Busy&&!s.Armed&&!s.Enabled)return null
  return <button type="button" className="ag-stop" aria-label="Dừng Agent" title="Dừng Agent (Esc)" onClick={emergencyStop}><i aria-hidden="true"/>Dừng</button>
 }
 function Panel(){
  const s=useStatus(),box=useRef(null),pending=useRef(false)
  const [open,setOpen]=useState(false)
  const activeNow=s.Busy||s.local||s.Armed||s.Enabled
  const confirm=s.Confirm
  useEffect(()=>{
   current.Epoch=Math.max(current.Epoch,Number(window.ChatAIEpoch)||0)
   let disposed=false,timer
   const poll=async()=>{
    await sync()
    if(!disposed)timer=setTimeout(poll,active()?360:1800)
   }
   poll()
   const key=e=>{
    if(e.key==='Escape'&&active()){
     e.preventDefault();e.stopImmediatePropagation();emergencyStop()
    }
   }
   const leave=()=>{if(localRun)emergencyStop()}
   window.addEventListener('keydown',key,true)
   window.addEventListener('pagehide',leave)
   return ()=>{disposed=true;clearTimeout(timer);window.removeEventListener('keydown',key,true);window.removeEventListener('pagehide',leave)}
  },[])
  useEffect(()=>{
   if(!box.current)return
   if((open||confirm)&&!box.current.open)box.current.showModal()
   if(!open&&!confirm&&box.current.open)box.current.close()
  },[open,confirm?.ID])
  async function setMode(on,model){
   if(pending.current)return
   pending.current=true
   try{await sync('settings',{On:on,Model:model,Epoch:s.Epoch})}finally{pending.current=false}
  }
  async function decide(e,yes){
   if(!e.nativeEvent.isTrusted||pending.current||!confirm)return
   pending.current=true
   try{await sync('confirm',{ID:confirm.ID,Approve:yes})}finally{pending.current=false}
  }
  const phase=s.Waiting?'Chờ xác nhận trên PC':s.Enabled||s.Busy?s.Phase:s.local?'Đang kết nối':s.Armed?'Sẵn sàng':'Tắt'
  return <React.Fragment>
   <button type="button" className={'ag-chip'+(activeNow?' ag-on':'')} onClick={()=>setOpen(true)}
    title={'AI Agent · '+phase} aria-label="AI Agent" aria-haspopup="dialog">
    <i aria-hidden="true"/>Agent{activeNow&&<span>{phase}</span>}
   </button>
   <Stop/>
   <dialog className="ag-panel" ref={box} aria-label={confirm?'Xác nhận thao tác':'AI Agent'} onCancel={e=>{e.preventDefault();if(confirm)emergencyStop();else setOpen(false)}}>
    {confirm?<div className="ag-confirm" key={confirm.ID}>
     <h2>Xác nhận thao tác</h2>
     <p>Yêu cầu của bạn</p><pre>{confirm.Goal}</pre>
     <p>Thao tác trên PC</p><pre dir="auto">{confirm.Detail}</pre>
     {confirm.Preview&&<div className="ag-shot"><img alt="Vị trí bấm trên cửa sổ đích" src={'data:image/jpeg;base64,'+confirm.Preview}/><i style={{left:(confirm.X/100)+'%',top:(confirm.Y/100)+'%'}}/></div>}
     <small>Chỉ cho phép nếu đúng ứng dụng, nội dung và người nhận. Quyền này chỉ dùng một lần, hết hạn sau 90 giây.</small>
     <div className="ag-row"><Stop show/><button type="button" onClick={e=>decide(e,false)}>Từ chối</button>
      <button type="button" className="ag-allow" onClick={e=>decide(e,true)}>Cho phép một lần</button></div>
    </div>:<React.Fragment>
     <div className="ag-row"><h2>AI Agent</h2><Stop/><button type="button" className="ag-close" aria-label="Đóng bảng Agent" onClick={()=>setOpen(false)}>×</button></div>
     <div className="ag-line"><div><strong>Điều khiển PC</strong><div role="status">{phase}</div></div>
      <button className="ag-switch" type="button" role="switch" aria-label="Bật tắt Agent" aria-checked={!!activeNow}
       onClick={()=>activeNow?emergencyStop():setMode(true,s.Model)}><i/></button>
     </div>
     <label className="ag-line">Mô hình Ollama<select disabled={s.Busy||s.local} value={s.Model} onChange={e=>setMode(!!s.Armed,e.target.value)}>
       {names.map(n=><option key={n}>{n}</option>)}</select></label>
     <p>Tự nhận biết yêu cầu mới. Quyền điều khiển hết sau mỗi tác vụ. Ảnh cửa sổ chỉ được xử lý trên PC.</p>
     <small>Auto dùng Qwen3 8B và MiniCPM-V khi cần đọc ảnh. Mở ChatAI trên PC để duyệt từng bước nhạy cảm. Nhấn Esc, bấm Dừng hoặc nói “dừng lại”. Khi Agent điều khiển PC trong Voice Mode, cất tiếng sẽ ngắt tác vụ ngay cả khi Whisper nghe sai.</small>
     {s.Note&&<p role="status" className="ag-note">{s.Note}</p>}
     <h3>Nhật ký gần nhất</h3>
     {s.Log?.length?<ol>{[...s.Log].reverse().map((l,i)=><li key={i} className={l.OK?'':'ag-note'}>
       <b>{l.Step}. {l.Tool} · {l.Target}</b><div>{l.OK?'✓':'!'} {l.Result}</div></li>)}</ol>:<small>Chưa có thao tác nào.</small>}
    </React.Fragment>}
   </dialog>
  </React.Fragment>
 }
 return {Panel,Stop}
}
