const $=id=>document.getElementById(id)
const choices={
 nova:["Đọc ảnh, giải toán và lập trình","M12 2l3.2 6.8 7.3 1-5.3 5.2 1.3 7.1L12 18.7 5.5 22l1.3-7.1-5.3-5.2 7.3-1z"],
 pro:['Đọc ảnh, viết mã và phân tích','M3 5h18v14H3z M3 15l5-5 6 6 3-3 4 4 M16 9a1 1 0 1 0 .01 0'],
 vision:['Xem ảnh, hỏi đáp nhanh','M2 12Q12 -3 22 12Q12 27 2 12Z M16 12a4 4 0 1 1-8 0 4 4 0 1 1 8 0'],
 four:['Học tập và viết văn bản','M5 3h10l4 4v14H5z M14 3v5h5 M9 12h6 M9 16h6'],
 mini:['Thử nhanh trên máy yếu','M14 2 4 14h7l-1 8 10-12h-7z']
}
let selected='pro', cpu=false, action='',prev='',interval,started=false,busy=false,first=true,closed=false
const fmt=b=>b>1e9?(b/1e9).toFixed(2).replace('.',',')+' GB':Math.ceil(b/1e6)+' MB'
const msg=(s,err=false)=>{$('message').textContent=s;$('message').className=err?'error':''}
let current=null, poll=null, launchRequest=0
function saved(key){try{return localStorage.getItem(key)}catch{return null}}
async function api(path,body,controller=new AbortController()){
 const headers={'Content-Type':'application/json'}
 if(path==='stop'&&current?.state.Session)headers['X-ChatAI-Session']=current.state.Session
 const timer=setTimeout(()=>controller.abort(),path==='status'?10000:30000)
 try{
  const r=await fetch('/api/'+path,{signal:controller.signal,...(body?{method:'POST',headers,body:JSON.stringify(body)}:{})})
  if(!r.ok)throw Error(r.status===409?'Trạng thái vừa thay đổi ở thẻ khác. Hãy kiểm tra lại trước khi tiếp tục.':(await r.text()).slice(0,200))
  return await r.json()
 }catch(error){
  if(controller.signal.aborted)throw Error('Máy chủ chưa phản hồi. Hãy kiểm tra trạng thái rồi thử lại.')
  throw error
 }finally{clearTimeout(timer)}
}
function render({state:s,models:ms,check}){
 current={state:s,models:ms,check}
 const checking=machineCheck.sync(s,ms,check)
 const running=s.Phase==='ready', loading=s.Phase==='loading',locked=running||loading||checking
 if(first){selected=ms.find(m=>m.id===saved('pc-last'))?.id||ms.find(m=>m.Ready)?.id||'pro';cpu=saved('cpu-only')==='1';first=false}
 if(running||loading)selected=s.ID
 if(started&&(!locked||started!==s.Session))started=false
 if(running&&started){location.replace('/chatai.html');return}
 const m=ms.find(m=>m.id===selected)
 const tag=[selected,s.Phase,checking,cpu,ms.map(x=>x.Ready).join()].join('|')
 if(tag!==prev){
  prev=tag
  $('models').replaceChildren(...ms.map(item=>{
   const b=document.createElement('button'),[desc,path]=choices[item.id]
   b.className='model';b.disabled=checking||(locked&&selected!==item.id);b.setAttribute('aria-pressed',selected===item.id)
   b.innerHTML='<span class="ico"><svg viewBox="0 0 24 24"><path d="'+path+'"/></svg></span><span class="meta"><b>'+item.name+(item.id==='pro'?'<i>Đề xuất</i>':'')+'</b><small>'+desc+'</small></span><span class="size '+(item.Ready?'ready':'')+'">'+(item.Ready?'Đã tải':fmt(item.Total))+'</span>'
   b.title=item.model;b.onclick=()=>{if(!busy&&!locked&&current){selected=item.id;render({...current,check:machineCheck.last()});$('models').querySelector('[aria-pressed=true]').focus()}}
   return b
  }))
 }
 $('title').textContent=running?'ChatAI đã sẵn sàng':loading?'Đang chuẩn bị '+m.name:'Chọn mô hình'
 $('intro').textContent=running?m.model+' · '+s.Device:loading?'Giữ cửa sổ này mở cho đến khi hoàn tất.':'Chỉ tải một lần cho mỗi mô hình từ Hugging Face.'
 $('auto').setAttribute('aria-pressed',!cpu);$('cpu').setAttribute('aria-pressed',cpu)
 $('pref').hidden=locked
 $('back').hidden=!running
 $('progress').hidden=!loading;$('progress').value=s.P
 $('back').disabled=busy
 $('go').disabled=busy
 $('go').textContent=running?'Tiếp tục trò chuyện':loading?'Dừng tác vụ':m.Ready?'Mở '+m.name:m.Have>0&&m.Have<m.Total?'Tải tiếp · Còn '+fmt(m.Total-m.Have):m.Have===m.Total?'Kiểm tra và mở':'Tải và mở · '+fmt(m.Total)
 action=running?'chat':loading?'stop':'start'
 if(checking){
    started=false;action='check'
    $('title').textContent='Đang kiểm tra máy'
    $('intro').textContent='Mô hình sẽ tự dừng khi đo xong.'
    $('go').textContent='Xem tiến độ'
    msg(check.Message)
    return
 }
 const issue=s.Phase==='error'&&s.ID===selected
 msg(locked||issue?s.Note:cpu?'Mô hình sẽ chạy bằng CPU.':'Ưu tiên GPU, tự chuyển sang CPU khi cần.',issue)
 if(issue)started=false
}
// One outstanding status request. A slow response must not be discarded
// just because the periodic timer fired again before it arrived.
async function update(){
 if(closed||busy||poll||machineCheck.pending())return
 const controller=new AbortController()
 poll=controller
 try{
  const status=await api('status',null,controller)
  if(poll===controller&&!closed&&!busy&&!machineCheck.pending())render(status)
 }catch{
  if(poll===controller&&!closed){
   current=null
   machineCheck.disconnected()
   msg('Mất kết nối. Đang thử lại. Nếu đã thoát, hãy mở lại ChatAI.exe.',true)
   $('go').disabled=true
   $('back').disabled=true
  }
 }finally{if(poll===controller)poll=null}
}
async function perform(kind){
 if(busy||closed||machineCheck.pending()||!kind)return
 if(kind==='check'){machineCheck.open();return}
 if(kind==='chat'){location.href='/chatai.html';return}
 busy=true
 poll?.abort();poll=null
 for(const id of ['go','back','check-open','exit','cpu','auto'])$(id).disabled=true
 const ticket=++launchRequest
 let issue=''
 try{
  if(kind==='start'){
   try{localStorage.setItem('pc-last',selected);localStorage.setItem('cpu-only',cpu?'1':'0')}catch{}
  }
  started=false
  const result=await api(kind,{ID:selected,CPU:cpu})
  started=kind==='start'&&result?.Session
  if(kind==='exit'){
   closed=true;clearInterval(interval);$('exit').hidden=true;$('title').textContent='Đã tắt ChatAI';$('intro').textContent='Bạn có thể đóng thẻ này. Mở lại ChatAI.exe khi muốn trò chuyện tiếp.'
   for(const id of ['models','go','back','pref','progress','message','help','check-open'])$(id).hidden=true
  }
 }catch(e){issue='Chưa thể thực hiện. '+e.message}
 finally{
  busy=false
  for(const id of ['exit','auto','cpu'])$(id).disabled=false
  await update()
  if(issue&&ticket===launchRequest&&!closed)msg(issue,true)
 }
}
function selectCPU(value){
 if(busy||!current||closed||machineCheck.pending()||machineCheck.running())return
 cpu=value
 render({...current,check:machineCheck.last()})
}
$('auto').onclick=()=>selectCPU(false);$('cpu').onclick=()=>selectCPU(true)
$('go').onclick=()=>perform(action);$('back').onclick=()=>perform('stop')
$('exit').onclick=()=>{if(!machineCheck.running()||confirm('Dừng lượt kiểm tra và thoát ChatAI?'))perform('exit')};$('help').onclick=()=>document.querySelector('dialog').showModal()
update();interval=setInterval(update,850)
