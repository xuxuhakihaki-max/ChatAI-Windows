import {fold} from './numbers.js'

// Only the active path is considered. Never copy document snippets, links,
// alternate answers or other chats into the prompt to retrieve old facts.
function usable(q,a){
 return q?.role==='user'&&a?.role==='assistant'&&q.text&&a.text&&
  !q.failed&&!q.stopped&&!a.failed&&!a.stopped&&
  a.via!=='Trí nhớ'&&a.via!=='Câu trả lời đã học'
}
const ignore=new Set('cua toi minh ban toi tao may hay nhe voi gi la ve mot hay cho dau nhac nhung cac dung lai cung theo thi duoc ra trong nhu the nao tren va hoac o co da chi bao nhieu het khong con ghi xin luc'.split(' '))
function terms(text){
 return (fold(text).match(/[\p{L}\d]+/gu)||[]).filter(x=>!ignore.has(x)&&(x.length>1||/\d/.test(x)))
}
function rank(words,needles,phrases){
 let score=0
 const used=new Set()
 for(let i=0;i<words.length;i++){
  const word=words[i]
  if(!needles.has(word))continue
  if(!used.has(word)){
   score+=/\d/.test(word)?5:1
   used.add(word)
  }
  if(i&&phrases.has(words[i-1]+' '+word)&&!used.has(words[i-1]+' '+word)){
   score+=4
   used.add(words[i-1]+' '+word)
  }
 }
 return score
}
const safe=s=>s.replace(/^[\uDC00-\uDFFF]|[\uD800-\uDBFF]$/g,'')
function excerpt(text,max,offset=0){
 if(text.length<=max)return text
 if(max<12)return safe(text.slice(0,max))
 const available=max-6
 if(offset>0){
  const start=Math.max(0,Math.min(text.length-available,offset-Math.floor(available/3)))
  return ' … '+safe(text.slice(start,start+available))+' … '
 }
 const n=Math.ceil(available*0.62)
 return safe(text.slice(0,n))+' … '+safe(text.slice(n-available))
}
function match(text,needles,phrases){
 let score=0,offset=0
 // Overlap adjacent blocks so a term at a block boundary is still found.
 for(let i=0;i<text.length;i+=680){
  const v=rank(terms(text.slice(i,i+800)),needles,phrases)
  if(v>score){score=v;offset=i?i+280:0}
 }
 return {score,offset}
}
function fit(p,room,clean){
 const q=clean(p.q.text),a=clean(p.a.text)
 const qSize=Math.max(room-Math.min(a.length,Math.floor(room/2)),0)
 const user=excerpt(q,qSize,p.qOffset)
 const assistant=excerpt(a,room-user.length,p.aOffset)
 return [{role:'user',content:user},{role:'assistant',content:assistant}]
}
export async function contextHistory(messages,question,clean,budget,signal){
 signal?.throwIfAborted()
 const recent=[],older=[],single=[]
 const words=terms(question).slice(0,48)
 const needles=new Set(words),phrases=new Set(words.slice(1).map((w,i)=>words[i]+' '+w))
 const opening=/\b(?:dau tien|ban dau|buoi dau|luc dau|tu dau|mo dau|dau cuoc)\b/.test(fold(question))
 let earliest,ts=performance.now()
 for(let i=messages.length-1;i>0;i--){
  const a=messages[i],q=messages[i-1]
  if(!usable(q,a))continue
  const p={i,q,a}
  i--
  if(recent.length<7){recent.push(p);continue}
  if(!needles.size&&!opening)break
  // A previous web/file answer should not be pulled into an unrelated task.
  if(q.hadPhoto||q.lostFile||q.docs?.length||q.fileIDs?.length||a.refs?.length||a.lostSource||a.webStatus)continue
  if(opening)earliest=p
  if(needles.size){
   const u=match(q.text,needles,phrases),v=match(a.text,needles,phrases)
   p.score=u.score*2+v.score
   p.qOffset=u.offset;p.aOffset=v.offset
   // Repeated requests for the same detail only need one slot. Keep the
   // newest matching answer and leave room for the original statement.
   if(p.score>=4&&!older.some(x=>x.q.text===q.text)){
    older.push(p)
    older.sort((x,y)=>y.score-x.score||y.i-x.i)
    if(older.length>3)older.pop()
   }else if(p.score<4&&u.score>0&&single.length<3&&!single.some(x=>x.q.text===q.text)){
    single.push(p)
   }
  }
  if(performance.now()-ts>10){
   await new Promise(resolve=>setTimeout(resolve,0))
   signal?.throwIfAborted()
   ts=performance.now()
  }
 }
 // A single rare term, e.g. a personal name, may be the only clue.
 if(!older.length&&single.length<3)older.push(...single)
 if(earliest&&!older.includes(earliest))older.unshift(earliest)
 const chosen=[]
 let left=budget
 const add=(p,room)=>{
  if(room<80)return
  const pair=fit(p,room,clean)
  left-=pair[0].content.length+pair[1].content.length
  chosen.push({i:p.i,pair})
 }
 // Keep at least 70% of the budget free for recent turns. Short recalled
 // facts leave the balance available for the newest conversation.
 const reserve=Math.floor(budget*.30)
 for(const [index,p] of older.entries()){
  const available=reserve-(budget-left)
  add(p,Math.min(1800,Math.floor(available/(older.length-index))))
 }
 // A very long newest answer should not crowd out every other recent pair.
 for(const [index,p] of recent.entries()){
  if(left<80)break
  const keep=left<500?0:Math.min(Math.floor(left*.45),(recent.length-index-1)*440)
  const room=left-keep
  if(needles.size&&p.q.text.length+p.a.text.length>room){
   p.qOffset=match(p.q.text,needles,phrases).offset
   p.aOffset=match(p.a.text,needles,phrases).offset
  }
  add(p,room)
 }
 return chosen.sort((a,b)=>a.i-b.i).flatMap(p=>p.pair)
}
