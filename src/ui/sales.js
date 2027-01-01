import {fold} from './numbers.js'

const quantity=String.raw`(\d{1,3}(?:\.\d{3}){1,4}|\d{1,15})`
const cash=String.raw`(\d{1,3}(?:\.\d{3}){1,4}|\d{1,15})\s*(d|dong|₫|vnd)?`
const orders='don(?: hang)?'
const head=new RegExp('^(?:(?:(?:mot )?(?:cua hang|shop|cong ty|quan|sieu thi)|hom nay|minh|toi|tao) )?(?:co |nhan |ban |nhan duoc |tong cong |tong cong co |tong so don la )?'+quantity+' '+orders+'$')
const loss=new RegExp('^(?:(?:trong do |co |va |voi |nhung |tru di |tru )*)'+quantity+' '+orders+' (?:da |bi |da bi )?(huy|tra lai|hoan|hoan tien|giao that bai|chua giao)$')
const lossFirst=new RegExp('^(?:trong do |da |bi |da bi )?(huy|hoan|hoan tien|tra lai|giao that bai|chua giao) '+quantity+' '+orders+'$')
const price=new RegExp('^(?:moi|mot) '+orders+'(?: thanh cong| giao thanh cong| hoan thanh| hop le)?(?: thu ve| thu duoc| thu| co gia tri| co gia| gia| tri gia| duoc| mang ve)?(?: la)? '+cash+'$')
const ask=/^(?:(?:hay |vay |cho (?:toi|minh) biet |tinh |tinh giup (?:toi|minh) )*)(?:tong (?:so )?tien thu (?:ve|duoc)|tong thu|tong doanh thu|doanh thu|tong so tien|tong tien)(?: thuc (?:te|thu)| cuoi cung| thu duoc| cua (?:shop|cua hang))?(?: la| bang)?(?: bao nhieu| may)?(?: (?:dong|tien))?$/
function count(raw){
  if(!/^(?:\d{1,15}|\d{1,3}(?:\.\d{3}){1,4})$/.test(raw))return null
  return BigInt(raw.replaceAll('.',''))
}
export function salesTool(input){
  if(typeof input!=='string'||input.length>520)return null
  const source=fold(input).replace(/\bhay tinh\b/g,'tinh').replace(/[?!.]+$/,'')
  if(!/\bdon\b/.test(source)||!/\b(tong thu|doanh thu|tong (?:so )?tien)\b/.test(source))return null
  const chunks=source.split(/\s*(?:[,;?!]|\.(?!\d)|\s+(?=trong do |moi don |va \d+ don |hay tinh |tinh doanh thu |tinh tong ))\s*/).filter(Boolean)
  if(chunks.length<3||chunks.length>10)return null
  let total=null,each=null,question=false,short=false,explain=false
  const losses=new Map()
  for(const part of chunks){
    let m
    if((m=part.match(head))&&total===null){total=count(m[1]);if(total===null)return null;continue}
    if((m=part.match(price))&&each===null){each=count(m[1]);if(each===null)return null;continue}
    let amount,reason
    if((m=part.match(loss))){amount=count(m[1]);reason=m[2]}
    else if((m=part.match(lossFirst))){amount=count(m[2]);reason=m[1]}
    if(reason){
      if(amount===null||losses.has(reason))return null
      losses.set(reason,amount)
      continue
    }
    if(ask.test(part)&&!question){question=true;continue}
    if(/^(?:chi (?:ghi|tra loi|in|viet|tra ve) (?:mot |1 )?(?:con )?so(?: nguyen)?|khong can giai thich)$/.test(part)){short=true;continue}
    if(/^(?:giai thich|tinh|trinh bay)(?: bang| voi)? (?:mot |1 )?phep tinh$/.test(part)){explain=true;continue}
    return null
  }
  if(total===null||each===null||!question||(explain&&short))return null
  const canceled=[...losses.values()].reduce((a,b)=>a+b,0n)
  const via='Tính doanh thu'
  if(canceled>total)return {via,text:'Số đơn cần loại ('+canceled+') lớn hơn tổng số đơn ('+total+'). Bạn kiểm tra lại số liệu nhé.'}
  const revenue=(total-canceled)*each
  if(short)return {via,text:String(revenue)}
  const fmt=n=>n.toLocaleString('vi-VN')
  const units=losses.size?'('+[total,...losses.values()].map(fmt).join(' − ')+')':fmt(total)
  const equation=units+' × '+fmt(each)+' = **'+fmt(revenue)+' đồng**.'
  return {via,text:explain?equation:'Doanh thu từ '+fmt(total-canceled)+' đơn thành công là **'+fmt(revenue)+' đồng**.\n\n'+equation}
}
