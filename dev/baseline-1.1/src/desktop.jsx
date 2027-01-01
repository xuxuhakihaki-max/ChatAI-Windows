export function desktop(React,Markdown,download){
 const {createElement:h,useState,useEffect}=React
 const glyphs={
  project:'M3 6q0-2 2-2h5l2 3h7q2 0 2 2v9q0 2-2 2H5q-2 0-2-2z M3 10h18',
  web:'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M3 12h18M12 3q8 9 0 18-8-9 0-18Z',
  edit:'M12 4H5a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2h13a2 2 0 0 0 2-2v-7M18 3l3 3-10 10-4 1 1-4Z',
  fork:'M6 8V5a2 2 0 1 0-4 0 2 2 0 0 0 4 0M4 7v8a4 4 0 0 0 4 4h9m0 0a2 2 0 1 1 4 0 2 2 0 1 1-4 0M4 15l7-8h6m0 0a2 2 0 1 1 4 0 2 2 0 1 1-4 0',
  review:'M8 3h8M6 5H4v16h16V5h-2M8 3h8v4H8zM8 14l3 3 5-6',
  photo:'M3 5h18v14H3z M3 15l5-5 6 6 3-3 4 4 M16 9a1 1 0 1 0 .01 0',
  pc:'M2 4h20v13H2z M12 17v4m-5 0h10',
  close:'M6 6l12 12M6 18 18 6'
 }
 function Icon({name}){return <svg aria-hidden="true" viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round"><path d={glyphs[name]}/></svg>}
 function Wiki({choose}){
  const [text,set]=useState(''),[list,show]=useState([]),[status,note]=useState(''),[pending,wait]=useState(false)
  async function search(e){
   e.preventDefault()
   if(!text.trim()||pending)return
   wait(true);show([]);note('Đang tìm trên Wikipedia…')
   try{
    const r=await fetch('/api/wiki',{method:'POST',body:JSON.stringify({query:text.trim()}),headers:{'Content-Type':'application/json'}})
    if(!r.ok)throw Error(await r.text())
    const pages=await r.json()
    show(pages);note(pages.length?'Chọn một trích đoạn để đính kèm vào câu hỏi.':'Chưa tìm thấy bài viết. Hãy thử từ khóa ngắn hơn.')
   }catch(e){note(e.message)}
   finally{wait(false)}
  }
  return <div className="pc-form">
   <p className="note">Chỉ từ khóa bạn nhập dưới đây được gửi tới Wikipedia tiếng Việt khi nhấn Tìm. Lịch sử và tệp đính kèm ở lại trên máy.</p>
   <form onSubmit={search} className="pc-row"><input autoFocus value={text} onChange={e=>set(e.target.value)} maxLength={180} placeholder="Nhập chủ đề, ví dụ Trí tuệ nhân tạo" aria-label="Từ khóa Wikipedia"/><button className="primary" disabled={pending||!text.trim()}>Tìm</button></form>
   <p role="status" className="note">{status}</p>
   {list.map(x=><section key={x.Fullurl} className="wiki-item"><a href={x.Fullurl} target="_blank" rel="noreferrer">{x.Title} · Wikipedia</a><p>{x.Extract}</p><button className="soft" onClick={()=>choose({name:x.Title+' · Wikipedia',url:x.Fullurl,text:x.Extract.slice(0,1200),id:crypto.randomUUID(),page:0,part:1})}>Dùng nguồn này</button></section>)}
   {list.length>0&&<small>Trích đoạn từ Wikipedia · <a href="https://creativecommons.org/licenses/by-sa/4.0/" target="_blank" rel="noreferrer">CC BY-SA 4.0</a></small>}
  </div>
 }
 function Editor({msg,save,copy}){
  const [text,set]=useState(msg.edited??msg.text),[notice,say]=useState(''),[preview,toggle]=useState(false)
  const sources=(msg.refs||[]).map((s,i)=>'['+(i+1)+'] '+s.name+(s.page?', trang '+s.page:'')+(s.url?' · '+s.url:'')).join('\n')
  const full=text+(sources?'\n\n## Nguồn tham khảo\n'+sources:'')
  async function word(){
   try{
    const r=await fetch('/api/docx',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({text:full})})
    if(!r.ok)throw Error()
    download('ChatAI.docx',await r.arrayBuffer(),'application/vnd.openxmlformats-officedocument.wordprocessingml.document')
    say('Đã tạo tệp Word.')
   }catch{say('Chưa xuất được Word. Kiểm tra kết nối với ChatAI.')}
  }
  return <div className="pc-form editor">
    <div className="pc-row"><button className="soft" onClick={()=>toggle(!preview)}>{preview?'Chỉnh sửa':'Xem trước'}</button><button disabled={text===msg.text} onClick={()=>{set(msg.text);toggle(false)}}>Dùng bản gốc</button><span className="grow"/><small>{text.length.toLocaleString('vi-VN')} ký tự</small></div>
    {preview?<div className="pc-preview"><Markdown text={full} copy={copy}/></div>:<textarea autoFocus aria-label="Nội dung bản thảo" maxLength={50000} value={text} onChange={e=>{set(e.target.value);say('')}}/>}
    <div className="pc-row"><button className="soft" disabled={!text.trim()} onClick={word}>Tải Word</button><button className="soft" disabled={!text.trim()} onClick={()=>download('ChatAI.md',full)}>Tải .md</button><button className="soft" disabled={!text.trim()} onClick={()=>copy(full)}>Sao chép</button><span className="grow"/><button className="primary" disabled={!text.trim()} onClick={()=>save(text)}>Lưu bản thảo</button></div>
    <small role="status">{notice||'Lưu bản thảo riêng để giữ nguyên câu trả lời gốc.'}</small>
  </div>
 }
 function Projects({all,active,select,change,remove,prefs,savePrefs}){
  const [item,edit]=useState(null),[intro,write]=useState(prefs||'')
  if(item)return <form className="pc-form" onSubmit={e=>{e.preventDefault();if(item.name.trim())change({...item,name:item.name.trim()})}}>
   <label>Tên dự án<input autoFocus maxLength={60} value={item.name} onChange={e=>edit({...item,name:e.target.value})} placeholder="Ví dụ, Học JavaScript"/></label>
   <label>Hướng dẫn riêng<textarea rows={5} maxLength={1400} value={item.prompt} onChange={e=>edit({...item,prompt:e.target.value})} placeholder="Giải thích bằng tiếng Việt, mỗi lần chỉ cho một bài tập."/></label>
   <div className="pc-row"><button type="button" className="soft" onClick={()=>edit(null)}>Quay lại</button><span className="grow"/>{all.some(p=>p.id===item.id)&&<button type="button" className="danger" onClick={()=>remove(item)}>Xóa dự án</button>}<button className="primary" disabled={!item.name.trim()}>Lưu</button></div>
  </form>
  return <div className="pc-form">
   <p className="note">Mỗi dự án nhóm các cuộc trò chuyện và có thể dùng hướng dẫn riêng. Tạo cuộc trò chuyện sau khi chọn dự án.</p>
   <button className="soft" onClick={()=>select('')}>Xem tất cả cuộc trò chuyện</button>
   {all.map(x=><div key={x.id} className="pc-row"><button className="pc-project" onClick={()=>select(x.id)}><Icon name="project"/>{x.name}{active===x.id?' ✓':''}</button><button className="soft" onClick={()=>edit(x)}>Sửa</button></div>)}
   <button className="primary" onClick={()=>edit({id:crypto.randomUUID(),name:'',prompt:''})}>Tạo dự án</button>
   <label>Hướng dẫn chung<textarea rows={3} maxLength={1200} value={intro} onChange={e=>write(e.target.value)} placeholder="Bạn muốn ChatAI trả lời như thế nào?"/></label>
   <button className="soft" onClick={()=>savePrefs(intro)}>Lưu hướng dẫn chung</button>
  </div>
 }
 function Bar({disabled,careful,toggle,search,selected}){
  return <><button disabled={disabled} className="modeBtn pc-review" title="Tạo bản nháp rồi kiểm tra lại trước khi trả lời" aria-pressed={careful} onClick={toggle}><Icon name="review"/><span>{careful?'Kiểm tra kỹ':'Nhanh'}</span></button>
  <button className="modeBtn pc-wiki" title="Tra cứu Wikipedia" aria-pressed={selected} disabled={disabled} onClick={search}><Icon name="web"/><span>Tra cứu</span></button></>
 }
 function Attachments({photo,source,clearPhoto,clearSource,disabled}){
  return <div className="pc-files">
    {photo&&<span><img alt="Ảnh đính kèm" src={photo.url}/><span>{photo.name}</span><button disabled={disabled} aria-label="Gỡ ảnh" onClick={clearPhoto}><Icon name="close"/></button></span>}
    {source&&<span><Icon name="web"/><span>{source.name}</span><button disabled={disabled} aria-label="Gỡ nguồn" onClick={clearSource}><Icon name="close"/></button></span>}
  </div>
 }
 async function photoOf(file){
  if(file.size>15*1024*1024)throw Error('Ảnh vượt quá 15 MB.')
  if(!['image/webp','image/jpeg','image/png'].includes(file.type))throw Error('Hãy dùng ảnh JPG, PNG hoặc WebP.')
  const img=await createImageBitmap(file)
  try{
   const scale=Math.min(1,1280/Math.max(img.width,img.height))
   const c=document.createElement('canvas')
   c.width=Math.max(1,Math.round(img.width*scale));c.height=Math.max(1,Math.round(img.height*scale))
   const g=c.getContext('2d');g.fillStyle='white';g.fillRect(0,0,c.width,c.height);g.drawImage(img,0,0,c.width,c.height)
   return {url:c.toDataURL('image/jpeg',.91),name:file.name.slice(0,130)}
  }finally{img.close()}
 }
 function applyPhoto(history,img){
  if(!img)return
  const msg=history.at(-1)
  msg.content=[{type:'text',text:msg.content},{type:'image_url',image_url:{url:img.url}}]
 }
 const fold=x=>x.toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g,'').replace(/đ/g,'d').trim()
 function csvRows(txt){
  const first=txt.split(/\r?\n/,1)[0],sep=(first.split(';').length>first.split(',').length?';':',')
  let quoted=false,row=[],field='',rows=[]
  for(let i=0;i<=txt.length;i++){
   let c=txt[i]??'\n'
   if(c==='"'){if(quoted&&txt[i+1]==='"'){field+='"';i++}else quoted=!quoted}
   else if(!quoted&&(c===sep||c==='\n')){
    row.push(field.trim());field=''
    if(c==='\n'){if(row.some(Boolean))rows.push(row);row=[]}
   }else field+=c
  }
  return quoted||!rows.length||rows.some(x=>x.length!==rows[0].length)?[]:rows
 }
 function smart(question,files){
  const q=fold(question).replace(/[?!.]$/,'')
  const wordQuery=/\b(dem(?: so)? tu|may tu|bao nhieu tu|so tu|bao nhieu tieng|may tieng|word count)\b/.test(q)
  const charQuery=/\b(dem(?: so)? ky tu|bao nhieu ky tu|may ky tu|so ky tu|bao nhieu chu cai)\b/.test(q)
  if((wordQuery||charQuery)&&(/\bdem\b|\bbao nhieu\b|\bmay\b|\bword count\b/.test(q))){
   const quoted=Array.from(question.matchAll(/["“]([^“”"]+)["”]/gu))
   const content=quoted.length===1?quoted[0][1]:files.length===1&&/\b(tep|file|tai lieu)\b/.test(q)?files[0].pages.map(x=>x.text).join('\n'):null
   if(content!=null){
    const value=content.normalize("NFC")
    const count=value.trim().split(/\s+/u).filter(v=>/[\p{L}\p{N}]/u.test(v)).length
    const letters=Array.from(value.replace(/\s/gu,'')).length
    const chars=Array.from(value).length
    const letterOnly=(value.match(/\p{L}/gu)||[]).length
    const single=/chi (?:ghi|tra loi|viet)(?: mot| 1)? (?:con )?so/.test(q)
    const result=[]
    if(wordQuery)result.push(single?String(count):'Có **'+count+'** đơn vị khi tách theo khoảng trắng và bỏ các dấu câu đứng riêng.')
    if(charQuery){
     const n=q.includes('chu cai')?letterOnly:/khong (?:ke|tinh) (?:dau cach|khoang trang)/.test(q)?letters:chars
     result.push(single?String(n):q.includes('chu cai')?'Có **'+letterOnly+'** chữ cái.':'Có **'+chars+'** ký tự kể cả khoảng trắng, **'+letters+'** khi bỏ khoảng trắng.')
    }
    return {via:'Đếm trực tiếp',text:result.join('\n\n')}
   }
  }
  if(!files.length){
   let m=q.match(/^(?:tinh )?(?:tong|cong)(?: cac so(?: nguyen)?)? tu (-?\d{1,12}) (?:den|toi) (-?\d{1,12})$/)
   if(m){
    let a=BigInt(m[1]),b=BigInt(m[2]),n=(b>a?b-a:a-b)+1n
    return {via:'Máy tính',text:'Tổng từ '+a+' đến '+b+' là **'+((a+b)*n/2n).toLocaleString('vi-VN')+'**.\n\nCó '+n+' số. Lấy ('+a+' + '+b+') × '+n+' ÷ 2.'}
   }
   return null
  }
  if(files.length!==1||files[0].ext!=='csv')return null
  const m=q.match(/^(?:hay )?(?:tinh )?(tong|trung binh|lon nhat|nho nhat)(?: cua)? cot (.+)$/)
  if(!m&&!/^(?:dem so dong|bao nhieu dong|co bao nhieu dong|dem dong)$/.test(q))return null
  const [hdr,...rows]=csvRows(files[0].pages.map(x=>x.text).join('\n'))
  const say=text=>({via:'Bảng CSV',text})
  if(!hdr)return say('Chưa tách được các cột. Hãy kiểm tra hàng tiêu đề, dấu phẩy hoặc dấu chấm phẩy và số cột ở mỗi dòng.')
  if(!m)return say('Có **'+rows.length+' dòng dữ liệu**, không tính hàng tiêu đề.')
  const idx=hdr.findIndex(x=>fold(x)===m[2])
  if(idx<0||hdr.filter(x=>fold(x)===m[2]).length!==1)return say('Cần một tên cột duy nhất. Các cột hiện có gồm '+hdr.slice(0,20).join(', ')+'.')
  const raw=rows.map(r=>r[idx]).filter(Boolean)
  if(!raw.length||raw.some(n=>!/^[-+]?\d+(?:[.,]\d+)?$/.test(n)))return say('Cột có dữ liệu không phải số hoặc dùng dấu phân nhóm. Hãy dùng số thuần, không kèm đơn vị.')
  const nums=raw.map(x=>Number(x.replace(',','.')))
  if(nums.some(x=>Math.abs(x)>Number.MAX_SAFE_INTEGER))return say('Có số quá lớn để tính chính xác.')
  const sum=nums.reduce((v,n)=>v+n,0)
  const op={'tong':['Tổng',sum],'trung binh':['Trung bình',sum/nums.length],'lon nhat':['Giá trị lớn nhất',nums.reduce((a,b)=>Math.max(a,b))],'nho nhat':['Giá trị nhỏ nhất',nums.reduce((a,b)=>Math.min(a,b))]}[m[1]]
  return say(op[0]+' cột **'+hdr[idx]+'** là **'+op[1].toLocaleString('vi-VN',{maximumSignificantDigits:14})+'**.\n\nĐã tính '+nums.length+' dòng, bỏ qua '+(rows.length-nums.length)+' ô trống. Dấu chấm hoặc phẩy trong một số được hiểu là dấu thập phân.')
 }
 return {Wiki,Editor,Projects,Icon,Bar,Attachments,photoOf,applyPhoto,smart}
}
