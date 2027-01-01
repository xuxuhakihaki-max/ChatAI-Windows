import {tableOperation} from './tables.js'
// Run the expensive part off the UI thread. Each job owns its worker, including in
// temporary chats. No local data or search terms survive completion or cancellation.
function job(payload,signal){
  return new Promise((resolve,reject)=>{
    signal.throwIfAborted()
    const worker=new Worker(new URL('./documents-worker.js',import.meta.url),{type:'module'})
    const finish=(fn,ret)=>{
      clearTimeout(timeout)
      signal.removeEventListener('abort',abort)
      worker.terminate()
      fn(ret)
    }
    const abort=()=>finish(reject,signal.reason)
    const timeout=setTimeout(()=>finish(reject,Error('Đọc tài liệu quá lâu. Thử chia tệp thành các phần nhỏ hơn.')),45000)
    signal.addEventListener('abort',abort,{once:true})
    worker.onerror=()=>finish(reject,Error('Không mở được bộ đọc. Hãy giải nén đủ thư mục app và tải lại trang.'))
    worker.onmessage=({data})=>data.error?finish(reject,Error(data.error)):finish(resolve,data.result)
    try{worker.postMessage(payload)}catch(err){finish(reject,err)}
  })
}
export const readDocument=(file,kind,signal)=>job({file,kind},signal)
export function searchDocuments(question,files,history,limit,signal){
  if(!files.length)return []
  const previous=history.findLast(m=>m.role==='user')
  return job({kind:'search',question,files,limit,previous:previous?.text||''},signal)
}

export function tryTable(question,files,signal){
  const task=tableOperation(question,files)
  if(!task)return null
  if(files.length!==1)return {via:'Bảng dữ liệu',text:'Hãy đính kèm riêng một tệp CSV hoặc TSV để tính trên toàn bộ bảng. Bạn đang chọn '+files.length+' tệp.'}
  return job({file:files[0],kind:'table',task},signal)
}
