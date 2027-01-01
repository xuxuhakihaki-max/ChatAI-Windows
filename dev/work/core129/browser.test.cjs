const {test}=require('node:test')
const assert=require('node:assert/strict')
const commands=['đóng web','tắt web','đóng trang web','đóng tab','tắt tab','đóng tab vừa mở','tắt trình duyệt','tắt hẳn trình duyệt','đóng Chrome','đóng Edge','mở https://vnexpress.net/bai-viet.html','Hãy đóng tab vừa mở.','dong tab vua mo']
test('Vietnamese close commands pass the shared prefilter after NFC normalization',async()=>{
 const {couldOpen}=await import('../../../app/plus.js')
 for(const text of commands){
   assert.ok(couldOpen(text))
   assert.ok(couldOpen(text.normalize('NFD')))
 }
 for (const s of ['Cách đóng Chrome','Làm sao để tắt web','đóng tab\nmở Edge','Web hôm nay có gì mới?','không đóng web','mở tab\0đóng web'])assert.equal(couldOpen(s),false)
})
test('PC and paired phone submit only the user command with the current session',async()=>{
 const {openQuick}=await import('../../../app/plus.js')
 const oldFetch=global.fetch,oldWindow=global.window
 try{
   for(const phone of [true,false]){
     const sent=[]
     global.window={ChatAIPhone:phone,ChatAIState:{Session:'local',ID:'mini'}}
     global.fetch=async(url,opts)=>{
       assert.equal(url,'/api/quick')
       assert.equal(opts.method,'POST')
       assert.equal(opts.headers['X-ChatAI-Session'],'local')
       assert.equal(opts.headers['X-ChatAI-Model'],'mini')
       sent.push(JSON.parse(opts.body))
       return {ok:true,json:async()=>({handled:true,text:'Đã gửi lệnh đóng tab.'})}
     }
     for(const text of commands)assert.equal((await openQuick(text.normalize('NFD'))).via,'Windows')
     assert.deepEqual(sent,commands.map(text=>({text})))
   }
 }finally{global.fetch=oldFetch;global.window=oldWindow}
})
test('unsupported commands can continue into normal chat',async()=>{
 const {openQuick}=await import('../../../app/plus.js')
 const oldFetch=global.fetch,oldWindow=global.window
 try{
   global.window={ChatAIState:{Session:'local',ID:'mini'}}
   global.fetch=async()=>({ok:true,json:async()=>({handled:false})})
   assert.equal(await openQuick('đóng web là gì'),null)
 }finally{global.fetch=oldFetch;global.window=oldWindow}
})
