import Decimal from 'decimal.js'
export const Dec=Decimal.clone({precision:60,rounding:Decimal.ROUND_HALF_UP})
export const fold=s=>String(s).toLowerCase().normalize('NFD').replace(/[\u0300-\u036f]/g,'').replace(/đ/g,'d').replace(/\s+/g,' ').trim()
export function pretty(n,digits=12){
 const v=new Dec(n),[whole,rest]=v.toFixed(digits).split('.')
 const decimal=rest?.replace(/0+$/,'')
 return whole.replace(/\B(?=(\d{3})+(?!\d))/g,'.')+(decimal?','+decimal:'')
}
const dec=s=>new Dec(s.replace(',','.'))
const viPrice=s=>s.match(/^[1-9]\d{0,2}(?:\.\d{3})+(?:,\d+)?$/)?dec(s.replaceAll('.','')):dec(s)
const digits='(\\d{1,15}(?:[.,]\\d{1,8})?)',money='(\\d{1,3}(?:\\.\\d{3}){1,4}(?:,\\d{1,3})?|\\d{1,15}(?:[.,]\\d{1,6})?)',unit='(?: ?(?:dong|vnd|d|₫))?'
function duration(q,short){
 const pair=q.match(/^(?:chuyen |doi )?((?:\d{1,14}\s*(?:ngay|gio|tieng|phut|giay|h|p|s)\s*)+)(?:la |bang |ra |sang |thanh )?(?:(?:bao nhieu|may) )?((?:ngay|gio|tieng|phut|giay)(?:,? (?:va )?(?:ngay|gio|tieng|phut|giay))*)$/)
 if(!pair)return null
 const units={ngay:[86400n,'ngày'],gio:[3600n,'giờ'],phut:[60n,'phút'],giay:[1n,'giây']}
 const names={s:'giay',p:'phut',h:'gio',tieng:'gio'}
 let value=0n
 for(const [m,num,k] of pair[1].matchAll(/(\d+)\s*([a-z]+)/g)){
  const u=units[names[k]||k]
  if(!u)return null
  value+=BigInt(num)*u[0]
 }
 const targets=pair[2].replace(/,| va/g,'').split(' ').map(v=>units[names[v]||v])
 if(!targets.length||targets.some((u,i)=>i&&u[0]>=targets[i-1][0]))return null
 let left=value
 const parts=targets.map(([d,label])=>{const x=left/d;left%=d;return x.toLocaleString('vi-VN')+' '+label})
 const scaled=dec(value.toString()).div(targets.at(-1)[0].toString())
 if(left&&targets.length===1){
  const approx=scaled.dp()>10?'≈ ':''
  return approx+pretty(scaled,10)+(short?'':' '+targets[0][1])
 }
 if(left){
  for(const [d,label] of Object.values(units))if(left>=d){parts.push((left/d)+' '+label);left%=d}
 }
 return short&&targets.length===1?pretty(scaled):parts.join(' ')
}
function linear(q,short){
 const expr=q.replace(/^(?:giai |tim x )?(?:phuong trinh |pt )?:? */,'').replace(/ /g,'')
 if(!expr.includes('x')||expr.split('=').length!==2||!expr.match(/^[+\-0-9*.,x=]+$/))return null
 function side(s){
  let a=new Dec(0),b=new Dec(0)
  const terms=s.match(/[+-]?[^+-]+/g)
  if(!terms||terms.join('')!==s)return null
  for(const term of terms){
   if(/^[+-]?(?:\d{1,12}(?:[.,]\d{1,8})?\*?)?x$/.test(term)){
    let t=term.slice(0,-1).replace('*','')
    a=a.add(dec(/^[+-]?$/.test(t)?t+'1':t))
   }else if(/^[+-]?\d{1,12}(?:[.,]\d{1,8})?$/.test(term))b=b.add(dec(term))
   else return null
  }
  return [a,b]
 }
 const [l,r]=expr.split('=').map(side)
 if(!l||!r)return null
 const a=l[0].sub(r[0]),b=r[1].sub(l[1])
 if(a.isZero())return b.isZero()?'Phương trình đúng với mọi giá trị của x.':'Phương trình vô nghiệm.'
 const x=b.div(a),number=pretty(x)
 const solution=x.dp()>12?'('+pretty(b)+') / ('+pretty(a)+') ≈ '+pretty(x):number
 return short?solution:'**x = '+solution+'**\n\nGom các hạng tử cùng loại, ta được '+pretty(a)+'x = '+pretty(b)+'. Chia hai vế cho '+pretty(a)+'.'
}
function rate(q,short){
 const m=q.match(new RegExp('^(?:(giam|tang)(?: gia)? )?'+digits+' ?% (?:cua |tren |cho |tu )?'+money+unit+'(?: (?:thi |roi )?(?:con|tra|phai tra|la|bang|duoc|gia con)(?: lai)? (?:bao nhieu|may)(?: tien| dong)?)?$'))
 const r=q.match(new RegExp('^(?:gia )?'+money+unit+' (?:duoc |sau khi )?(giam|tang)(?: gia)? '+digits+' ?%(?: (?:thi |roi )?(?:con|tra|phai tra|la|bang|duoc|gia con)(?: lai)? (?:bao nhieu|may)(?: tien| dong)?)?$'))
 const p=q.match(new RegExp('^'+money+unit+' (?:chiem|la|bang) (?:bao nhieu|may) (?:phan tram|%)(?: cua| tren)? '+money+unit+'$'))
 const moneyUnit=/(?:\d| )(?:(?:dong|vnd|d)\b|₫)/.test(q)?' đồng':''
 if(p){
  const a=viPrice(p[1]),b=viPrice(p[2])
  if(b.isZero())return 'Không thể tính tỷ lệ với mẫu số bằng 0.'
  const pct=a.mul(100).div(b),v=(pct.dp()>8?'≈ ':'')+pretty(pct,8)+'%'
  return short?v:'**'+v+'**\n\nCách tính là '+pretty(a)+' ÷ '+pretty(b)+' × 100%.'
 }
 if(!r&&!m)return null
 const dir=m?m[1]:r[2],pct=dec(m?m[2]:r[3]),amount=viPrice(m?m[3]:r[1])
 const part=amount.mul(pct).div(100),end=dir==='giam'?amount.sub(part):dir==='tang'?amount.add(part):part
 if(short)return pretty(end)
 const verb=dir==='giam'?'Sau khi giảm ':dir==='tang'?'Sau khi tăng ':''
 const calc=dir?pretty(amount)+' '+(dir==='giam'?'−':'+')+' '+pretty(part)+' = '+pretty(end):pretty(amount)+' × '+pretty(pct)+' ÷ 100 = '+pretty(end)
 return verb+pretty(pct)+'% của '+pretty(amount)+moneyUnit+(dir?', kết quả là ':' là ')+'**'+pretty(end)+moneyUnit+'**.\n\n'+calc+'.'
}
export function calculate(input){
 if(input.length>260)return null
 let q=fold(input).replace(/[?!.]+$/,'').replace(/^(?:hay |giup (?:minh|toi) )?(?:tinh(?: giup (?:minh|toi))?[: ]+)?/,'').replace(/phan tram/g,'%').trim()
 const only=/[,. ]+chi (?:ghi|viet|tra loi|in)(?: ra)?(?: mot| 1)? (?:ket qua|gia tri(?: cua x)?|con so|so|dap an)(?: thoi)?$/
 const short=only.test(q)
 q=q.replace(only,'').trim().replace(/−/g,'-')
 try{
  const answer=rate(q,short)||duration(q,short)||linear(q,short)
  if(answer)return {via:'Máy tính',text:answer}
 }catch{}
 return null
}
