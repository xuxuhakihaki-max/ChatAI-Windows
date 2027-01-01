const test=require('node:test'),assert=require('node:assert/strict');
const plus=import('../../app/plus.js')
const q=(id,text=id)=>({role:'user',id,ts:1,text})
const a=(id,text=id)=>({role:'assistant',id,ts:2,text})
const chat={id:'chat',title:'Một',ts:100,docs:['doc1'],pinned:false,messages:[q('q1'),a('a1'),q('q2'),a('a2')]}
const backup=entry=>({v:1,chats:[entry],memory:[],files:[],notebooks:[]})
test('edit middle question preserves old answers and entire follow-up',async()=>{
 const p=await plus
 const edited={...chat,...p.versionState(chat,true),ts:110,messages:[q('edited'),a('answer')],docs:['doc2']}
 assert.deepEqual([...p.pathChoices(edited).keys()],[0])
 const choice=p.pathChoices(edited).get(0)
 assert.equal(choice.count,2)
 assert.equal(choice.index,1)
 const old=p.switchVersion(edited,choice.previous)
 assert.deepEqual(old.messages,chat.messages)
 assert.deepEqual(old.docs,['doc1'])
 assert.equal(p.pathChoices(old).get(0).index,0)
 const back=p.switchVersion(old,p.pathChoices(old).get(0).next)
 assert.deepEqual(back.messages,edited.messages)
 assert.deepEqual(back.docs,['doc2'])
 assert.deepEqual(chat.messages.map(m=>m.id),['q1','a1','q2','a2'])
})
test('regenerating an answer keeps one question and two answer versions',async()=>{
 const p=await plus;
 const re={...chat,...p.versionState(chat,true),ts:111,messages:[chat.messages[0],a('retry')]}
 assert.deepEqual([...p.pathChoices(re).keys()],[1])
 assert.equal(p.pathChoices(re).get(1).previous,0)
 assert.deepEqual(p.switchVersion(re,0).messages,chat.messages)
 const fail={...re,...p.versionState(re,true),ts:112,messages:[chat.messages[0],{...a('fail'),failed:true}]}
 assert.equal(p.pathChoices(fail).get(1).count,3)
 assert.deepEqual(p.switchVersion(fail,1).messages,re.messages)
})
test('nested revisions change only the selected history and survive JSON',async()=>{
 const p=await plus
 const second={...chat,...p.versionState(chat,true),ts:111,messages:[...chat.messages.slice(0,2),q('alt'),a('v2')]}
 const third={...second,...p.versionState(second,true),ts:112,messages:[q('q3'),a('v3')]}
 const back=p.switchVersion(third,p.pathChoices(third).get(0).previous)
 assert.equal(back.messages[2].id,'alt')
 assert.equal(p.pathChoices(back).get(2).count,2)
 const additional={...back,...p.versionState(back),messages:[...back.messages,q('more'),a('ok')]}
 const restored=p.readBackup(JSON.parse(JSON.stringify(backup(additional)))).chats[0]
 assert.equal(restored.variants.length,2)
 assert.equal(p.switchVersion(restored,0).messages.length,4)
 const fork=p.visibleBranch(restored,1)
 assert.equal(fork.messages.length,2)
 assert.ok(!('variants' in fork)&&!('order' in fork))
})
test('file deletion scrubs inactive paths too and ambiguous old attachments are never guessed',async()=>{
 const p=await plus, f={id:'doc1',name:'foo.pdf'}
 const withFile={...chat,messages:[{...q('u'),docs:['foo.pdf'],fileIDs:['doc1']},{...a('r'),refs:[{id:'doc1',text:'secret',name:f.name,page:1,part:1}]}]}
 const re={...withFile,...p.versionState(withFile,true),messages:[q('z'),a('c')]}
 const clean=p.scrubFile(re,f)
 assert.doesNotMatch(JSON.stringify(clean),/foo\.pdf|secret|doc1/)
 assert.match(JSON.stringify(re),/secret/)
 assert.equal(p.revisionFiles({docs:[f.name]},null,[f,{...f,id:'other'}]),null)
 assert.deepEqual(p.revisionFiles(withFile.messages[0],null,[f,{...f,id:'other'}]),[f])
 assert.equal(p.revisionFiles(withFile.messages[0],null,[]),null)
})
test('limit enforced without dropping content; malformed histories rejected',async()=>{
 const p=await plus
 let cursor=chat
 for(let i=1;i<=p.limitVariants;i++)cursor={...cursor,...p.versionState(cursor,true),messages:[q('v'+i),a('answer'+i)]}
 assert.equal(cursor.variants.length,24)
 assert.throws(()=>p.versionState(cursor,true),/FULL/)
 assert.equal(p.readBackup(backup(cursor)).chats[0].variants.length,24)
 for(const bad of [{order:5},{variants:[{order:0}]},{variants:[{order:0,messages:[q('a','x'.repeat(50001))],ts:1}]},{variants:[{order:0,messages:[],ts:2,variants:[]}]}])assert.throws(()=>p.readBackup(backup({...cursor,...bad})))
})
test('old backups without path metadata remain readable',async()=>{
 const p=await plus
 const plain=backup(chat)
 delete plain.notebooks
 assert.deepEqual(p.readBackup(plain).chats[0],chat)
 assert.equal(p.pathChoices(chat).size,0)
})
