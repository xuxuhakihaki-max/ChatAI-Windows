const test=require('node:test')
const assert=require('node:assert/strict'),{buildSync}=require('esbuild')
const path=require('node:path')
const source=buildSync({entryPoints:[path.resolve(__dirname,'../../../src/ui/tables.js')],format:'cjs',bundle:true,write:false,platform:'node',nodePaths:require('node:module').globalPaths})
const code={}
new Function('module',source.outputFiles[0].text)(code)
const {tableOperation,tableReply}=code.exports
function calc(text,q='tổng cột Giá',ext='csv'){
 const file={ext,pages:[{text}]}
 const task=tableOperation(q,[file])
 assert.ok(task,q)
 return tableReply(file,task).text
}
test('Business group and total',()=>{
 const r=calc('Khu vực,Tiền\nNam,12500\nBắc,28000\nBắc,14000\nNam,12500','Tính tổng cột Tiền theo cột Khu vực')
 assert.deepEqual(r.split('\n').slice(2,4),['| Nam | 25.000 | 2 |','| Bắc | 42.000 | 2 |'])
 assert.match(calc('Hàng,Doanh thu\n"Trà, sen",10500\nCà phê,18000\nNước,10000','Tính tổng cột Doanh thu'),/là \*\*38\.500\*\*/)
})
test('TSV edge tabs, empty numbers, empty groups, zero and negative',()=>{
 const r=calc('Khu\tGiá\r\n\t-5\r\nA\t\r\nHà\t0\r\nC\t1\r\nC\t','Hãy tính tổng cột Giá theo từng cột Khu','tsv')
 for(const s of ['*(Trống)* | -5 | 1','A | — | 0','Hà | 0 | 1','C | 1 | 1','bỏ qua 2 ô trống'])assert.ok(r.includes(s),r)
})
test('Quoted separators, quotes, multiline fields and blank lines',()=>{
 const s='\r\n"Tên,\nđịa chỉ,,,";Giá\n"Tú ""B""\n\n\nAn";1,5\n"x,y";"3,75"\n'
 assert.match(calc(s),/5,25/)
 assert.match(calc(s,'Đếm số dòng dữ liệu?'),/\*\*2 dòng/)
 assert.match(calc('Giá,Ghi chú\n"12,5","Cà phê, sữa"\n"2,1","Bánh"'),/14,6/)
})
test('Preserve accents, require unique names and support quoted names containing "theo"',()=>{
 const data='Gia,Giá,Già\n200,7,45'
 assert.match(calc(data),/\*\*7\*\*/)
 assert.match(calc(data,'tong cot Gia'),/\*\*200\*\*/)
 assert.match(calc('Giá,Già\n10,15','tong cot gia'),/duy nhất/)
 assert.match(calc('Giá,GIÁ\n1,3'),/duy nhất/)
 assert.match(calc('Giá theo ngày;Khu\n12;K','Tính tổng cột “Giá theo ngày” nhóm theo cột Khu'),/\| K \| 12 \| 1 \|/)
 assert.match(calc('Giá\n3','tong cot gia'),/\*\*3\*\*/)
})
test('Decimals, binary floating point pitfalls and optional signs',()=>{
 for(const [source,expected] of [['0.1\n0.2','0,3'],['123456789012345678901234567890\n0.123456789012','123.456.789.012.345.678.901.234.567.890,123456789012'],['-1\n+1','0'],['-0.75\n-0.05','-0,8']])
  assert.ok(calc('Giá\n'+source).includes('**'+expected+'**'))
})
test('Average, min and max, do not count blank cells',()=>{
 const table='Tên;Giá\nA;1\nA;2\nA;\nB;-4,75\nB;0'
 for(const [operation,a,b] of [['Trung bình','1,5','-2,375'],['Giá trị nhỏ nhất','1','-4,75'],['Lớn nhất','2','0']]){
  const r=calc(table,operation+' cột Giá theo cột Tên')
  assert.deepEqual(r.split('\n').slice(2,4),['| A | '+a+' | 2 |','| B | '+b+' | 2 |'])
 }
})
test('Malformed tables, non-numbers and empty results do not produce partial totals',()=>{
 for(const text of ['Giá,X\n"1,Y','Giá,X\n1','Giá\n"1"z','Giá\n4"\n','Giá,X\n3,Y,Z'])assert.match(calc(text),/Chưa tách/)
 for(const number of ['12 đồng','1.235,70','4e7','NaN','1+1','0.1234567890123','3'.repeat(31)])assert.match(calc('Giá;X\n10;a\n'+number+';b'),/thứ 2 có ô/)
 assert.match(calc('Giá;X\n;A\n;B'),/Không có giá trị số/)
 assert.match(calc('Giá\n5','Tổng cột Giá theo cột Giá'),/khác với/)
})
test('Reject oversized outputs and unexpected numbers of groups',()=>{
 const source=(n,k)=>'K,Giá\n'+Array.from({length:n},(_,i)=>k+i+',8').join('\n')
 for(const [size,tag,expected] of [[151,'x',/150 nhóm/],[1,'x'.repeat(140),/140 ký tự/],[150,'*'.repeat(134),/\| .* \| 8 \| 1/]]) {
  const answer=calc(source(size,tag),'Tổng cột Giá theo cột K')
  assert.ok(answer.length<=50000)
  assert.match(answer,expected)
 }
})
test('Multiple attachments and unrelated requests never return a guessed total',async()=>{
 const {tryTable}=await import('../../../app/plus.js')
 const files=[{ext:'csv'},{ext:'tsv'}]
 assert.match((await tryTable('Tổng cột Giá',files)).text,/riêng một tệp/)
 assert.equal(tryTable('Lập biểu đồ',files),null)
 assert.equal(tryTable('Tổng cột Giá',[{ext:'txt'}]),null)
})
test('Compare grouped integer totals to independent sums for 90 generated files',()=>{
 for(let k=0;k<90;k++){
  const rows=[],totals=[0,0,0]
  const sep=[',',';','\t'][k%3]
  for(let i=0;i<11+k;i++){
   const g=(i+k)%3,v=((k*383+i*37)%853)-370
   totals[g]+=v
   rows.push('G'+g+sep+v)
  }
  const r=calc(['K'+sep+'Giá',...rows].join('\n'),'Tính tổng cột Giá theo K',sep==='\t'?'tsv':'csv')
  for(const [g,v] of totals.entries())assert.ok(r.includes('| G'+g+' | '+v.toLocaleString('vi-VN')+' |'),r)
 }
})
