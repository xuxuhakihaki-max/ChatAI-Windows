const $=id=>document.getElementById(id)
const choices={
 pro:['Đọc ảnh, viết mã và phân tích','M3 5h18v14H3z M3 15l5-5 6 6 3-3 4 4 M16 9a1 1 0 1 0 .01 0'],
 vision:['Xem ảnh, hỏi đáp nhanh','M2 12Q12 -3 22 12Q12 27 2 12Z M16 12a4 4 0 1 1-8 0 4 4 0 1 1 8 0'],
 four:['Học tập và viết văn bản','M5 3h10l4 4v14H5z M14 3v5h5 M9 12h6 M9 16h6'],
 mini:['Thử nhanh trên máy yếu','M14 2 4 14h7l-1 8 10-12h-7z']
}
let selected='pro', cpu=false, action='',prev='',interval,started=false,busy=false,first=true,closed=false
const fmt=b=>b>1e9?(b/1e9).toFixed(2).replace('.',',')+' GB':Math.ceil(b/1e6)+' MB'
const msg=(s,err=false)=>{$('message').textContent=s;$('message').className=err?'error':''}
async function api(path,body){
 const r=await fetch('/api/'+path,body?{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)}:{})
 if(!r.ok)throw Error(await r.text())
 return r.json()
}
function render({state:s,models:ms}){
 const running=s.Phase==='ready', loading=s.Phase==='loading',locked=running||loading
 if(first){selected=ms.find(m=>m.id===localStorage.getItem('pc-last'))?.id||ms.find(m=>m.Ready)?.id||'pro';cpu=localStorage.getItem('cpu-only')==='1';first=false}
 if(locked)selected=s.ID
 if(running&&started){location.replace('/chatai.html');return}
 const m=ms.find(m=>m.id===selected)
 const tag=[selected,s.Phase,cpu,ms.map(x=>x.Ready).join()].join('|')
 if(tag!==prev){
  prev=tag
  $('models').replaceChildren(...ms.map(item=>{
   const b=document.createElement('button'),[desc,path]=choices[item.id]
   b.className='model';b.disabled=locked&&selected!==item.id;b.setAttribute('aria-pressed',selected===item.id)
   b.innerHTML='<span class="ico"><svg viewBox="0 0 24 24"><path d="'+path+'"/></svg></span><span class="meta"><b>'+item.name+(item.id==='pro'?'<i>Đề xuất</i>':'')+'</b><small>'+desc+'</small></span><span class="size '+(item.Ready?'ready':'')+'">'+(item.Ready?'Đã tải':fmt(item.Total))+'</span>'
   b.title=item.model;b.onclick=()=>{if(!locked){selected=item.id;render({state:s,models:ms});$('models').querySelector('[aria-pressed=true]').focus()}}
   return b
  }))
 }
 $('title').textContent=running?'ChatAI đã sẵn sàng':loading?'Đang chuẩn bị '+m.name:'Chọn mô hình'
 $('intro').textContent=running?m.model+' · '+s.Device:loading?'Giữ cửa sổ này mở cho đến khi hoàn tất.':'Chỉ tải một lần cho mỗi mô hình từ Hugging Face.'
 $('auto').setAttribute('aria-pressed',!cpu);$('cpu').setAttribute('aria-pressed',cpu)
 $('pref').hidden=locked
 $('back').hidden=!running
 $('progress').hidden=!loading;$('progress').value=s.P
 $('go').disabled=busy
 $('go').textContent=running?'Tiếp tục trò chuyện':loading?'Dừng tác vụ':m.Ready?'Mở '+m.name:m.Have>0&&m.Have<m.Total?'Tải tiếp · Còn '+fmt(m.Total-m.Have):m.Have===m.Total?'Kiểm tra và mở':'Tải và mở · '+fmt(m.Total)
 action=running?'chat':loading?'stop':'start'
 const issue=s.Phase==='error'&&s.ID===selected
 msg(locked||issue?s.Note:cpu?'Mô hình sẽ chạy bằng CPU.':'Ưu tiên GPU, tự chuyển sang CPU khi cần.',issue)
 if(issue)started=false
}
async function update(){if(closed||busy)return;try{const status=await api('status');if(!closed&&!busy)render(status)}catch{if(!closed){msg('Mất kết nối. Hãy mở lại ChatAI.exe.',true);$('go').disabled=true}}}
async function perform(kind){
 if(busy||closed)return
 if(kind==='chat'){location.href='/chatai.html';return}
 busy=true;$('go').disabled=true
 try{
  if(kind==='start'){localStorage.setItem('pc-last',selected);localStorage.setItem('cpu-only',cpu?'1':'0')}
  started=kind==='start'
  await api(kind,{ID:selected,CPU:cpu})
  if(kind==='exit'){
   closed=true;clearInterval(interval);$('exit').hidden=true;$('title').textContent='Đã tắt ChatAI';$('intro').textContent='Bạn có thể đóng thẻ này. Mở lại ChatAI.exe khi muốn trò chuyện tiếp.'
   for(const id of ['models','go','back','pref','progress','message','help'])$(id).hidden=true
  }
 }catch(e){msg('Chưa thể thực hiện. '+e.message,true)}finally{busy=false;update()}
}
$('auto').onclick=()=>{cpu=false;update()};$('cpu').onclick=()=>{cpu=true;update()}
$('go').onclick=()=>perform(action);$('back').onclick=()=>perform('stop')
$('exit').onclick=()=>perform('exit');$('help').onclick=()=>document.querySelector('dialog').showModal()
update();interval=setInterval(update,850)
