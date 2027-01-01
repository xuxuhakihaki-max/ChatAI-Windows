import {widgets} from './widgets.jsx'

export const chatModes=[
 ['general','Trò chuyện','Tự điều chỉnh theo câu hỏi','MessageSquare'],
 ['learn','Gia sư','Gợi ý từng bước để bạn tự giải','GraduationCap'],
 ['code','Lập trình','Viết, giải thích và sửa mã','CodeXml'],
 ['write','Viết lách','Soạn và biên tập theo giọng của bạn','PencilLine'],
 ['analysis','Phân tích','Đối chiếu dữ kiện và giả định','ChartColumn']
]
const lengths=[['short','Ngắn gọn'],['normal','Cân bằng'],['detail','Chi tiết']]
export function responseMode(value={}){
 const role=chatModes.find(([key])=>key===value.role)?.[0]||'general'
 const style=lengths.find(([key])=>key===value.style)?.[0]||'normal'
 return {role,style}
}
export function replySettings(React){
 const {createElement:h}=React
 const {I}=widgets(React)
 return function ReplySettings({mode,open,toggle,choose,busy,temporary}){
   const {role,style}=responseMode(mode)
   const [,label,,icon]=chatModes.find(x=>x[0]===role)
   const length=lengths.find(x=>x[0]===style)[1]
   const info=label+' · '+length
   function keys(event){
     if(busy||event.nativeEvent.isComposing||event.ctrlKey||event.altKey||event.metaKey)return
     const anchor=event.currentTarget
     const trigger=anchor.firstElementChild
     if(event.key==='Escape'&&open){
       event.preventDefault();event.stopPropagation()
       toggle();trigger.focus({preventScroll:true});return
     }
     if(!['ArrowUp','ArrowDown','ArrowLeft','ArrowRight','Home','End'].includes(event.key))return
     if(!open&&!['ArrowDown','ArrowUp'].includes(event.key))return
     event.preventDefault()
     const focus=()=>{
       const buttons=[...anchor.querySelectorAll('.reply-picker button:enabled')]
       if(!buttons.length)return
       const index=buttons.indexOf(event.target)
       const current=buttons.findIndex(b=>b.getAttribute('aria-pressed')==='true')
       let next=index<0?Math.max(0,current):(index+(['ArrowUp','ArrowLeft'].includes(event.key)?-1:1)+buttons.length)%buttons.length
       if(event.key==='Home')next=0
       if(event.key==='End')next=buttons.length-1
       buttons[next].focus({preventScroll:true})
       buttons[next].scrollIntoView({block:'nearest'})
     }
     if(!open){toggle();requestAnimationFrame(focus)}else focus()
   }
   return <div className="anchor reply-mode" onKeyDown={keys} onBlur={e=>{
     if(open&&e.relatedTarget&&!e.currentTarget.contains(e.relatedTarget))toggle()
   }}>
     <button type="button" disabled={busy} className="modeBtn" aria-label={'Cách trả lời · '+info} title={info} aria-expanded={open} aria-controls={open?'choose-mode':undefined} onClick={toggle}>
       <I name={role==='general'?'SlidersHorizontal':icon}/><span>{role==='general'?length:label}</span><I name="ChevronDown" size={15}/>
     </button>
     {open&&<div className="pop up reply-picker" id="choose-mode" role="group" aria-label="Cách trả lời">
       <strong>Chế độ trả lời</strong>
       {chatModes.map(([id,name,tip,ico])=><button key={id} disabled={busy} type="button" aria-pressed={id===role} onClick={()=>choose({...mode,role:id})}>
        <I name={ico}/><span>{name}<small>{tip}</small></span>{id===role&&<I name="Check" size={16}/>}</button>)}
       <strong>Độ dài</strong>
       <div className="reply-length">{lengths.map(([id,name])=><button type="button" key={id} disabled={busy} aria-pressed={style===id} onClick={()=>choose({...mode,style:id})}>{name}</button>)}</div>
       <small>{temporary?'Chỉ áp dụng cho cuộc trò chuyện tạm thời này.':'Dùng cho các câu trả lời sau trên máy này.'}</small>
     </div>}
   </div>
 }
}
