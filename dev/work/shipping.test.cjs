const test=require('node:test');
const assert=require('node:assert/strict');
const {gradeFee}=require('./grade-p0.cjs');
const {shipping}=require('./p0-cases.json');
const bundle=import('../../app/plus.js');
test('original shipping case, actual JS output, three assertions',async()=>{
 const {shippingTool}=await bundle;
 const {text}=shippingTool(shipping.q);
 const result=await gradeFee(text);
 assert.equal(result.passed,true);
 assert.equal(result.assertions,3);
 assert.deepEqual(result.checks.slice(0,3).map(x=>x.actual),[30000,0,0]);
});
test('strict greater-than and mixed-case custom name',async()=>{
 const {shippingTool}=await bundle;
 const result=shippingTool('Viết hàm JS tên tienShip(giaTri). Nếu đơn hàng trên 120.000 đồng thì miễn phí, ngược lại phí là 18.000 đồng. Thêm 3 test.');
 assert.ok(result);
 assert.equal((await gradeFee(result.text,[[119999,18000],[120000,18000],[120001,0]],'tienShip')).passed,true);
});
test('two thresholds and different charges',async()=>{
 const {shippingTool}=await bundle;
 const result=shippingTool('Tạo hàm JavaScript phiVanChuyen. Đơn từ 500.000 đồng trở lên miễn phí, từ 200.000 đồng phí 15.000 đồng, còn lại phí 30.000 đồng.');
 assert.ok(result);
 const graded=await gradeFee(result.text,[[199999,30000],[200000,15000],[499999,15000],[500000,0]],'phiVanChuyen');
 assert.equal(graded.passed,true);
});
test('unsigned, safe, complete instructions only',async()=>{
 const {shippingTool}=await bundle;
 for(const q of [shipping.q+' Khu vực miền núi cộng 20000.',shipping.q.replace('phiShip','return'),shipping.q.replace('300000','-10'),shipping.q.replace('300000','300,5'),shipping.q.replace('300000','500 nghìn'),shipping.q.replace('phiShip','phiShip(x); alert(1)'),shipping.q.replace('phiShip','tênPhí'),shipping.q.replace('không in','bắt buộc dùng vòng lặp'),"Giải thích điều kiện miễn phí vận chuyển","Viết hàm JS phiShip, từ 200000 miễn phí, từ 500000 phí 15000, còn lại phí 30000."])assert.equal(shippingTool(q),null,q)
});
test('wrong, noisy, forged or nonterminating answers fail',async()=>{
 for(const src of ['function phiShip(n){return n>=300000?30000:0}', 'function phiShip(n){return n>300000?0:30000}', 'function phiShip(n){return n>=300000?"0":"30000"}', 'function phiShip(n){console.log(n);return n>=300000?0:30000}', 'function phiShip(n){console.log(n>=300000?0:30000)}', 'function phiShip(n){return n===299999?30000:0}', 'function phiShip(n){return n>=300000?0:30000} console.assert(false)', 'function phiShip(n){throw Error("x")}', 'function phiShip(n){while(true){}}','phiShip 300000 30000 return','function phiShip(n){return process.platform}'])assert.equal((await gradeFee(src)).passed,false,src)
});
test('different policies do not reuse fixed answers',async()=>{
 const {shippingTool}=await bundle;
 for(let k=1;k<=48;k++){
   const limit=97000+k*131,fee=16000+k*29;
   const {text}=shippingTool(shipping.q.replace('300000',String(limit)).replace('30000.',fee+'.'));
   assert.equal((await gradeFee(text,[[limit-1,fee],[limit,0],[limit+10,0]])).passed,true);
 }
});
