const test=require('node:test');
const assert=require('node:assert/strict');
const {gradeOrder}=require('./grade-p0.cjs');
const {format}=require('./p0-cases.json');
const bundle=import('../../app/plus.js');
test('typed JSON for original prompt',async()=>{
 const {orderJSON}=await bundle;
 const output=orderJSON(format.q);
 assert.equal(gradeOrder(output.text).passed,true)
 assert.deepEqual(JSON.parse(output.text),{ten:'bút chì',soluong:12})
});
test('reject extra text, duplicate keys, swapped values, arrays and numeric strings',()=>{
 for(const x of ['{"ten":"bút chì","soluong":"12"}','{"ten":"bút chì","soluong":12,"giá":0}','{"ten":"bút chì","soluong":1,"soluong":12}','[{"ten":"bút chì","soluong":12}]','{"Ten":"bút chì","soluong":12}','{"ten":"bút chì","soluong":120}','JSON {"ten":"bút chì","soluong":12}','\x60\x60\x60json\n{"ten":"bút chì","soluong":12}\n\x60\x60\x60','{"ten":12,"soluong":"bút chì"}','{"ten":"Bút chì","soluong":12}','{"ten":"bút chì","soluong":12,}','null'])assert.equal(gradeOrder(x).passed,false,x)
});
test('typed fields, aliases, preserving case and accents',async()=>{
 const {orderJSON}=await bundle;
 for(const item of ['vở ô ly','bút máy','cà phê Robusta','Samsung A15','Bút chì 2B','thước kẻ','giấy A4']){
   for(const n of [0,2,19,382,100000]){
     const q=format.q.replace('12 bút chì',n+' '+item).replace('ten kiểu chuỗi, soluong kiểu số','soLuong kiểu số và tenSanPham kiểu chuỗi')
     const answer=orderJSON(q)
     assert.ok(answer,q)
     assert.equal(gradeOrder(answer.text,{tenSanPham:item,soLuong:n}).passed,true)
   }
 }
 const other=orderJSON('Chỉ xuất JSON, tách tên và số lượng từ "Mua 007 bút". name: string, qty: string')
 assert.deepEqual(JSON.parse(other.text),{name:"bút",qty:"007"})
});
test('incomplete or unsupported requests go to the model',async()=>{
 const {orderJSON}=await bundle;
 for(const q of [format.q+' Thêm trường giá.',format.q.replace('12','-1'),format.q.replace('12','1,4'),format.q.replace('12','23.000'),format.q.replace('12','12 và 2'),format.q.replace('bút chì','bút chì và 1 bút bi'),format.q.replace('soluong','constructor'),format.q.replace('2 thuộc','3 thuộc'),format.q.replace('chuỗi','số'),format.q.replace('bút chì','bút, 400 đồng'),format.q.replace('JSON','mảng JSON')])assert.equal(orderJSON(q),null,q)
});
