const {test}=require('node:test')
const assert=require('node:assert/strict')
require('fake-indexeddb/auto')
const {openDB}=require('idb')
const bundle=import('../../app/plus.js')
async function fixture(t){
  const name='test-'+crypto.randomUUID()
  const open=()=>openDB(name,1,{upgrade(d){d.createObjectStore('books');d.createObjectStore('weights')}})
  const a=await open(), b=await open()
  t.after(()=>{a.close();b.close();indexedDB.deleteDatabase(name)})
  const user={v:1,rev:0,chats:[],memory:[],files:[],projects:[],notebooks:[],guidance:'',options:{model:'pc',dark:true}}
  return {a,b,user,load:()=>a.get('books','user')}
}
const legacy={v:1,rev:10,options:{learn:true,style:'normal'},chats:[{id:'one',title:'Học JS',ts:1,pinned:true,project:'x',messages:[{id:'m1',text:'Ví dụ',role:'user',ts:1,docs:['a.txt']},{id:'m2',role:'assistant',text:'Trả lời',ts:2}],docs:['f']}],files:[{id:'f',name:'a.txt',ext:'txt',ts:1,length:2,pages:[{n:1,text:'Lô'}]}],memory:[{id:'mem',ts:1,key:'Bài học',text:'test',kind:'note'}],projects:[{id:'x',name:'Dự án A',prompt:'JS'}],guidance:'Giải thích ngắn.'}
test('legacy 1.1 restore preserves 1.2 drafts and settings',async t=>{
  const {a,user,load}=await fixture(t)
  const {restoreData,newPage,writeNotebook,replaceVault}=await bundle
  const doc=newPage('python','print(12)','Mẫu')
  doc.history=[{text:'print(11)',ts:1,lang:'python'}]
  const first=await writeNotebook(a,user,doc,null)
  const before=structuredClone(first.value)
  const {value,legacy:isOld}=restoreData(legacy,first.value)
  assert.equal(isOld,true)
  const restored=await replaceVault(a,first.value,value)
  assert.equal(restored.rev,2)
  assert.deepEqual(restored.notebooks,[doc])
  assert.deepEqual(restored.chats,legacy.chats)
  assert.deepEqual(restored.files,legacy.files)
  assert.deepEqual(restored.memory,legacy.memory)
  assert.deepEqual(restored.options,user.options)
  assert.deepEqual(first.value,before)
  assert.deepEqual(await load(),restored)
  assert.equal(restoreData({...legacy,notebooks:[]},restored).legacy,false)
  assert.deepEqual(restoreData({...legacy,notebooks:[]},restored).value.notebooks,[])
})
test('two independent connections cannot silently overwrite a shared draft',async t=>{
  const {a,b,user,load}=await fixture(t)
  const {newPage,writeNotebook,prepareNotebook,duplicateNotebook}=await bundle
  const original=newPage('javascript','0','Bài tập')
  original.tag='message-1'
  const base=(await writeNotebook(a,user,original,null)).value
  const originalB=await b.get('books','user')
  const edits=['từ A','từ B'].map(text=>prepareNotebook({...original,text},original))
  const results=await Promise.all([writeNotebook(a,base,edits[0],original),writeNotebook(b,originalB,edits[1],original)])
  assert.deepEqual(results.map(x=>x.status).sort(),['conflict','saved'])
  const loser=results.findIndex(x=>x.status==='conflict'),winner=1-loser
  const snapshot=await load()
  assert.equal(snapshot.rev,2)
  assert.equal(snapshot.notebooks[0].text,edits[winner].text)
  const safe=duplicateNotebook(edits[loser])
  assert.equal(safe.tag,'')
  assert.notEqual(safe.id,original.id)
  const copied=await writeNotebook(b,base,safe,original,{copy:true})
  assert.equal(copied.status,'saved')
  assert.equal(copied.value.rev,3)
  assert.equal(copied.value.notebooks.length,2)
  assert.equal(copied.value.notebooks[0].history[0].text,'0')
  assert.deepEqual(new Set(copied.value.notebooks.map(x=>x.text)),new Set(['từ A','từ B']))
})
test('different drafts merge, deleted draft is not resurrected, external change is safe',async t=>{
  const {a,b,user,load}=await fixture(t)
  const {newPage,writeNotebook,putRevision,replaceVault}=await bundle
  const d=newPage('text','hello'), second=newPage('python','print("hello")')
  const first=await writeNotebook(a,user,d,null)
  const own=await writeNotebook(b,user,second,null)
  assert.equal(own.status,'saved')
  assert.equal(own.value.notebooks.length,2)
  const gone=await putRevision(a,{...own.value,notebooks:[second]},2)
  assert.equal((await writeNotebook(b,first.value,{...d,text:'older'},d)).status,'conflict')
  await replaceVault(a,gone,{...legacy,notebooks:[],guidance:'thay đổi'})
  const result=await writeNotebook(b,own.value,{...second,text:'new'},second)
  assert.equal(result.status,'stale')
  assert.equal((await load()).guidance,'thay đổi')
  assert.deepEqual((await load()).notebooks,[])
})
test('failed puts do not change storage, retry only commits once',async t=>{
  const {a,user,load}=await fixture(t)
  const {newPage,writeNotebook,putRevision}=await bundle
  const doc=newPage('markdown','nháp')
  const original=await putRevision(a,user,0)
  const broken={transaction(...args){
    const tx=a.transaction(...args)
    return {done:tx.done,abort:()=>tx.abort(),store:{get:key=>tx.store.get(key),put(){throw new DOMException('full','QuotaExceededError')}}}
  }}
  const result=await writeNotebook(broken,original,doc,null)
  assert.equal(result.status,'quota')
  assert.deepEqual(await load(),original)
  const retry=await writeNotebook(a,original,doc,null)
  assert.equal(retry.status,'saved')
  assert.deepEqual((await load()).notebooks,[doc])
  await assert.rejects(putRevision(a,original,1),/CONFLICT/)
  assert.deepEqual(await load(),retry.value)
})
test('await commit, handle abort after successful put',async t=>{
  const {a,user,load}=await fixture(t)
  const {newPage,writeNotebook}=await bundle
  const doc=newPage('markdown','changed')
  const abortOnPut={transaction(...args){
    const tx=a.transaction(...args)
    return {done:tx.done,abort:()=>tx.abort(),store:{get:key=>tx.store.get(key),async put(...values){const out=await tx.store.put(...values);tx.abort();return out}}}
  }}
  assert.equal((await writeNotebook(abortOnPut,user,doc,null)).status,'failed')
  assert.equal(await load(),undefined)
})
test('temporary session never attempts writes',async()=>{
  const {newPage,writeNotebook}=await bundle
  let count=0
  const db={transaction(){count++;throw Error('unexpected')}}
  assert.equal((await writeNotebook(db,{},newPage('markdown','bí mật'),null,{temporary:true})).status,'temporary')
  assert.equal(count,0)
})
test('history keeps previous stdin and title, remains compatible with old text-only entries',async()=>{
  const {newPage,prepareNotebook,fromVersion,readBackup,isNotebook}=await bundle
  let old=newPage('python','print(input())','bài 1')
  old.stdin='Duy'
  const initial=structuredClone(old)
  let next=prepareNotebook({...old,stdin:'An',title:'bài 2'},old)
  assert.deepEqual(old,initial)
  assert.equal(next.history[0].stdin,'Duy')
  assert.equal(next.history[0].title,'bài 1')
  assert.equal(fromVersion(next.history[0],next).stdin,'Duy')
  assert.equal(fromVersion({text:'10',ts:1,lang:'text'},next).stdin,'An')
  assert.equal(prepareNotebook(next,next).history.length,1)
  for(let i=0;i<9;i++) next=prepareNotebook({...next,text:'step '+i},next)
  assert.equal(next.history.length,6)
  assert.equal(next.history[0].text,'step 7')
  assert.equal(next.history.at(-1).text,'step 2')
  assert.ok(isNotebook(next))
  assert.deepEqual(readBackup(JSON.parse(JSON.stringify({...legacy,notebooks:[next]}))).notebooks,[next])
})
test('rejected AI proposal is side effect free and stale proposals fail',async()=>{
  const {newPage,acceptProposal}=await bundle
  const doc=newPage('markdown','trước A sau','v1')
  const before=structuredClone(doc)
  const offer={base:doc.text,merged:'trước B sau'}
  assert.equal(acceptProposal(doc,offer,false),doc)
  assert.deepEqual(before,doc)
  assert.equal(acceptProposal(doc,offer,true).text,'trước B sau')
  assert.deepEqual(before,doc)
  assert.throws(()=>acceptProposal({...doc,text:'mới'},offer,true),/STALE_PROPOSAL/)
})
test('invalid imports and false success on stale restore rejected',async t=>{
  const {a,user,load}=await fixture(t)
  const {newPage,readBackup,putRevision,replaceVault}=await bundle
  const doc=newPage('markdown','thử')
  for(const notebooks of [null,{},[doc,doc],[{...doc,text:'a'.repeat(100001)}],[{...doc,history:[{text:'x',ts:1,lang:'text',stdin:'0'.repeat(16001)}]}]]){
   assert.throws(()=>readBackup({...legacy,notebooks}))
  }
  const base=await putRevision(a,user,0)
  await assert.rejects(replaceVault(a,user,{...legacy,notebooks:[]}),/CONFLICT/)
  assert.deepEqual(await load(),base)
})
