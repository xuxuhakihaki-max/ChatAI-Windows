import {fold,Dec,pretty} from './numbers.js'

const normalized=x=>String(x).normalize('NFC').toLowerCase().replace(/\s+/g,' ').trim()
const clean=x=>x?.replace(/^(?:"(.*)"|“(.*)”|'(.*)')$/,(_,a,b,c)=>a??b??c).trim()

// Match Vietnamese instructions without accents, but keep the spelling of the
// column names. Only fall back to matching without accents when unambiguous.
export function tableOperation(question,files){
 if(!files.some(f=>f.ext==='csv'||f.ext==='tsv'))return null
 const original=normalized(question).replace(/[?!.]$/,'').trim()
 const q=fold(original)
 const count=q.match(/^(?:hay )?(?:(?:dem |tinh )?(?:tong )?so dong|(?:co )?bao nhieu dong|dem dong)(?: du lieu)?(?:(?: nhom)? theo (?:tung )?(?:cot )?(.+))?$/)
 if(count){
  if(!count[1])return {op:'count'}
  const group=clean(original.split(' ').slice(-count[1].split(' ').length).join(' '))
  return group?{op:'count',group}:null
 }
 const cells=q.match(/^(?:hay )?(?:dem |tinh )(?:so )?(o trong|o rong|o khong trong|o co du lieu|gia tri khac nhau|gia tri duy nhat) (?:(?:cua|trong|o) )?(?:cot )?/)
 const math=q.match(/^(?:hay )?(?:tinh |tim )?(tong(?! hop\b)|trung binh|(?:gia tri )?(?:lon|nho|cao|thap) nhat)(?: cua)? (?:cot )?/)
 const match=cells||math
 if(!match)return null
 const op=cells?(/^(?:o trong|o rong)$/.test(cells[1])?'empty':cells[1].startsWith('gia tri')?'distinct':'filled'):
  math[1].replace(/^gia tri /,'').replace(/^cao /,'lon ').replace(/^thap /,'nho ')
 // Work in words instead of offsets as decomposed accents can change length.
 const rest=original.split(' ').slice(match[0].trim().split(' ').length).join(' ')
 if(!cells&&!/ cot $/.test(match[0])&&/^(?:quat|ket|quan|cong|tu|so dong|so cot|cac|hai|nhung|moi|tat ca|chi phi cua)\b/.test(fold(rest)))return null
 const masked=rest.replace(/"[^"]*"|“[^”]*”|'[^']*'/g,x=>x.replace(/\S+/g,'X'))
 const parts=fold(masked).split(/ (?:nhom )?theo (?:tung )?(?:cot )?/)
 if(!rest||parts.length>2)return null
 const words=rest.split(' ')
 const target=clean(words.slice(0,parts[0].split(' ').length).join(' '))
 const group=parts.length===2?clean(words.slice(-parts[1].split(' ').length).join(' ')):undefined
 if(!target||group==='')return null
 return {op,target,group}
}

function separator(text){
 // Only the first logical record determines the delimiter. It may be quoted
 // over several lines, or be preceded by an empty line.
 let comma=0,semi=0,quoted=false,content=false
 for(let i=0;i<text.length;i++){
  const ch=text[i]
  if(ch==='"'){
   if(quoted&&text[i+1]==='"'){i++;continue}
   quoted=!quoted
  }else if(!quoted){
   if(ch==='\n'&&content)break
   if(ch===',')comma++
   if(ch===';')semi++
  }
  if(!content&&ch.trim())content=true
 }
 return semi>comma?';':','
}
function parseTable(text,ext){
 const sep=ext==='tsv'?'\t':separator(text)
 let quoted=false,closed=false,field='',row=[],rows=[]
 for(let i=0;i<=text.length;i++){
  const ch=text[i]??'\n'
  if(quoted){
   if(ch!=='"')field+=ch
   else if(text[i+1]==='"'){i++;field+='"'}
   else {quoted=false;closed=true}
  }else if(ch===sep||ch==='\n'){
   const explicit=closed
   row.push(field.trim())
   field='';closed=false
   if(ch==='\n'){
    if(explicit||row.some(Boolean)||row.length>1){
     if(rows.length&&row.length!==rows[0].length)return null
     rows.push(row)
    }
    row=[]
   }
  }else if(ch==='"'&&!field.trim()&&!closed){quoted=true;field=''}
  else if(ch==='"'||(closed&&!/\s/.test(ch)))return null
  else field+=ch
 }
 return quoted||!rows.length?null:rows
}
const label=x=>String(x).replace(/\s+/g,' ').trim().replace(/([\\|<>&_*#\x60\[\]~])/g,'\\$1')
export function tableReply(file,task){
 const via='Bảng '+file.ext.toUpperCase()
 // Keep generated tables below the existing 50K backup message limit,
 // even if every group label consists entirely of Markdown punctuation.
 const say=text=>({via,text:text.length<=50000?text:'Bảng kết quả quá dài để lưu. Rút ngắn tên nhóm hoặc chia tệp thành các phần nhỏ hơn.'})
 const data=parseTable(file.pages.map(p=>p.text).join('\n').replace(/\r\n?/g,'\n'),file.ext)
 if(!data)return say('Chưa tách được bảng. Kiểm tra dấu phân cách, dấu ngoặc kép và số cột trên từng dòng.')
 const [hdr,...rows]=data
 if(task.op==='count'&&!task.group)return say('Có **'+rows.length+' dòng dữ liệu**, không tính hàng tiêu đề.')
 const indices=name=>{
  const exact=hdr.flatMap((x,i)=>normalized(x)===name?[i]:[])
  if(exact.length)return exact
  const key=fold(name)
  return hdr.flatMap((x,i)=>fold(x)===key?[i]:[])
 }
 const ids=task.op==='count'?[null]:indices(task.target),keys=task.group?indices(task.group):[]
 if(ids.length!==1||(task.group&&keys.length!==1))return say('Cần một tên cột duy nhất cho mỗi phép tính. Các cột hiện có gồm '+hdr.slice(0,20).map(x=>label(x.slice(0,80))).join(', ')+'.')
 const idx=ids[0],group=keys[0]
 if(group===idx&&task.op!=='empty'&&task.op!=='filled'&&task.op!=='distinct')return say('Hãy chọn cột để nhóm khác với cột dùng để tính.')
 const counting=['count','empty','filled','distinct'].includes(task.op)
 const stats=new Map()
 if(counting&&!rows.length&&!task.group)stats.set(null,{n:0})
 let empty=0
 for(const [i,row] of rows.entries()){
  const raw=row[idx]
  const key=task.group?row[group].normalize('NFC'):null
  if((key?.length??0)>140||(!stats.has(key)&&stats.size>=150))return say('Bảng có hơn 150 nhóm hoặc tên nhóm dài quá 140 ký tự. Hãy chia nhỏ bảng để hiển thị đủ kết quả.')
  if(!stats.has(key))stats.set(key,counting?{n:0}:{sum:new Dec(0),n:0})
  const rec=stats.get(key)
  if(counting){
   if(task.op==='distinct'){
    if(raw){
     if(!rec.values)rec.values=new Set()
     rec.values.add(raw.normalize('NFC'))
     rec.n=rec.values.size
    }
   }else if(task.op==='count'||(task.op==='empty'?!raw:!!raw))rec.n++
   continue
  }
  if(!raw){empty++;continue}
  if(!/^[-+]?\d{1,30}(?:[.,]\d{1,12})?$/.test(raw))
   return say('Dòng dữ liệu thứ '+(i+1)+' có ô không phải số hoặc chưa rõ dấu phân cách. Dùng số thuần, tối đa 30 chữ số phần nguyên và 12 chữ số thập phân. Không kèm đơn vị hay dấu phân cách hàng nghìn.')
  const value=new Dec(raw.replace(',','.'))
  if(rec.n===0||value.lt(rec.min))rec.min=value
  if(rec.n===0||value.gt(rec.max))rec.max=value
  rec.n++;rec.sum=rec.sum.add(value)
 }
 if(counting){
  const name={count:'Số dòng',empty:'Số ô trống',filled:'Số ô có dữ liệu',distinct:'Số giá trị khác nhau'}[task.op]
  const title=name+(idx===null?'':' cột '+label(hdr[idx].slice(0,120)))
  const detail='\n\nĐã xét '+rows.length+' dòng dữ liệu, không tính hàng tiêu đề.'+
   (task.op==='distinct'?' Bỏ qua ô trống, phân biệt chữ hoa và chữ thường.':'')
  if(!task.group)return say(title+' là **'+stats.get(null).n+'**.'+detail)
  if(!rows.length)return say('Có **0 dòng dữ liệu**, không tính hàng tiêu đề.')
  const result=['| '+label(hdr[group].slice(0,120))+' | '+title+' |','|:---|---:|']
  for(const [key,x] of stats)result.push('| '+(key?label(key):'*(Trống)*')+' | '+x.n+' |')
  return say(result.join('\n')+detail)
 }
 if(empty===rows.length)return say('Không có giá trị số trong cột đã chọn.')
 const what={tong:'Tổng','trung binh':'Trung bình','lon nhat':'Giá trị lớn nhất','nho nhat':'Giá trị nhỏ nhất'}[task.op]
 const show=x=>!x.n?'—':pretty(task.op==='tong'?x.sum:task.op==='trung binh'?x.sum.div(x.n):task.op==='lon nhat'?x.max:x.min)
 const footer='\n\nĐã tính '+(rows.length-empty)+' dòng, bỏ qua '+empty+' ô trống.'+
  ([...stats.values()].some(x=>!x.n)?' Dấu — chỉ nhóm không có số liệu.':'')+
  ' Dấu chấm hoặc phẩy trong dữ liệu đầu vào là dấu thập phân.'
 const target=label(hdr[idx].slice(0,120))
 if(!task.group)return say(what+' cột **'+target+'** là **'+show(stats.get(null))+'**.'+footer)
 const result=['| '+label(hdr[group].slice(0,120))+' | '+what+' '+target+' | Số dòng |','|:---|---:|---:|']
 for(const [key,x] of stats)result.push('| '+(key?label(key):'*(Trống)*')+' | '+show(x)+' | '+x.n+' |')
 return say(result.join('\n')+footer)
}
