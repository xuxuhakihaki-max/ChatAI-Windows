import {encodeMic,readReply,captions,unlockPhoneSpeaker} from './voice-audio.js'

// randomUUID is restricted to secure contexts. getRandomValues is available
// over private HTTP. These IDs are local IndexedDB identifiers only.
export function localUUID(){
 const b=crypto.getRandomValues(new Uint8Array(16))
 b[6]=b[6]&15|64;b[8]=b[8]&63|128
 const s=Array.from(b,n=>n.toString(16).padStart(2,'0')).join('')
 return [s.slice(0,8),s.slice(8,12),s.slice(12,16),s.slice(16,20),s.slice(20)].join('-')
}
export function initPhone(){
 if(!window.ChatAIPhone)return
 document.documentElement.classList.add('phone-lan')
 if(!crypto.randomUUID)Object.defineProperty(crypto,'randomUUID',{value:localUUID,configurable:true})
 document.addEventListener('pointerup',unlockPhoneSpeaker,true)
 document.addEventListener('keydown',unlockPhoneSpeaker,true)
 window.addEventListener('pagehide',stopPhoneSpeech)
 const size=()=>document.documentElement.style.setProperty('--phone-height',(window.visualViewport?.height||innerHeight)+'px')
 window.visualViewport?.addEventListener('resize',size)
 window.addEventListener('resize',size)
 size()
}
export function phoneSound(){
 try{return localStorage.getItem('chatai.voice.sound')!=='off'}catch{return true}
}
export function setPhoneSound(on){
 try{localStorage.setItem('chatai.voice.sound',on?'on':'off')}catch{}
 if(!on)stopPhoneSpeech()
 window.dispatchEvent(new CustomEvent('chatai-voice-setting',{detail:on}))
}
let speaker
export function stopPhoneSpeech(){
 speaker?.abort();speaker=null
}
export async function speakOnPhone(text,id,mark,notify){
 stopPhoneSpeech()
 const reader=speaker=new AbortController()
 mark(id)
 try{
  const ok=await readReply(captions(text),reader.signal,()=>{})
  if(!ok&&!reader.signal.aborted)notify('Chưa phát được âm thanh. Bấm nút đọc bên dưới câu trả lời để nghe lại.')
 }catch{if(!reader.signal.aborted)notify('Chưa phát được âm thanh trên thiết bị này.')}
 finally{if(speaker===reader){speaker=null;mark('')}}
}
export function recordingInput(){
 const ios=/iPhone|iPad|iPod/i.test(navigator.userAgent)
 return {accept:ios?'audio/*,video/mp4,video/quicktime':'audio/*',capture:'user'}
}
export async function phonePCM(file,signal){
 if(!file||file.size<32||file.size>12*1024*1024)throw Error('Chọn bản ghi tối đa 30 giây và 12 MB.')
 const Context=window.AudioContext||window.webkitAudioContext
 if(!Context)throw Error('Thiết bị này chưa hỗ trợ giải mã. Hãy dùng micro trên bàn phím.')
 const ac=new Context()
 try{
  const data=await file.arrayBuffer()
  if(signal.aborted)throw new DOMException('Đã dừng','AbortError')
  const buf=await ac.decodeAudioData(data).catch(()=>{throw Error('Không đọc được bản ghi. Thử tệp MP3, M4A hoặc WAV.')})
  if(signal.aborted)throw new DOMException('Đã dừng','AbortError')
  if(buf.duration<.25||buf.duration>30.1)throw Error('Hãy chọn bản ghi dài từ 0,25 đến 30 giây.')
  return encodeMic([buf.getChannelData(0)],buf.sampleRate)
 }finally{ac.close().catch(()=>{})}
}
export async function phoneConnection(status){
 const dialog=document.createElement('dialog')
 dialog.className='lan-dialog lan-phone-menu'
 dialog.innerHTML='<div class="lan-heading"><h2>Đã kết nối PC</h2><button class="lan-close" aria-label="Đóng">×</button></div>'+
 '<p></p><div class="lan-safe">Lịch sử chat lưu riêng trên trình duyệt này. Lệnh mở và đóng ứng dụng chạy trên PC. Khi loa bật, chữ cần đọc được gửi đến Microsoft.</div>'+
 '<button class="lan-reload">Mở lại phiên mô hình</button><button class="lan-leave">Ngắt kết nối điện thoại</button>'
 if(['Kết nối lại','Mất kết nối','Mở lại mô hình'].includes(status))dialog.querySelector('h2').textContent=status
 dialog.querySelector('p').textContent=window.ChatAILocal+' · '+location.host
 dialog.querySelector('.lan-close').onclick=()=>dialog.close()
 dialog.querySelector('.lan-reload').onclick=()=>location.replace('/')
 dialog.querySelector('.lan-leave').onclick=async()=>{
  try{
   const r=await fetch('/api/unpair',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}'})
   if(r.ok||r.status===401){stopPhoneSpeech();location.replace('/');return}
   throw Error()
  }catch{dialog.querySelector('p').textContent='Không liên lạc được với PC. Có thể tắt LAN trực tiếp trên PC.'}
 }
 dialog.onclose=()=>dialog.remove()
 dialog.addEventListener('keydown',e=>e.stopPropagation())
 document.body.append(dialog);dialog.showModal()
}
