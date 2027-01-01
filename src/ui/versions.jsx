import {stripSources} from './sources.js'
import {widgets} from './widgets.jsx'

// The visible path always lives in chat.messages for backwards compatibility.
// Other paths are flat, never recursive. Only the active path is sent to a model.
export const limitVariants=24
function active(chat){
  return {order:chat.order??0,messages:chat.messages,docs:chat.docs||[],ts:chat.ts}
}
export function versionState(chat,revision=false){
  if(!chat)return {}
  const old=chat.variants||[]
  if(!revision)return old.length?{variants:old,order:chat.order}:{}
  if(old.length>=limitVariants)throw Error('FULL')
  const variants=old.concat(active(chat))
  return {variants,order:1+Math.max(...variants.map(x=>x.order))}
}
export function pathChoices(chat){
  const options=new Map()
  if(!chat?.variants?.length)return options
  const paths=[active(chat),...chat.variants].sort((a,b)=>a.order-b.order)
  let shared=paths
  for(let i=0;i<chat.messages.length&&shared.length>1;i++){
    const groups=new Map()
    for(const path of shared){
      const msg=path.messages[i]
      if(!msg||msg.role!==chat.messages[i].role)continue
      if(!groups.has(msg.id))groups.set(msg.id,[])
      groups.get(msg.id).push(path)
    }
    const id=chat.messages[i].id
    if(groups.size>1){
      const list=Array.from(groups.values(),group=>group.reduce((a,b)=>a.ts>b.ts?a:b).order)
      const index=[...groups.keys()].indexOf(id)
      options.set(i,{index,count:list.length,previous:list[index-1],next:list[index+1]})
    }
    shared=groups.get(id)||[]
  }
  return options
}
export function switchVersion(chat,order){
  if(order===undefined||chat.order===order)return chat
  const candidate=chat.variants?.find(x=>x.order===order)
  if(!candidate)return chat
  const variants=chat.variants.filter(x=>x!==candidate).concat(active(chat))
  return {...chat,...candidate,variants,ts:Date.now()}
}
export function visibleBranch(chat,index){
  const {variants,order,...base}=chat
  const messages=chat.messages.slice(0,index+1)
  const question=messages.findLast(m=>m.role==='user')
  const docs=question?.fileIDs??(index===chat.messages.length-1?chat.docs||[]:[])
  return {...base,messages,docs}
}
export function scrubFile(chat,file){
  const strip=path=>({
    ...path,docs:path.docs?.filter(id=>id!==file.id),
    messages:path.messages.map(m=>{
      const linked=m.fileIDs?m.fileIDs.includes(file.id):m.docs?.includes(file.name)
      return {...stripSources(m,file.id),
       ...(linked&&m.role==='user'?{lostFile:true}:{}),
       docs:linked?m.docs?.filter((n,i)=>m.fileIDs?m.fileIDs[i]!==file.id:n!==file.name):m.docs,
       fileIDs:m.fileIDs?.filter(id=>id!==file.id)}
    }),
  })
  return {...strip(chat),variants:chat.variants?.map(strip)}
}
export function revisionFiles(question,reply,files){
  if(!question||question.lostFile)return null
  if(question.fileIDs){
    const result=question.fileIDs.map(id=>files.find(f=>f.id===id))
    return result.every(Boolean)?result:null
  }
  const matched=[]
  for(const name of question.docs||[]){
    if(reply?.refs?.some(r=>r.name===name&&r.url))continue
    const matches=files.filter(x=>x.name===name)
    if(matches.length!==1)return null
    matched.push(matches[0])
  }
  return matched
}
export function versionControls(React){
  const {createElement:h,useRef,useState,useEffect}=React
  const {Tool}=widgets(React)
  function Pager({choice,onSelect,disabled}){
    if(!choice)return null
    const {index,count,previous,next}=choice
    return <div className="history-pager" role="group" aria-label="Các phiên bản">
      <Tool tip="Phiên bản trước" icon="ChevronLeft" disabled={disabled||previous===undefined} onClick={()=>onSelect(previous)}/>
      <span aria-live="polite" aria-label={'Phiên bản '+(index+1)+' trên '+count}>{index+1}/{count}</span>
      <Tool tip="Phiên bản sau" icon="ChevronRight" disabled={disabled||next===undefined} onClick={()=>onSelect(next)}/>
    </div>
  }
  function Question({msg,onSend,disabled,onCopy,onReuse,choice,onSelect,register}){
    const [edit,setEdit]=useState(null)
    const box=useRef(null)
    const editing=edit!==null
    const changed=editing&&edit.trim()!==msg.text
    const blocked=disabled||!changed||!edit?.trim()||edit.length>6000
    function dismiss(){setEdit(null);register(null)}
    function submit(){
      if(blocked)return
      onSend(edit.trim())
    }
    useEffect(()=>{
      if(!editing)return
      const e=box.current
      e?.focus();e?.setSelectionRange(e.value.length,e.value.length)
      return ()=>register(null,msg.id)
    },[editing])
    useEffect(()=>{
      if(!changed)return
      const listener=e=>{e.preventDefault();e.returnValue=''}
      window.addEventListener('beforeunload',listener)
      return ()=>window.removeEventListener('beforeunload',listener)
    },[changed])
    if(editing)return <div className="question-edit">
      <label>Sửa câu hỏi<textarea aria-label="Sửa câu hỏi" value={edit} ref={box} maxLength={6000}
        rows={Math.min(10,Math.max(3,edit.split('\n').length+1,Math.ceil(edit.length/68)))}
        onChange={e=>{setEdit(e.target.value);register({id:msg.id,dirty:e.target.value!==msg.text,cancel:dismiss})}}
        onKeyDown={e=>{if(e.nativeEvent.isComposing||e.repeat||e.keyCode===229)return
          if(e.key==='Escape'){e.preventDefault();e.stopPropagation();dismiss()}
          if(e.key==='Enter'&&(e.ctrlKey||e.metaKey)){e.preventDefault();submit()}
        }}/></label>
      <div className="edit-foot"><small>Bản cũ và các tin nhắn sau đó vẫn xem lại được.</small>
       <button type="button" className="soft" onClick={dismiss}>Hủy</button>
       <button type="button" className="primary" disabled={blocked} onClick={submit}>Gửi bản sửa</button>
      </div>
    </div>
    return <React.Fragment>
      <div className="bubble">{msg.text}</div>
      <div className="useractions">
       <Pager choice={choice} onSelect={onSelect} disabled={disabled}/>
       <Tool tip="Chép câu hỏi" icon="Copy" onClick={onCopy}/>
       <Tool tip="Sửa câu hỏi" icon="Pencil" disabled={disabled} onClick={()=>{
          if(register({id:msg.id,dirty:false,cancel:dismiss})!==false)setEdit(msg.text)
       }}/>
       <Tool tip="Dùng lại câu hỏi" icon="Undo2" disabled={disabled} onClick={onReuse}/>
      </div>
    </React.Fragment>
  }
  return {Pager,Question}
}
