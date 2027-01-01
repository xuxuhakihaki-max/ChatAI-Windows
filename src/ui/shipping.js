import {fold} from './numbers.js'

// Restrict this tool to explicit rules. Never interpolate instructions or model output.
const money = String.raw`(\d{1,3}(?:[. ]\d{3}){1,4}|\d{1,14})(?: ?(?:dong|vnd|d|₫))?`
const fee = '(?:(?:phi(?: (?:ship|van chuyen|giao hang))?|tra ve|tinh phi|thu phi) ?)?(?:la |bang |: )?(?:'+money+'|(mien phi(?: (?:van chuyen|giao hang|ship))?))'
const comparison = '(tu |>= ?|> ?|lon hon hoac bang |it nhat |tren |lon hon )'+money+'(?: (tro len))?'
const first = new RegExp('^(?:neu )?(?:(?:tong(?: gia tri)?|gia tri) )?(?:don(?: hang)? |hoa don |tong tien |tong |so tien )?'+comparison+' +(?:thi )?'+fee+'$')
const fallback = new RegExp('^(?:con lai|nguoc lai|neu khong|cac don khac|duoi muc do|truong hop khac) +(?:thi )?'+fee+'$')
const number = s => s===undefined?0:Number(s.replace(/[. ]/g,''))
const forbid = new Set(('arguments eval await break case catch class const continue debugger default delete do else enum export extends false finally for function if implements import in instanceof interface let new null package private protected public return static super switch this throw true try typeof var void while with yield console print process require prompt readline globalThis').split(' '))
function parseTask(input){
  if(typeof input!=='string'||input.length>650||/[{}<\x60]/.test(input))return null
  const cleaned=input.normalize('NFC').trim().replace(/\s+/g,' ')
  const f=fold(cleaned)
  if(!/\b(?:phiship|phivanchuyen|phi|ship|mien phi)\b/.test(f))return null
  const start=/^(?:(?:hay|giup (?:minh|toi)) )?(?:viet|tao|lap|cho (?:minh|toi)) (?:mot |1 )?ham (?:javascript|js) (?:co ten (?:la )?|ten (?:la )?)?([a-z_$][a-z0-9_$]{0,44})(?=[\s.(,:])/i.exec(f)
  if(!start)return null
  const prefix=cleaned.slice(0,start[0].length)
  if(fold(prefix)!==start[0])return null
  const name=prefix.slice(-start[1].length)
  if(!/^[A-Za-z_$][\w$]{0,44}$/.test(name)||forbid.has(name))return null
  let rest=cleaned.slice(prefix.length)
  const param=/^\s*\(\s*([A-Za-z_$][\w$]{0,44})\s*\)/.exec(rest)
  if(param)rest=rest.slice(param[0].length)
  const arg=param?.[1]||'tongDon'
  if(name===arg||forbid.has(arg))return null
  const q=fold(rest).replace(/^[.,: ]+/,'').replace(/[.?! ]+$/,'').replace(/, *(?=thi |phi |mien phi)/g,' ')
  const clauses=q.split(/(?:[;,]|\.(?!\d)|\s+(?=con lai\b|nguoc lai\b|neu khong\b))\s*/).map(s=>s.trim()).filter(Boolean)
  const tiers=[]
  let otherwise=null,tests=false,plain=false
  for(const clause of clauses){
    if(/^(?:(?:hay )?(?:viet|them|kem|cho|tao)(?: them)? )?(?:3|ba) (?:bai |ca |truong hop )?(?:kiem thu|test|test case)(?: (?:o |tai )?(?:gia tri )?bien)?$/.test(clause)){tests=true;continue}
    if(/^(?:(?:chu y|luu y) (?:gia tri )?bien|tra ve (?:kieu )?so(?: nguyen)?|khong in(?: ra)?|chi (?:tra ve|viet|dua) (?:ma|code))$/.test(clause)){
      if(clause.startsWith('chi '))plain=true
      continue
    }
    if(otherwise!==null)return null
    const other=clause.match(fallback)
    if(other){otherwise=number(other[1]);continue}
    const m=first.exec(clause)
    if(!m)return null
    const strict=['>','tren','lon hon'].includes(m[1].trim())
    const limit=number(m[2]),value=number(m[4])
    if((strict&&m[3])||!Number.isSafeInteger(limit)||limit<=0||!Number.isSafeInteger(value))return null
    tiers.push({limit,strict,min:limit+Number(strict),value})
  }
  if(!tiers.length||tiers.length>4||otherwise===null||!Number.isSafeInteger(otherwise))return null
  if(tiers.some((r,i)=>i>0&&r.min>=tiers[i-1].min))return null
  return {name,arg,tiers,otherwise,tests,plain}
}
export function shippingTool(input){
  const rule=parseTask(input)
  if(!rule)return null
  const {name,arg,tiers,otherwise,tests,plain}=rule
  const lines=['function '+name+'('+arg+') {']
  for(const t of tiers)lines.push('  if ('+arg+(t.strict?' > ':' >= ')+t.limit+') return '+t.value+';')
  lines.push('  return '+otherwise+';','}')
  if(tests){
    const middle=tiers[0].limit
    lines.push('')
    for(const n of [middle-1,middle,middle+1]){
      const expected=tiers.find(t=>n>=t.min)?.value??otherwise
      lines.push('console.assert('+name+'('+n+') === '+expected+', "Sai ở tổng đơn '+n+'");')
    }
  }
  const t=tiers[0]
  const desc=tiers.length>1?'Các mốc được xét từ cao xuống thấp. Gặp điều kiện đúng đầu tiên, hàm trả về phí ngay.':'Với đơn '+(t.strict?'trên ':'từ ')+t.limit.toLocaleString('vi-VN')+' đồng'+(t.strict?'':' trở lên')+', hàm trả về '+t.value.toLocaleString('vi-VN')+' đồng.'
  const note=tests?' Ba lệnh `console.assert` kiểm tra ngay dưới mốc, đúng mốc và ngay trên mốc cao nhất. Nếu cả ba đều đúng, chúng không in gì.':''
  return {via:'Quy tắc phí vận chuyển',text:'```javascript\n'+lines.join('\n')+'\n```'+(plain?'':'\n\n'+desc+note)}
}
