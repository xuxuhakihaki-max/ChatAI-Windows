// One writer per page, atomic compare-and-set across pages. Keep the original
// chatai-personal-v1 / books / user storage contract. Never persist a temporary draft.
function revision(v){
  const n=v?.rev??0
  if(!Number.isSafeInteger(n)||n<0||n===Number.MAX_SAFE_INTEGER)throw Error('CORRUPT')
  return n
}
async function write(db,change){
  const tx=db.transaction('books','readwrite')
  const done=tx.done
  // A failed request also rejects tx.done. Consume both rejections.
  done.catch(()=>{})
  try{
    const current=await tx.store.get('user')
    const next=change(current)
    if(next){
      await tx.store.put(next,'user')
    }
    await done
    return next
  }catch(e){
    try{tx.abort()}catch{}
    await done.catch(()=>{})
    throw e
  }
}
export function putRevision(db,value,expected){
  return write(db,current=>{
    if(revision(current)!==expected)throw Error('CONFLICT')
    return {...value,rev:expected+1}
  })
}
export function prepareNotebook(draft,previous){
  const next={...draft,title:draft.title.trim(),ts:Date.now()}
  const history=previous?.history||draft.history||[]
  const updated=previous&&['text','lang','stdin','title'].some(k=>(previous[k]??'')!==(next[k]??''))
  const base=updated?[{text:previous.text,lang:previous.lang,ts:previous.ts,title:previous.title,stdin:previous.stdin??''},...history]:history
  return {...next,history:base.slice(0,6)}
}
export function fromVersion(version,doc){
  return {lang:version.lang,text:version.text,title:version.title??doc.title,stdin:version.stdin??doc.stdin??''}
}
export function acceptProposal(doc,preview,apply){
  if(!apply)return doc
  if(typeof preview?.merged!=='string'||preview.merged.length>100000||preview.base!==doc.text)throw Error('STALE_PROPOSAL')
  return {...doc,text:preview.merged}
}

function sameNonDraftData(a,b){
  // Compare only when the base revision is stale. Never silently restore removed
  // chats, projects, source references or memory after a concurrent import/clear.
  const withoutDrafts=({notebooks,rev,...rest})=>JSON.stringify(rest)
  return withoutDrafts(a)===withoutDrafts(b)
}
export async function writeNotebook(db,base,next,previous,{temporary=false,copy=false}={}){
  if(temporary)return {status:'temporary'}
  if(!base||!next?.id||!next?.title?.trim())return {status:'invalid'}
  try{
    const value=await write(db,raw=>{
      if(!raw&&revision(base)!==0)throw Error('STALE')
      const persisted=raw??base
      if(revision(persisted)!==revision(base)&&!sameNonDraftData(persisted,base))throw Error('STALE')
      const notebooks=persisted.notebooks??[]
      const current=notebooks.find(x=>x.id===next.id)
      if(copy&&current)throw Error('CONFLICT')
      if(!copy&&JSON.stringify(current??null)!==JSON.stringify(previous??null))throw Error('CONFLICT')
      // If another tab removed the original, require explicit Save as copy.
      return {...persisted,notebooks:[next,...notebooks.filter(x=>x.id!==next.id)],rev:revision(persisted)+1}
    })
    return {status:'saved',value}
  }catch(e){
    if(e?.message==='CONFLICT')return {status:'conflict'}
    if(e?.message==='STALE')return {status:'stale'}
    return {status:e?.name==='QuotaExceededError'?'quota':'failed'}
  }
}
export function duplicateNotebook(doc){
  return {...doc,id:crypto.randomUUID(),title:(doc.title.trim().slice(0,73)+' · Bản riêng').trim(),tag:''}
}

// Whole-vault replacements use a separate durable path. A failed restore or
// clear must leave the current in-memory state available for export and retry.
export async function replaceVault(db,base,patch){
  const next={...base,...patch}
  if(patch.chats==null||patch.notebooks==null)throw Error('INVALID_RESTORE')
  return putRevision(db,next,revision(base))
}
