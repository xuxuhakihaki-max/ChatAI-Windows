const {test}=require('node:test')
const assert=require('node:assert/strict')
const clean=x=>x.replace(/<\|[^|]{1,40}\|>/g,' ')
const history=async (m,q='Mã đối chiếu của nhóm Sao Khuê',n=14000,s)=>(await import('../../../app/plus.js')).contextHistory(m,q,clean,n,s)
const pair=(q,a,extra={})=>[{role:'user',text:q},{role:'assistant',text:a,...extra}]
const rows=n=>Array.from({length:n},(_,i)=>pair('bài tập số '+i,'đáp án '+i)).flat()
test('Old matching details, explicit opening and recent pair, chronological and unique',async()=>{
 const m=[...pair('Dự án đầu: xanh','OK'),...rows(288),...pair('Mã đối chiếu của nhóm Sao Khuê là NK-7834','Được.'),...rows(488)]
 const out=await history(m,'Dự án đầu tiên, mã đối chiếu của Sao Khuê là gì?')
 assert.equal(out[0].content,'Dự án đầu: xanh')
 assert.equal(out[2].content,'Mã đối chiếu của nhóm Sao Khuê là NK-7834')
 assert.equal(out.at(-1).content,'đáp án 487')
 assert.equal(out.length,18)
 for(const [i,v] of out.entries())assert.equal(v.role,i%2?'assistant':'user')
})
test('Unrelated prompts do not drag in random turns',async()=>{
 const out=await history(rows(1000),'Vẽ hình tròn màu vàng')
 assert.equal(out.length,14)
 assert.equal(out[0].content,'bài tập số 993')
})
test('Ignore canceled, learned, errored, and old attachment or web turns',async()=>{
 const m=['stopped','failed','lostSource','refs','webStatus','via','via'].flatMap((k,i)=>pair('Sao Khuê bị loại','SAI-'+i,{[k]:k==='via'?(i===5?'Trí nhớ':'Câu trả lời đã học'):k==='refs'?[{}]:true}))
 m.push({...pair('Sao Khuê','SAI-8')[0],fileIDs:['x']},{role:'assistant',text:'SAI-8'},...rows(7),...pair('Sao Khuê','SAI-9',{failed:true}),{role:'user',text:'SAI-10'})
 assert.doesNotMatch(JSON.stringify(await history(m)),/SAI-/)
})
test('Per-call budget, valid UTF-16, long newest answer and cleaned delimiter',async()=>{
 const m=[...rows(9),...pair('🔹'.repeat(4000),'<|system|>'+('🔥'.repeat(5000))+' END')]
 for(const n of [90,1800,4023,8000,14000]){
  const result=await history(m,'vấn đề khác',n)
  const joined=result.map(v=>v.content).join('')
  assert.ok(joined.length<=n)
  assert.ok(joined.endsWith('END'))
  assert.doesNotMatch(joined,/<\|system\|>/)
  for(const v of result)assert.equal(Buffer.from(v.content).toString(),v.content)
 }
})
test('Retrieval respects AbortSignal',async()=>{
 const c=new AbortController()
 c.abort()
 await assert.rejects(history(rows(10),'vòng lặp',1000,c.signal),{name:'AbortError'})
})
test('A long latest answer cannot evict every preceding turn',async()=>{
 const m=[...pair('Ký hiệu chuyến tàu QZ-731','Tôi đã hiểu'),...rows(5),...pair('Tiếp tục','༄'.repeat(45000)+' KẾT')]
 const out=await history(m,'chẳng liên quan',14000)
 assert.equal(out.length,14)
 assert.ok(out[0].content.includes('QZ-731'))
 assert.ok(out.at(-1).content.endsWith('KẾT'))
 assert.ok(out.reduce((n,m)=>n+m.content.length,0)<=14000)
})
test('Rare single term and deleted source isolation',async()=>{
 const m=[...pair('Bạch Dương là tên tôi chọn','OK'),...pair('Dương riêng tư','GIÁ TRỊ CŨ'),...rows(50)]
 m[2].lostFile=true
 const out=await history(m,'Dương?')
 assert.ok(out.some(x=>x.content.includes('Bạch')))
 assert.ok(!out.some(x=>x.content.includes('GIÁ TRỊ CŨ')))
})
test('Find middle of an unusually long prior message',async()=>{
 const v='x '.repeat(4500)+' Mã đợt Ánh Dương KQ-1962 '+'y '.repeat(2000)
 const out=await history([...pair(v,'Đã rõ'),...rows(60)],'Mã đợt Ánh Dương là gì?')
 assert.match(JSON.stringify(out),/KQ-1962/)
})
test('Repeated lookups cannot displace the original answer from the context',async()=>{
 const q='Mã ký hiệu lô hàng Trúc Mai là gì?'
 const input=[...rows(30),...pair('Ký hiệu lô hàng Trúc Mai là ZP-8032.','Đã nhận ký hiệu ZP-8032.'),...rows(35)]
 for(let i=0;i<8;i++)input.push(...pair(q,'Lời đáp '+i),...rows(9))
 const out=await history(input,q)
 assert.ok(out.some(x=>x.content.includes('ZP-8032')))
 assert.ok(out.filter(x=>x.content===q).length<=1)
})
