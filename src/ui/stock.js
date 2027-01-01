import {fold} from './numbers.js'

// Replay only consecutive user statements in this chat. No hidden database or
// assistant-authored quantities. A fresh initial balance always starts a new ledger.
const label='([a-z][a-z0-9]{0,7})'
const count='(\\d{1,15})'
const unit='(?: (cai|mon|hop|chiec|san pham|kien|bao|thung|kg|quyen|cuon|goi|bo|chai))?'
const start=new RegExp('^(?:(?:du lieu |ton kho |so lieu )?ban dau[: ]+|luc dau[: ]+)?(?:o )?kho '+label+' (?:dang |con )?(?:co |ton )?'+count+unit+'(?: va |, (?:va )?|; )kho '+label+' (?:dang |con )?(?:co |ton )?'+count+unit+'$')
const from=new RegExp('^(?:tu )?(?:kho )?'+label+' (?:chuyen|gui) '+count+unit+' (?:sang|cho|den|qua|toi) (?:kho )?'+label+'$')
const to=new RegExp('^chuyen '+count+unit+' tu (?:kho )?'+label+' (?:sang|cho|den|qua|toi) (?:kho )?'+label+'$')
const delta=new RegExp('^(?:kho )?'+label+' (nhap|xuat|ban|nhan|them|bot)(?: them| di| ra| vao)? '+count+unit+'$')
const units={cai:'cái',mon:'món',hop:'hộp',chiec:'chiếc',sanpham:'sản phẩm',kien:'kiện',bao:'bao',thung:'thùng',kg:'kg',quyen:'quyển',cuon:'cuốn',goi:'gói',bo:'bộ',chai:'chai'}
function clauses(input){
  return fold(input).replace(/^\s*(?:du lieu|so lieu) ban dau[:,] */,'ban dau ')
    .replace(/[\s.!?]+$/,'')
    .replace(/(?:, |; | va | )(?=(?:sau do|tiep theo|roi |tu (?:kho )?[a-z0-9]+ chuyen |chuyen \d+(?: \w+)? tu |tong (?:hai|2) kho|chi tra loi so))/g,'. ')
    .split(/[.?!]\s*/).map(s=>s.trim().replace(/^(?:sau do|tiep theo|roi|bay gio|hien tai)(?:[, ]+|$)/,'')).filter(Boolean)
}
function opening(s){
  const m=start.exec(s)
  if(!m||m[1]===m[4]||(m[3]&&m[6]&&m[3]!==m[6]))return null
  return {balances:new Map([[m[1],BigInt(m[2])],[m[4],BigInt(m[5])]]),unit:m[3]||m[6]||''}
}
function modify(book,clause){
  const b=book.balances
  let m,src,dst,raw,u
  if((m=from.exec(clause)))[,src,raw,u,dst]=m
  else if((m=to.exec(clause)))[,raw,u,src,dst]=m
  else if((m=delta.exec(clause))){
    if(['xuat','ban','bot'].includes(m[2]))src=m[1]
    else dst=m[1]
    raw=m[3];u=m[4]
  }else return false
  if(src===dst||src&&!b.has(src)||dst&&!b.has(dst)||u&&book.unit&&book.unit!==u)return false
  if(!book.unit&&u)book.unit=u
  const n=BigInt(raw)
  if(src&&n>b.get(src))return {src,n}
  if(src)b.set(src,b.get(src)-n)
  if(dst)b.set(dst,b.get(dst)+n)
  return true
}
function query(s,keys){
  if(/^(?:ca )?(?:2|hai) kho (?:luc nay |bay gio )?(?:con |co )?(?:tong cong |tat ca )?bao nhieu(?: cai| mon| san pham)?$/.test(s))return 'total'
  const prefix='(?:(?:hay |cho biet |tinh |tra loi |cho toi biet )*)'
  if(new RegExp('^'+prefix+'(?:(?:tong(?: cong| so luong| so hang)? (?:cua |o )?(?:ca )?(?:2 |hai |cac )?kho)|(?:(?:ca )?(?:2|hai) kho (?:con |co )?(?:tong cong |tat ca )?))(?: (?:luc nay|hien tai|bay gio))?(?: (?:la|con|co|bang))?(?: (?:bao nhieu|may))?(?: (?:cai|mon|san pham))?$').test(s))return 'total'
  const pair=s.match(/^(?:(?:tra loi|tinh|cho biet) )?(?:so (?:luong )?)?(?:con lai|ton kho|ton)(?: (?:o|tai|cua))? (?:kho )?([a-z0-9]+) va (?:kho )?([a-z0-9]+)$/)
  if(pair&&keys.includes(pair[1])&&keys.includes(pair[2])&&pair[1]!==pair[2])return [pair[1],pair[2]]
  if(/^(?:(?:moi|tung) kho (?:con|co) (?:lai )?bao nhieu|so con lai o moi kho|ton kho tung kho|con lai bao nhieu o moi kho)(?: cai| mon| san pham)?$/.test(s))return keys
  const single=s.match(/^(?:vay )?(?:kho )?([a-z0-9]+) (?:luc nay |hien tai )?(?:con|co) (?:lai )?(?:bao nhieu|may)(?: cai| mon| san pham)?$/)
  return single&&keys.includes(single[1])?[single[1]]:null
}
function apply(parts,book){
  let target=null,short=false,moves=0
  for(const line of parts){
    if(/^(?:chi (?:ghi|tra loi|viet|in|tra ve) (?:mot |1 )?(?:con )?so(?: nguyen)?|chi (?:ghi|tra loi) ket qua)$/.test(line)){short=true;continue}
    const request=query(line,[...book.balances.keys()])
    if(request){if(target)return null;target=request;continue}
    if(target)return null
    const ok=modify(book,line)
    if(!ok)return null
    if(ok!==true)return {problem:ok}
    moves++
  }
  return target||moves?{target:target||[...book.balances.keys()],short}:null
}
function prior(history){
  const turns=[]
  for(let i=history.length-1;i>=1&&turns.length<24;i-=2){
    const a=history[i],q=history[i-1]
    if(a.role!=='assistant'||a.failed||a.stopped||q.role!=='user'||q.docs?.length||q.hadPhoto||typeof q.text!=='string'||q.text.length>640)return null
    const list=clauses(q.text)
    const book=opening(list[0])
    if(book){
      turns.unshift(list.slice(1))
      for(const previous of turns){
        if(!previous.length)continue
        const res=apply(previous,book)
        if(!res||res.problem)return null
      }
      return book
    }
    turns.unshift(list)
  }
  return null
}
export function stockTool(input,history=[]){
  if(typeof input!=='string'||input.length>640||!/\bkho\b/i.test(input))return null
  const parts=clauses(input)
  let book=opening(parts[0])
  if(book)parts.shift()
  else book=prior(history)
  if(!book||!parts.length)return null
  const res=apply(parts,book)
  if(!res)return null
  const via='Tính tồn kho',b=book.balances
  if(res.problem){
    const {src,n}=res.problem
    return {via,text:'Kho '+src.toUpperCase()+' chỉ còn '+b.get(src)+', không đủ để xuất '+n+'. Bạn kiểm tra lại số lượng nhé.'}
  }
  const suffix=book.unit?' '+units[book.unit.replace(' ','')]:''
  const keys=[...b.keys()]
  const list=res.target==='total'?keys:res.target
  const total=[...b.values()].reduce((x,y)=>x+y,0n)
  if(res.short)return {via,text:res.target==='total'?String(total):list.map(k=>String(b.get(k))).join(' ')}
  const text=list.map(k=>'Kho '+k.toUpperCase()+' còn **'+b.get(k)+suffix+'**.').join(' ')
  return {via,text:res.target==='total'?text+'\n\nTổng hai kho là **'+total+suffix+'**.':text}
}
