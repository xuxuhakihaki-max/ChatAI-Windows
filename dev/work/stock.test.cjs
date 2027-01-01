const test=require('node:test'), assert=require('node:assert/strict');
const {gradeStock}=require('./grade-p0.cjs');
const {stock}=require('./p0-cases.json');
const bundle=import('../../app/plus.js');
const prior=(q,answer)=>[{role:'user',text:q},{role:'assistant',...answer}];
const q=stock.q, next=stock.follow[0];
test('transfer then export via active conversation only',async()=>{
 const {stockTool}=await bundle;
 const a=stockTool(q), b=stockTool(next,prior(q,a));
 assert.equal(gradeStock(a.text,b.text).passed,true);
 assert.equal(stockTool(next,[]),null);
 assert.equal(stockTool(next,prior(q,{text:'Kho L còn 90, kho K còn 16'})).text,'68');
});
test('swapped labels, embedded values and wrong follow-up rejected',()=>{
 for(const [s,k] of [['L: 42, K: 35','68'],['L: 35 K: 42','168'],['L: 35, K: 42','68 cái'],['L: 35, K: 42. 0','68'],['L: 35, L: 35, K: 42','68'],['L: 35, M: 42','68']])assert.equal(gradeStock(s,k).passed,false,s)
 assert.equal(gradeStock('K: 42, L: 35','68').passed,true)
});
test('only contiguous user data contributes',async()=>{
 const {stockTool}=await bundle;
 const a=stockTool(q), history=prior(q,a);
 const p='Sau đó kho L nhập thêm 7 cái. Tổng hai kho là bao nhiêu? Chỉ ghi số.';
 const p1=stockTool(p,history)
 assert.equal(p1.text,'84');
 const more=[...history,...prior(p,p1)]
 assert.equal(stockTool('Sau đó chuyển 5 cái từ kho L sang kho K. Kho K còn bao nhiêu? Chỉ ghi số.',more).text,'47');
 assert.equal(stockTool('Kho L còn bao nhiêu? Chỉ ghi số.',more).text,'42')
 assert.equal(stockTool(next,[...more,...prior('Nói về mèo.',{text:'Mèo'})]),null)
 assert.equal(stockTool(next,prior(q,{failed:true})),null);
 assert.equal(stockTool(next,prior(q,{stopped:true})),null)
 assert.equal(stockTool(next,[{...history[0],docs:['kho.txt']},history[1]]),null)
 assert.equal(stockTool(next,prior('Kho L có 2 cái và kho K có 1 cái. Từ L chuyển 1 sang K.',{})).text.includes('không đủ'),true)
});
test('invalid quantity or unit, ambiguous inputs',async()=>{
 const {stockTool}=await bundle;
 for(const prompt of [q.replace('13','-13'),q.replace('13','13,5'),q.replace('13','13 kg'),q.replace('sang K','sang L'),q.replace('sang K','sang D'),q.replace('K có','L có'),q.replace('13','13 thùng'),q+' Mất thêm 13 cái dọc đường.'])assert.equal(stockTool(prompt),null,prompt)
 assert.match(stockTool(q.replace('13','49')).text,/không đủ/)
});
test('different starting balances, directions, names and amounts',async()=>{
 const {stockTool}=await bundle;
 for(let i=0;i<120;i++){
  const a=i+13,b=i+8,d=i%7,e=i%5;
  const first='Kho A1 có '+a+' hộp và kho B2 có '+b+' hộp. Từ B2 chuyển '+d+' hộp sang A1. Mỗi kho còn bao nhiêu?';
  const answer=stockTool(first)
  const after=stockTool('Sau đó kho A1 xuất '+e+' hộp. Tổng hai kho là bao nhiêu? Chỉ trả lời số.',prior(first,answer))
  assert.ok(gradeStock(answer.text,after.text,{a1:a+d,b2:b-d},a+b-e).passed,first)
 }
});
