// The desktop loads this module only on loopback. Generate the QR in memory,
// never on an external service. Link secrets are URL fragments, not query strings.
import qrcode from 'qrcode-generator'
const dialog=document.createElement('dialog')
dialog.className='lan-dialog'
dialog.setAttribute('aria-labelledby','lan-title')
dialog.innerHTML='<div class="lan-heading"><h2 id="lan-title">Kết nối điện thoại (Wi-Fi LAN)</h2><button class="lan-close" title="Đóng" aria-label="Đóng kết nối điện thoại"><svg viewBox="0 0 24 24"><path d="m6 6 12 12M18 6 6 18"/></svg></button></div>'+
 '<div class="lan-row"><label for="lan-enable">Cho phép điện thoại kết nối (Wi-Fi LAN)</label><button type="button" role="switch" id="lan-enable" aria-checked="false" aria-label="Cho phép điện thoại kết nối (Wi-Fi LAN)"></button></div>'+
 '<div class="lan-body" hidden>'+
 '<select aria-label="Chọn mạng nội bộ" id="lan-adapter" hidden></select>'+
 '<div class="lan-qr"><canvas id="lan-code" role="img" aria-label="Mã QR kết nối ChatAI"></canvas><div class="lan-guide"><strong>Quét để mở ChatAI</strong><span>Kết nối cùng mạng với PC rồi dùng camera điện thoại quét mã này.</span><div id="lan-users"></div></div></div>'+
 '<p class="lan-mic-tip">Lần đầu mở trên điện thoại nếu hiện cảnh báo bảo mật → bấm Nâng cao → Tiếp tục để dùng micro trực tiếp</p>'+
 '<div class="lan-copy"><textarea id="lan-link" readonly rows="2" spellcheck="false" aria-label="Liên kết kết nối trực tiếp"></textarea><button id="lan-copy">Sao chép</button></div>'+
 '<div class="lan-row"><label for="lan-pin">Cho phép nhập PIN</label><output id="lan-digits"></output><button role="switch" aria-label="Cho phép nhập PIN" aria-checked="true" id="lan-pin"></button></div>'+
 '<div class="lan-instructions"></div><button id="lan-renew">Đổi mã và ngắt các thiết bị</button>'+
 '<details class="lan-trust"><summary>Nếu điện thoại vẫn chặn micro</summary><p>Kiểm tra IP khớp với PC, mở bằng Chrome hoặc Safari và chọn Cho phép micro. Nếu máy yêu cầu chứng chỉ tin cậy, chuyển tệp .cer từ PC sang điện thoại bằng cách riêng tư. Xem README.md.</p><a id="lan-cert" download>Tải chứng chỉ công khai trên PC</a><small>SHA-256</small><code id="lan-fingerprint"></code></details>'+
 '<div class="lan-warning">Nếu Windows Firewall hỏi quyền, chỉ chọn <b>Private networks</b> rồi bấm <b>Allow / Cho phép</b>.</div></div>'+
 '<div class="lan-safe">Chỉ tiếp tục khi đúng địa chỉ PC trên Wi-Fi riêng. HTTPS mã hóa đường truyền. Người có link, QR hoặc PIN có thể điều khiển ứng dụng trên PC.</div>'+
 '<div role="status" class="lan-message"></div>'
const el=s=>dialog.querySelector(s)
const enable=el('#lan-enable'), pin=el('#lan-pin'), link=el('#lan-link'), selector=el('#lan-adapter'), message=el('.lan-message')
let state,working=false,interval,oldQR='',copyTimer
function draw(value){
 if(value===oldQR)return
 const qr=qrcode(0,'M')
 qr.addData(value,'Byte');qr.make()
 const c=el('#lan-code'),n=qr.getModuleCount()
 const scale=8
 c.width=c.height=(n+8)*scale
 const ctx=c.getContext('2d')
 ctx.fillStyle='#fff';ctx.fillRect(0,0,c.width,c.height)
 ctx.fillStyle='#101115'
 for(let y=0;y<n;y++)for(let x=0;x<n;x++)if(qr.isDark(y,x))ctx.fillRect((x+4)*scale,(y+4)*scale,scale,scale)
 oldQR=value
}
function paint(data){
 state=data
 document.documentElement.classList.toggle('lan-active',data.enabled)
 enable.setAttribute('aria-checked',String(data.enabled))
 el('.lan-body').hidden=!data.enabled
 if(!data.enabled){el('#lan-cert').removeAttribute('href');el('#lan-fingerprint').textContent='';el('.lan-trust').open=false;link.value='';oldQR='';el('#lan-code').width=1;el('#lan-digits').textContent='';el('.lan-instructions').textContent='';return}
 if(!/^https:\/\//.test(data.link))throw Error('Hãy mở lại ChatAI 1.3.0 để dùng HTTPS.')
 el('#lan-cert').href='/api/lan/certificate?sha='+encodeURIComponent(data.fingerprint)
 el('#lan-fingerprint').textContent=data.fingerprint
 draw(data.link)
 if(link.value!==data.link)link.value=data.link
  if(dialog.open){link.style.height='auto';link.style.height=Math.max(54,link.scrollHeight+2)+'px'}
 selector.hidden=data.adapters.length<2
 const identities=JSON.stringify(data.adapters)
 if(selector.dataset.options!==identities){
  selector.replaceChildren(...data.adapters.map(a=>new Option(a.name+' · '+a.ip,a.ip)))
  selector.dataset.options=identities
 }
 selector.value=data.ip
 el('#lan-users').textContent=data.count?data.count+' phiên đã ghép đôi':'Chưa có thiết bị ghép đôi'
 pin.setAttribute('aria-checked',String(!!data.pin))
 el('#lan-digits').textContent=data.locked?'Đã khóa':data.pin
 el('.lan-instructions').textContent=data.locked?'Đã nhập sai nhiều lần. Hãy đổi mã hoặc dùng QR.':data.pin?'Hoặc mở '+data.url+' và nhập PIN.':'Chỉ link đầy đủ hoặc QR mới kết nối được.'
}
async function update(change){
 if(working)return
 working=true
 const ctl=new AbortController(),timeout=setTimeout(()=>ctl.abort(),7000)
 const disable=flag=>dialog.querySelectorAll('button:not(.lan-close),select').forEach(b=>b.disabled=flag)
 if(change||!state)disable(true)
 try{
  const res=await fetch('/api/lan',{cache:'no-store',signal:ctl.signal,...(change?{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(change)}:{})})
  if(!res.ok)throw Error((await res.text()).trim().slice(0,165))
  const data=await res.json()
  if(change||data.enabled||state?.enabled)message.textContent=''
  paint(data)
 }catch(err){
  if(state)paint(state)
  message.textContent=err.name==='AbortError'?'PC chưa phản hồi. Thử lại sau.':err.message||'Chưa kết nối được với PC.'
 }finally{
  working=false;clearTimeout(timeout);disable(false)
 }
}
function show(){
 if(!dialog.isConnected)document.body.append(dialog)
 if(dialog.open)return
 message.textContent='';dialog.showModal();if(state)paint(state);update()
 interval=setInterval(()=>update(),4000)
}
document.addEventListener('click',e=>{if(e.target.closest?.('[data-lan-open]'))show()})
dialog.addEventListener('close',()=>{clearInterval(interval)})
dialog.addEventListener('keydown',e=>e.stopPropagation())
el('.lan-close').onclick=()=>dialog.close()
enable.onclick=()=>update({enabled:!state?.enabled,pin:true})
pin.onclick=()=>update({enabled:true,pin:!state.pin,ip:state.ip})
selector.onchange=()=>update({enabled:true,pin:!!state.pin,ip:selector.value})
el('#lan-renew').onclick=()=>update({enabled:true,pin:!!state.pin,ip:state.ip,renew:true})
link.onclick=()=>link.select()
el('#lan-copy').onclick=async()=>{
 if(!link.value)return
 try{await navigator.clipboard.writeText(link.value)}
 catch{
  link.focus();link.select()
  if(!document.execCommand('copy')){message.textContent='Nhấn Ctrl+C để sao chép đường link.';return}
 }
 el('#lan-copy').textContent='Đã chép'
 clearTimeout(copyTimer);copyTimer=setTimeout(()=>el('#lan-copy').textContent='Sao chép',1800)
}
if(location.host==='127.0.0.1:18186')update()
