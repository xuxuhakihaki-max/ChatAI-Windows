import {fold} from './numbers.js'
const common=/\b(tep|file|hay|trong|dua|tren|vao|ve|duoc|nao|the|cua|gi|mot|nguon|ghi|chi|moi|tra loi|tai lieu|van ban|cho toi|nay)\b/g
const tokens=s=>fold(s).replace(common,' ').match(/[a-z0-9]+(?:[-_.][a-z0-9]+)*/g)||[]
const identifiers=s=>[...new Set(tokens(s).filter(t=>t.length>=3&&/\d/.test(t)&&/[a-z-]/.test(t)))]
const seen=new WeakMap()
function chunks(file){
 if(seen.has(file))return seen.get(file)
 const result=[]
 for(const page of file.pages){
  const text=page.text.trim().normalize('NFC')
  const label=page.sheet?file.name+' · '+page.sheet:file.name
  for(let start=0;start<text.length;){
   let end=Math.min(start+740,text.length)
   if(end<text.length){
    const cut=Math.max(text.lastIndexOf('\n',end),text.lastIndexOf('. ',end))
    if(cut>=start+390)end=cut+1
    else if(text.lastIndexOf(' ',end)>start+460)end=text.lastIndexOf(' ',end)+1
   }
   const segment=text.slice(start,end).trim()
   result.push({name:label,id:file.id,page:page.n,part:result.length+1,text:segment,flat:fold(segment)})
   if(end>=text.length)break
   start=end-110
  }
 }
 seen.set(file,result)
 return result
}
function focus(hit,terms){
 const lines=hit.text.split('\n')
 if(lines.length<3)return hit.text
 const pos=lines.findIndex(line=>terms.some(k=>fold(line).includes(k)))
 return pos<0?hit.text:lines.slice(Math.max(0,pos-1),pos+3).join('\n')
}
export function evidence(q,files,history,rank,limit=6){
 if(!files.length)return []
 const grouped=files.map(chunks),all=grouped.flat()
 const question=fold(q)
 const last=history.filter(m=>m.role==='user').at(-1)?.text||''
 const relates=last&&(/\b(do|vua|tren|cu|con|ho|nay|tiep|ke tren|anh ay|ba ay|ong ay|nhom ay|nua)\b/.test(question)||question.length<50)
 const ids=identifiers(q)
 const newTerms=[...new Set(tokens(q))]
 const wantsSummary=/tom tat|y chinh|tong quan|tom luoc|khai quat|tieu de tung|outline/.test(question)
 const chosen=[]
 const put=entry=>{
  if(!entry||chosen.length>=limit||chosen.some(x=>x.id===entry.id&&x.part===entry.part))return
  chosen.push(entry)
 }
 if(wantsSummary&&!ids.length&&all.length>limit){
  for(let k=0;k<limit;k++){
   const group=grouped[k%grouped.length],index=Math.floor(k/grouped.length),total=Math.ceil((limit-k%grouped.length)/grouped.length)
   put(group[Math.round(index*(group.length-1)/Math.max(1,total-1))])
  }
 }else{
  const ranked=rank(newTerms.join(' '),all)
  const prior=relates?rank(tokens(last).slice(0,32).join(' '),all).sort((a,b)=>a.i-b.i):[]
  for(const item of ranked){
   item.score+=(prior[item.i]?.score||0)*.38
   if(ids.length)item.score+=ids.filter(k=>item.flat.includes(k)).length*50
   if(question.includes(fold(item.name)))item.score+=25
  }
  ranked.sort((a,b)=>b.score-a.score||a.i-b.i)
  for(const id of ids)put(ranked.find(x=>x.flat.includes(id)))
  if(files.length>1)for(const f of files)put(ranked.find(x=>x.id===f.id))
  const max=ranked[0]?.score||0
  for(const x of ranked){
   if(chosen.length>=limit)break
   if(max>0&&(x.score<=0||x.score<max*.18))break
   if(chosen.some(c=>c.flat===x.flat&&c.id===x.id))continue
   put(x)
  }
 }
 return chosen.map(({id,name,page,part,text,...rest})=>({id,name,page,part,text:ids.length&&!wantsSummary?focus({text},ids):text}))
}

// The same BM25 weights and Vietnamese stop words as the memory search. Only
// count terms from the question. Bound work even when the prompt is pasted code.
const stop=new Set('và về của cho là những hãy có tôi bạn được một các giúp mình em anh chị gì trong theo với như thế nào ai ơi này đó hãy nhỉ à nhé vậy có thể không phải thì cái vào đi tại đến để bao bao nhiêu'.split(' '))
function words(text){
 const all=(text.normalize('NFC').toLowerCase().match(/[\p{L}\p{N}]+/gu)||[]).filter(w=>!stop.has(w)).map(fold)
 const n=all.length
 for(let i=1;i<n;i++)all.push(all[i-1]+' '+all[i])
 return all
}
export function rankChunks(query,items){
 const terms=new Set(words(query).slice(0,512))
 const df=new Map()
 const rows=items.map(row=>{
  const tokens=words(row.text),tf=new Map()
  for(const t of tokens)if(terms.has(t))tf.set(t,(tf.get(t)||0)+1)
  for(const t of tf.keys())df.set(t,(df.get(t)||0)+1)
  return {row,tf,n:tokens.length}
 })
 const mean=rows.reduce((sum,r)=>sum+r.n,0)/rows.length||1
 return rows.map(({row,tf,n},i)=>{
  let score=0
  for(const [t,count] of tf){
   const inv=Math.log(1+(items.length-df.get(t)+.5)/(df.get(t)+.5))
   score+=inv*(t.includes(' ')?1.7:1)*count*2.2/(count+1.2*(.28+.72*n/mean))
  }
  return {...row,i,score}
 }).sort((a,b)=>b.score-a.score||a.i-b.i)
}
