'use strict'
const el=id=>document.getElementById(id)
const form=el('pair'),pin=el('pin'),note=el('notice'),guide=el('guide')
let key=new URLSearchParams(location.hash.slice(1)).get('join')
if(location.hash)history.replaceState(null,'','/')
el('host').textContent='Mạng nội bộ · '+location.host
let timer,busy=false
async function api(path,body){
 const ctl=new AbortController(),watch=setTimeout(()=>ctl.abort(),6000)
 try{
  const res=await fetch('/api/'+path,{cache:'no-store',signal:ctl.signal,...(body?{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)}:{})})
  if(!res.ok){const e=Error((await res.text()).slice(0,130));e.status=res.status;throw e}
  return res.json()
 }finally{clearTimeout(watch)}
}
async function connect(code){
 if(busy)return
 clearTimeout(timer);busy=true;pin.disabled=true
 el('retry').hidden=true;note.textContent=''
 try{
  if(key||code){
   const data=key?{key}:{pin:code}
   await api('pair',data)
   key=null
  }
  const pair=await api('pair')
  if(!pair.connected){
   form.hidden=!pair.pin
   guide.textContent=pair.pin?'Nhập 4 số hiển thị trong mục Kết nối điện thoại trên PC.':'Hãy quét mã QR hoặc mở link đầy đủ từ ChatAI trên PC.'
   pin.value='';return
  }
  form.hidden=true
  const {state}=await api('status')
  if(state.Phase==='ready'){location.replace('/chatai.html');return}
  guide.textContent=state.Phase==='loading'?'Đã kết nối. Đang nạp mô hình trên PC…':'Đã kết nối. Hãy mở mô hình trên PC để bắt đầu trò chuyện.'
  timer=setTimeout(()=>connect(),2200)
 }catch(e){
  if(e.status){key=null;note.textContent=e.message;pin.value='';guide.textContent='Kiểm tra mã trên PC rồi thử lại.'}
  else note.textContent='Chưa liên lạc được với PC. Kiểm tra Wi-Fi và chế độ LAN.'
  el('retry').hidden=!form.hidden
 }finally{busy=false;pin.disabled=false}
}
form.onsubmit=e=>{e.preventDefault();if(/^\d{4}$/.test(pin.value))connect(pin.value)}
el('retry').onclick=()=>connect()
connect()
// Scanning a second QR on the same pairing page may change only the fragment.
// Reload with that new fragment so the credential is consumed exactly once.
window.addEventListener('hashchange',()=>{
 if(new URLSearchParams(location.hash.slice(1)).has('join'))location.reload()
})
