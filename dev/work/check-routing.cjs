const assert = require('node:assert/strict');
const {grade}=require('./grade-p0.cjs');
const cases=require('./p0-cases.json');
(async()=>{
  const {localTask}=await import('../../app/plus.js');
  for(const {key,q,follow} of Object.values(cases)){
    const first=localTask(q,[]);
    assert.ok(first,key);
    const next=follow?localTask(follow[0],[{role:'user',text:q},{role:'assistant',...first}]):null;
    const row={key,via:first.via,text:first.text,second:next?.text||''}
    const result=await grade(row);
    console.log(JSON.stringify({...row,result}));
    assert.equal(result.passed,true,key);
  }
  for(const prompt of ['Trò chuyện cùng tôi','Kể chuyện về phí vận chuyển','Tính thuế giá trị gia tăng cho các đơn hàng sau','Tổng kho?','Viết đoạn JavaScript in JSON bất kỳ']){
    assert.equal(localTask(prompt),null);
  }
})().catch(e=>{console.error(e);process.exitCode=1;});
