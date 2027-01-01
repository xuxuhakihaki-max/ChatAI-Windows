// Only redraw the live answer. History, search results and composer never need to
// re-render on each generated token. The last chunk is always flushed by the final turn.
export function streamProgress(){
 let value='',timer,render,painted=0
 function flush(){
   timer=undefined
   painted=performance.now()
   render?.(value)
 }
 return {
   reset(){clearTimeout(timer);timer=undefined;value='';painted=0},
   update(text){
     value=text
     if(timer===undefined){
       const delay=value.length>4500?190:95
       timer=setTimeout(flush,Math.max(0,delay-(performance.now()-painted)))
     }
   },
   watch(listener){
     render=listener
     listener(value)
     return ()=>{render=null;clearTimeout(timer);timer=undefined}
   }
 }
}
export function liveAnswer(React,markdown){
 const {createElement:h,useState,useLayoutEffect}=React
 return function LiveAnswer({progress,label,stick,list}){
   const [value,show]=useState('')
   useLayoutEffect(()=>progress.watch(show),[progress])
   useLayoutEffect(()=>{
     if(stick.current&&list.current)list.current.scrollTop=list.current.scrollHeight
   },[value,label])
   if(!value)return <span className="thinking" role="status">{label}<i/><i/><i/></span>
   // Sanitize using the exact same rules as final answers. Avoid rendering
   // unfinished links as clickable controls, and defer syntax highlighting.
   let html
   try{html=markdown(value,true)}catch{}
   return html?<div className="rich live-answer" aria-busy="true" dangerouslySetInnerHTML={{__html:html}}/>:<div className="stream">{value}</div>
 }
}
