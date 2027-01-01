const {test}=require('node:test')
const assert=require('node:assert/strict')
const plus=import('../../../app/plus.js')
function tab(t){
 const data=new Map()
 global.sessionStorage={setItem:(k,v)=>data.set(k,v),getItem:k=>data.get(k),removeItem:k=>data.delete(k)}
 t.after(()=>delete global.sessionStorage)
 return data
}
const profile={chats:[{id:'one'},{id:'two'}],files:[{id:'a'},{id:'b'}],projects:[{id:'work'}],options:{role:'general'}}
test('tab drafts carry references only, discard removed chats, files, projects and replaced profiles',async t=>{
 const store=tab(t)
 const {saveComposers,recoverComposers,composerEntry,backupSnapshot}=await plus
 const parked=new Map([['two',{...composerEntry('test 2',['a','b']),secret:'omit'}]])
 assert.ok(saveComposers(profile,parked,'one',composerEntry('test 1',['b'])))
 assert.ok(![...store.values()].join('').includes('omit'))
 assert.deepEqual(recoverComposers(profile).get('one'),composerEntry('test 1',['b']))
 assert.deepEqual(recoverComposers({...profile,files:[{id:'a'}],chats:[{id:'two'}]}),new Map([['two',composerEntry('test 2',['a'],'',true)]]))
 assert.ok(saveComposers(profile,parked,'',composerEntry('new',['b'],'work')))
 assert.ok(!recoverComposers({...profile,projects:[]}).has(''))
 assert.equal(recoverComposers({...profile,composerEpoch:'new-profile'}).size,0)
 assert.equal(store.size,0)
 assert.ok(!Object.hasOwn(backupSnapshot({...profile,composerEpoch:'123'}),'composerEpoch'))
})
test('sent text cannot reappear after quota failure, bad storage is non-fatal',async t=>{
 const store=tab(t)
 const {saveComposers,recoverComposers,composerEntry,rememberChat,resumeChat}=await plus
 const empty=new Map()
 assert.ok(saveComposers(profile,empty,'one',composerEntry('test',['a'])))
 assert.equal(recoverComposers(profile).size,1)
 global.sessionStorage.setItem=()=>{throw Error('quota')}
 assert.equal(saveComposers(profile,empty,'one',composerEntry('next',[])),false)
 assert.equal(store.size,0)
 assert.equal(rememberChat('one'),false)
 delete global.sessionStorage
 assert.equal(resumeChat(),null)
 assert.equal(recoverComposers(profile).size,0)
})
test('AI advice for duplicate handling is context dependent and contains no prebuilt result',async()=>{
 const {guide}=await plus
 const q=guide('Viết hàm duyệt mảng và bỏ phần tử trùng nhau',[],'general')
 assert.match(q,/cách xa nhau/)
 assert.doesNotMatch(q,/xoa_trung|def |function /)
 assert.doesNotMatch(guide('Trùng lịch có nên đổi cuộc họp?',[],'general'),/cách xa nhau/)
})
