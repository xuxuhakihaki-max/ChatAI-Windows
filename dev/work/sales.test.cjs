const test=require('node:test'),assert=require('node:assert/strict');
const {gradeSales}=require('./grade-p0.cjs');
const {sales}=require('./p0-cases.json');
const bundle=import('../../app/plus.js');
test('original sales including cancellation and exact operation',async()=>{
 const {salesTool}=await bundle;
 const answer=salesTool(sales.q);
 assert.deepEqual(gradeSales(answer.text),{passed:true,successes:'12',revenue:'540000'});
});
test('reject embedded matches and false equations',()=>{
 for(const s of ['540000','5400000','15 × 45000 = 540000','(15 - 3) × 45000 = 5400000','(15 − 3) × 45000 = 540000, thực tế 675000','540000 nhưng 0 đồng','15 − 3 × 45000 = 540000','(15 − 2) × 45000 = 540000'])assert.equal(gradeSales(s).passed,false,s)
 for(const s of ['Doanh thu: 12 * 45000 = 540.000 đồng.','45000 x (15 - 3) = 540000','(15-3)×45.000=540.000đ'])assert.equal(gradeSales(s).passed,true,s)
});
test('no cancellation, all cancelled, returns, integer precision',async()=>{
 const {salesTool}=await bundle;
 for(const [q,result] of [
  ['Có 24 đơn hàng, 2 đơn bị hủy và 3 đơn trả lại, mỗi đơn 14.000 đồng. Doanh thu bao nhiêu?',266000],
  ['Hôm nay có 100 đơn. Hủy 1 đơn. Mỗi đơn 1.000 đồng. Tính tổng thu.',99000],
  ['Có 8 đơn. Mỗi đơn 107000 đồng. Tổng doanh thu bao nhiêu?',856000],
  ['Có 8 đơn. 8 đơn bị hủy. Mỗi đơn 107000 đồng. Tổng doanh thu bao nhiêu?',0],
  ['Shop có 1000000000 đơn, 1 đơn bị hủy. Mỗi đơn 99999999 đồng. Doanh thu?',999999999n*99999999n]
 ])assert.equal(salesTool(q+' Chỉ trả lời số.')?.text,String(result),q);
});
test('inconsistent numbers and unknown modifiers',async()=>{
 const {salesTool}=await bundle;
 assert.match(salesTool(sales.q.replace('3 đơn','23 đơn')).text,/lớn hơn tổng/);
 for(const q of [sales.q+' Trừ chi phí 100.',sales.q.replace('3 đơn','-3 đơn'),sales.q.replace('45000','45,7'),sales.q.replace('bị hủy','bị hủy một phần'),sales.q.replace('đồng','USD'),sales.q.replace('thu về','thu về khoảng')])assert.equal(salesTool(q),null,q);
});
test('varied count and prices',async()=>{
 const {salesTool}=await bundle;
 for(let i=1;i<=120;i++){
   const lost=i%6, n=7+i, price=31000+123*i;
   const prompt=sales.q.replace('15 đơn',n+' đơn').replace(', 3 đơn',', '+lost+' đơn').replace('45000',String(price));
   assert.equal(gradeSales(salesTool(prompt).text,n,lost,price).passed,true,prompt);
 }
});
