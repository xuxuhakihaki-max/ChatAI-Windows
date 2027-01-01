import {fold} from './numbers.js'

function classify(key) {
  const k=fold(key).replaceAll('_','')
  if(['ten','tensanpham','tensp','sanpham','name','product','productname','item','itemname'].includes(k))return 'item'
  if(['soluong','sl','qty','quantity','count'].includes(k))return 'qty'
  return null
}
function schema(declarations) {
  const parts=declarations.trim().replace(/[.?!]+$/,'').split(/\s*(?:,|;|\s+(?:và|va|and)\s+)\s*/iu)
  if(parts.length!==2)return null
  const out=[]
  for(const part of parts){
    const m=part.trim().match(/^(?:(?:trường|truong|thuộc tính|thuoc tinh|khóa|khoa|key|field)\s+)?["'\x60]?([\p{L}_][\p{L}\p{N}_]{0,44})["'\x60]?\s*(?:(?:kiểu|kieu|là|la|type)\s+|:\s*|\(\s*)(chuỗi|chuoi|string|số nguyên|so nguyen|số|so|integer|int|number)\s*\)?$/iu)
    if(!m)return null
    const key=m[1],type=/^(?:chuoi|string)$/.test(fold(m[2]))?'string':'number',role=classify(key)
    if(!role||out.some(x=>x.role===role)||(role==='item'&&type!=='string'))return null
    out.push({key,type,role})
  }
  return out
}
export function orderJSON(input){
  if(typeof input!=='string'||input.length>700)return null
  const clean=input.normalize('NFC').trim()
  // One quoted source, followed by exactly two typed fields. The value is data.
  const m=clean.match(/^([^"“”«»'\x60]{1,280}?)(?:“([^“”\r\n]+)”|"([^"\r\n]+)"|«([^«»\r\n]+)»|'([^'\r\n]+)'|\x60([^\x60\r\n]+)\x60)\s*[.,;:–-]?\s*(.+)$/su)
  if(!m)return null
  const direction=fold(m[1]).replace(/\b(hai|2) (truong|thuoc tinh|khoa)\b/g,'2 truong').replace(/[.?!:;,]/g,' ').replace(/\s+/g,' ').trim()
  if(!/\bjson\b/.test(direction)||!/\b(tra ve|xuat|tao|chi|tach|trich|chuyen)\b/.test(direction))return null
  if(/\b(?:khong|mang|array|list|danh sach|giai thich|kem|them|bo qua|tieng anh|in hoa|viet hoa|viet thuong|sap xep|doi ten|dich|python|javascript)\b/.test(direction))return null
  if(/\d/.test(direction.replace(/\b2 truong\b/g,'')))return null
  if(!/\b(?:ten (?:san pham|hang)|san pham|ten)\b.*\bso luong\b/.test(direction)&&!/\bso luong\b.*\bten\b/.test(direction))return null
  const fields=schema(m[7])
  if(!fields)return null
  const source=m.slice(2,7).find(Boolean).trim()
  const purchase=source.match(/^(?:(?:mua|đặt|dat|lấy|lay|cần|can|tôi mua|toi mua|cho tôi|cho toi)\s+)?(\d{1,15})\s+(.+)$/iu)
  if(!purchase)return null
  const item=purchase[2].trim()
  if(!/^[\p{L}\p{N}][\p{L}\p{M}\p{N} +\/_.-]{0,119}$/u.test(item)||!/\p{L}/u.test(item))return null
  if(/\b(?:va|voi|kem|gia|dong|them|hoac|giam|tang|bo qua|tra ve|mua|con lai|tien)\b/.test(fold(item)))return null
  const qty=Number(purchase[1])
  if(!Number.isSafeInteger(qty))return null
  const data=Object.fromEntries(fields.map(({key,type,role})=>[key,role==='item'?item:type==='number'?qty:purchase[1]]))
  return {via:'Tách dữ liệu theo trường',text:JSON.stringify(data)}
}
