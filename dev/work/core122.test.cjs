const test=require('node:test'),assert=require('node:assert/strict')
const plus=import('../../app/plus.js')
test('Range edit preserves indentation, trailing newline and outside occurrences',async()=>{
 const {proposalFor}=await plus
 const text='if ok:\n    print(1)\nprint(1)'
 const e=proposalFor(text,[7,20],'~~~python\nprint(2)\n~~~',true)
 assert.equal(e.merged,'if ok:\n    print(2)\nprint(1)')
 const m=proposalFor(text,[11,19],'if x:\n    print(7)\nelse:\n    print(8)',true)
 assert.equal(m.merged,'if ok:\n    if x:\n        print(7)\n    else:\n        print(8)\nprint(1)')
 assert.equal(proposalFor('🟢  phố cũ  🌈',[2,12],'phố mới',false).merged,'🟢  phố mới  🌈')
})
test('Reject echoed context, invalid offsets, oversized proposals and stale application',async()=>{
 const {proposalFor,acceptProposal}=await plus
 const base='name = 7\nprint(1)\nprint(name)'
 assert.throws(()=>proposalFor(base,[9,17],base.replace('1','4'),true),/lặp lại/)
 assert.throws(()=>proposalFor(base,[8,3],'ok',true))
 assert.throws(()=>proposalFor(base,null,'a'.repeat(100001),true))
 const draft=proposalFor(base,[9,17],'print(2)',true)
 assert.throws(()=>acceptProposal({text:'other'},draft,true))
 assert.equal(acceptProposal({text:base},draft,false).text,base)
})
test('branch inherits only turn attachments and removed evidence blocks mistaken regeneration',async()=>{
 const p=await plus
 const chat={docs:['later'],messages:[{role:'user',fileIDs:['first'],docs:['a.txt']},{role:'assistant'},{role:'user',fileIDs:['later'],docs:['a.txt']},{role:'assistant'}]}
 assert.deepEqual(p.visibleBranch(chat,1).docs,['first'])
 const clean=p.scrubFile(chat,{id:'first',name:'a.txt'})
 assert.equal(p.revisionFiles(clean.messages[0],null,[]),null)
 // Plus stripSources keeps an unrelated message untouched, including
 // the absence of optional fields. Two distinct files share a name.
 assert.deepEqual(clean.messages[2],chat.messages[2])
 assert.equal(clean.messages[0].lostFile,true)
 const later={id:'later',name:'a.txt'}
 assert.deepEqual(p.revisionFiles(clean.messages[2],null,[later]),[later])
})
test('restore whitelisted reply preferences only, keep model and privacy settings',async()=>{
 const {restoreData}=await plus
 const base={options:{model:'pc',learn:false,dark:true}}
 const src={v:1,notebooks:[],chats:[],memory:[],files:[],options:{style:'short',role:'analysis',model:'other',learn:true}}
 assert.deepEqual(restoreData(src,base).value.options,{...base.options,style:'short',role:'analysis'})
 src.options.role='unknown'
 assert.equal(restoreData(src,base).value.options,undefined)
 delete src.notebooks
 assert.equal(restoreData(src,base).value.options,undefined)
})
test('runtime-specific prompts stay limited to JavaScript input questions',async()=>{
 const p=await plus
 const tip=p.guide('JavaScript nhập từ bàn phím ở Node.js và trình duyệt',[],'code')
 assert.match(tip,/node:readline/)
 assert.match(tip,/window\.prompt/)
 assert.doesNotMatch(p.guide('Phân tích JavaScript trong tệp input.txt',[{name:'input.txt'}],'general'),/node:readline/)
 assert.doesNotMatch(p.guide('Cách viết prompt hiệu quả',[],'general'),/node:readline/)
})
test('new profile with no notebooks transfers its response style while preserving older drafts',async()=>{
 const {backupSnapshot,restoreData}=await plus
 const src={v:1,files:[],chats:[],memory:[],options:{style:'detail'}}
 const data=backupSnapshot(src)
 const base={notebooks:[{title:'Giữ lại'}],options:{learn:false}}
 const {legacy,value}=restoreData(data,base)
 assert.ok(legacy)
 assert.deepEqual(value.notebooks,base.notebooks)
 assert.deepEqual(value.options,{learn:false,role:'general',style:'detail'})
 assert.ok(!('role' in src.options))
})
test('tutor checks premises for loop help only when the topic is relevant',async()=>{
 const {guide}=await plus
 assert.match(guide('continue trong vòng lặp',[],'learn'),/break thoát vòng lặp/)
 assert.doesNotMatch(guide('continue reading in English',[],'learn'),/break thoát vòng lặp/)
 assert.doesNotMatch(guide('continue trong vòng lặp',[],'general'),/break thoát vòng lặp/)
})
test('text-only brand in app, launcher, favicon and Windows icon',()=>{
 const fs=require('node:fs'),root=require('node:path').resolve(__dirname,'../..')
 const read=f=>fs.readFileSync(require('node:path').join(root,f))
 assert.deepEqual(read('app/index.html'),read('app/start.html'))
 for(const f of ['app/app.js','app/index.html','app/chatai.html','app/start.html','app/start.css','app/style.css','app/manifest.webmanifest']){
   assert.doesNotMatch(read(f).toString(),/(cloud|brand)\.webp|Linh vật ChatAI|\bmascot\b/i)
 }
 const icon=read('app/chat-192.png')
 assert.ok(read('src/ChatAI.ico').subarray(22).equals(icon))
 assert.ok(read('src/chatai_windows_amd64.syso').includes(icon))
 assert.ok(read('ChatAI.exe').includes(icon))
 assert.deepEqual(read('app/ChatAI.png'),read('ChatAI.png'))
})
