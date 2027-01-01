import {webSourceInfo} from './web.js'
import {sourceNumber} from './sources.js'

export function webInterface(React){
 const {createElement:h,useId,useRef}=React
 function Icon({type='globe',size=16}){
   const paths={
    globe:'M21.5 12a9.5 9.5 0 1 1-19 0 9.5 9.5 0 1 1 19 0M2.5 12h19M12 2.5c-5.6 4.9-5.6 14.1 0 19 5.6-4.9 5.6-14.1 0-19',
    arrow:'M6 18 18 6M6.5 6H18v11.5',chevron:'m9 6 6 6-6 6',close:'M6 6l12 12M18 6 6 18',
    search:'M18 10.5a7.5 7.5 0 1 1-15 0 7.5 7.5 0 1 1 15 0M16 16l5 5',
    off:'M2 2l20 20M7 7a14 14 0 0 0-5 3m8-4a14 14 0 0 1 12 4M5 14a10.5 10.5 0 0 1 5-2.5M14 12c2 .3 3.5 1 5 2M8.5 17a5 5 0 0 1 5-1M12 20h.01'
   }
   return <svg aria-hidden="true" width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round"><path d={paths[type]}/></svg>
 }
 // Generate small local site marks. Opening saved answers makes no third-party
 // image requests, even for private searches or when the PC is disconnected.
 function Mark({site}){
  const hue=Array.from(site).reduce((a,c)=>(a*31+c.codePointAt(0))%360,0)
  const char=Array.from(site.replace(/^https?:\/\//,'').trim())[0]?.toUpperCase()
  return <span className="site-mark" aria-hidden="true" style={{'--mark':hue}}>{char||<Icon size={13}/>}</span>
 }
 function list(refs){
  return (refs||[]).flatMap((ref,i)=>{
   const data=webSourceInfo(ref)
   return data?[{...data,number:sourceNumber(ref,i)}]:[]
  })
 }
 function Status({message}){
  if(!message)return null
  if(message.webStatus==='searching')return <div className="web-busy" role="status"><Icon size={18}/><span>Đang tìm kiếm trên web...</span></div>
  const items=list(message.refs)
  if(!items.length){
   if(message.webStatus!=='offline'&&message.webStatus!=='unverified')return null
   return <div className="web-offline" role="status"><Icon type={message.webEmpty?'search':'off'}/><span>{message.webEmpty?'Không tìm thấy nguồn phù hợp — trả lời bằng kiến thức cục bộ':'Đang ngoại tuyến — trả lời bằng kiến thức cục bộ'}</span></div>
  }
  const query=typeof message.webQuery==='string'?message.webQuery.slice(0,180):''
  return <details className="web-done">
    <summary><Icon size={16}/>Đã tìm kiếm trên web<Icon type="chevron" size={14}/></summary>
    <div className="web-trace">
     {query&&<div className="web-query"><Icon type="search" size={15}/><span>{query}</span></div>}
     <div className="web-count">{items[0].host==='news.google.com'?'Google Tin tức':'DuckDuckGo'} · {items.length} kết quả</div>
     {items.map(row=><a key={row.number} href={row.href} rel="noopener noreferrer" target="_blank" title={row.title}><Mark site={row.site}/><span>{row.title}</span><Icon type="arrow" size={14}/></a>)}
    </div>
   </details>
 }
 function Sources({message}){
  const panel=useRef(null),trigger=useRef(null),id=useId()
  const items=list(message.refs)
  if(!items.length)return null
  const sites=[...new Set(items.map(row=>row.site))]
  function show(){
   const el=panel.current
   if(!el||el.open)return
   el.showModal()
   el.querySelector('.web-panel-list').scrollTop=0
   el.querySelector('button').focus({preventScroll:true})
  }
  return <section className="web-sources">
   <button type="button" ref={trigger} className="sources-trigger" aria-haspopup="dialog" aria-controls={id} onClick={show}>
    <span className="web-stack" aria-hidden="true">{sites.slice(0,3).map(site=><Mark key={site} site={site}/>)}</span>Nguồn
   </button>
   <dialog ref={panel} id={id} className="web-panel" aria-labelledby={id+'-label'}
    onKeyDown={e=>{if(e.key==='Escape'||e.ctrlKey||e.metaKey)e.stopPropagation()}}
    onClose={()=>trigger.current?.focus({preventScroll:true})}
    onClick={e=>{if(e.target!==panel.current)return
     const r=panel.current.getBoundingClientRect()
     if(e.clientX<r.left||e.clientX>r.right||e.clientY<r.top||e.clientY>r.bottom)panel.current.close()
    }}>
    <div className="web-panel-heading">
     <h2 id={id+'-label'}>Nguồn <span>{items.length}</span></h2>
     <button type="button" aria-label="Đóng danh sách nguồn" title="Đóng" onClick={()=>panel.current.close()}><Icon type="close" size={20}/></button>
    </div>
    <div className="web-panel-list">
     {items.map(row=><article className="web-row" key={row.number}>
      <a href={row.href} target="_blank" rel="noopener noreferrer" title={row.title}>
       <span className="web-site"><Mark site={row.site}/><span>{row.site}</span><Icon type="arrow"/></span>
       <strong>{row.title}</strong>
       {row.stamp&&<small>{row.stamp}</small>}
       {row.snippet&&<span className="web-excerpt">{row.snippet}</span>}
      </a>
     </article>)}
    </div>
   </dialog>
  </section>
 }
 return {Status,Sources}
}
