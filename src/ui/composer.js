// The composer is ephemeral and tab-local. Do not mix it with durable
// notebooks, send it to the model, or duplicate file bodies in storage.
const name='chatai-composer-v1'
const resume='pc-resume'
const maxLength=64000
export function rememberChat(id){
 try{
  if(id)sessionStorage.setItem(resume,id)
  else sessionStorage.removeItem(resume)
  return true
 }catch{return false}
}
export function resumeChat(){
 try{
  const id=sessionStorage.getItem(resume)
  sessionStorage.removeItem(resume)
  return id
 }catch{return null}
}
export function composerEntry(text,ids,project='',unsupported=false){
 return {text,ids:ids.slice(0,3),project,unsupported:!!unsupported}
}
export function recoverComposers(profile){
 const entries=new Map()
 try{
  const data=JSON.parse(sessionStorage.getItem(name))
  if(!data)return entries
  if(data.epoch!==(profile.composerEpoch||'')||!Array.isArray(data.items)){
   sessionStorage.removeItem(name)
   return entries
  }
  const chats=new Set(profile.chats.map(v=>v.id))
  const files=new Set(profile.files.map(v=>v.id))
  for(const [id,row] of data.items){
   if(id!==''&&!chats.has(id))continue
   if(id===''&&row?.project&&!profile.projects?.some(v=>v.id===row.project))continue
   if(typeof row?.text!=='string'||!row.text||row.text.length>maxLength||!Array.isArray(row.ids))continue
   const ids=row.ids.filter(v=>files.has(v))
   entries.set(id,composerEntry(row.text,ids,row.project,row.unsupported||ids.length!==row.ids.length))
  }
 }catch{}
 return entries
}
export function saveComposers(profile,inactive,activeID,entry){
 const items=new Map(inactive)
 if(entry?.text)items.set(activeID,entry)
 else if(activeID!=null)items.delete(activeID)
 try{
  if(!items.size){sessionStorage.removeItem(name);return true}
  const valid=[]
  for(const [id,row] of items){
   if(row.text.length>maxLength)continue
   valid.push([id,composerEntry(row.text,row.ids,row.project,row.unsupported)])
  }
  sessionStorage.setItem(name,JSON.stringify({epoch:profile.composerEpoch||'',items:valid}))
  return valid.length===items.size
 }catch{
  // Avoid restoring an older, already sent question on a quota failure.
  try{sessionStorage.removeItem(name)}catch{}
  return false
 }
}
