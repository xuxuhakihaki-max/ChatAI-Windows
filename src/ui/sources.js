import {webSourceInfo} from './web.js'
// Source numbers refer to the excerpts that went into that answer. Removing a
// document erases its saved excerpts, but must never relabel the others.
export function sourceNumber(ref,index){
 return ref.sourceNo??index+1
}
export function validNumbers(refs){
 if(!Array.isArray(refs))return false
 let last=0
 for(let i=0;i<refs.length;i++){
  if(!refs[i]||typeof refs[i]!=='object')return false
  const n=sourceNumber(refs[i],i)
  if(!Number.isSafeInteger(n)||n<=last||n>9999)return false
  last=n
 }
 return true
}
export function stripSources(item,id){
 if(!item?.refs?.some(r=>r.id===id))return item
 return {...item,lostSource:true,refs:item.refs.flatMap((ref,index)=>
   ref.id===id?[]:[{...ref,sourceNo:sourceNumber(ref,index)}])}
}

// Only decorate reference markers in sanitized prose after a completed turn.
// This checks that an excerpt exists, not whether a claim is true.
export function sourceMarkers(text,web=false){
 const matches=[]
 for(const match of text.matchAll(/\[(\d{1,5}(?:\s*[,;]\s*\d{1,5}){0,10})\]/g)){
  const start=match.index,end=start+match[0].length
  if(!web&&/[A-Za-z0-9_$\\]/.test(text[start-1]||'')&&
      !/(?:nguồn|nguon|source)$/i.test(text.slice(Math.max(0,start-6),start)))continue
  if(text[end]==='(')continue
  matches.push({start,end,raw:match[0],numbers:match[1].split(/[,;]\s*/).map(n=>n.trim())})
 }
 return matches
}
export function decorateSources(root,refs,deleted){
 if(!refs?.length&&!deleted)return
 const available=new Map((refs||[]).map((ref,i)=>[String(sourceNumber(ref,i)),ref]))
 const web=new Map([...available].map(([n,ref])=>[n,webSourceInfo(ref)]).filter(([,info])=>info))
 const missing=new Set(),nodes=[]
 const walker=document.createTreeWalker(root,NodeFilter.SHOW_TEXT)
 while(walker.nextNode()){
  const node=walker.currentNode
  if(node.data.includes('[')&&!node.parentElement?.closest('code,pre,a,button'))nodes.push(node)
 }
 let count=0
 for(const node of nodes){
  const chunks=sourceMarkers(node.data,web.size>0)
  if(!chunks.length)continue
  const content=document.createDocumentFragment()
  let last=0
  for(const {start,end,numbers,raw} of chunks){
   content.append(node.data.slice(last,start))
   last=end
   const invalid=numbers.filter(n=>!available.has(n))
   for(const n of invalid)missing.add(n)
   // Bound the number of elements produced by very repetitive completions.
   if(count+numbers.length>150){content.append(raw);continue}
   count+=numbers.length
   if(invalid.length){
    const span=document.createElement('span')
    span.className='missing-cite'
    span.textContent=raw
    span.title='Số nguồn không khớp với danh sách trích đoạn.'
    content.append(span)
   }else{
    for(const n of numbers){
     if(web.has(n)){
      const {site,title,href}=web.get(n)
      const link=document.createElement('a')
      link.className='inline-cite web-cite'
      link.href=href;link.rel='noopener noreferrer';link.target='_blank'
      link.title=title;link.setAttribute('aria-label','Nguồn '+n+' · '+title+' · Mở trong thẻ mới')
      link.textContent=site.length<=26?site:n
      content.append(link)
      continue
     }
     const button=document.createElement('button')
     button.type='button';button.dataset.cite=n
     button.className='inline-cite'
     button.textContent='['+n+']'
     button.title='Xem nguồn '+n+' · '+available.get(n).name
     button.setAttribute('aria-label',button.title)
     content.append(button)
    }
   }
  }
  content.append(node.data.slice(last))
  node.replaceWith(content)
 }
 if(missing.size||deleted){
  const notice=document.createElement('p')
  notice.className='citation-note'
  notice.setAttribute('role','note')
  const list=[...missing].slice(0,6).map(n=>'['+n+']').join(', ')+(missing.size>6?'…':'')
  notice.textContent=(deleted?'Một số trích đoạn đã bị xóa. ':'')+
   (missing.size?'Không có nguồn '+list+' trong danh sách của lượt này. '+(available.size?'Hãy đối chiếu với trích đoạn bên dưới.':'Hãy kiểm tra lại tài liệu gốc.'):'')
  root.append(notice)
 }
}
