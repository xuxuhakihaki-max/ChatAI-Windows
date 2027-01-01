const {test}=require('node:test')
const assert=require('node:assert/strict')
const {buildSync}=require('esbuild')
const mod={}
new Function('module',buildSync({entryPoints:[require('node:path').resolve(__dirname,'../../../src/ui/tables.js')],bundle:true,write:false,format:'cjs',platform:'node'}).outputFiles[0].text)(mod)
const {tableOperation,tableReply}=mod.exports
const source='Khu vực;Mặt hàng;Doanh thu\nA;Trà;0\nB;Trà;0,1\nA;"Trà";-1,5\nB;Mận;0,2\nA;;\n;Kiwi;'
function calc(q,s=source,ext='csv'){
 const f={ext,pages:[{text:s}]}
 const task=tableOperation(q,[f])
 assert.ok(task,q)
 return tableReply(f,task).text
}
test('Count group rows independently from empty cells, negatives and zero',()=>{
 for(const [question,want] of [
  ['Đếm số dòng dữ liệu theo từng cột Khu vực',[3,2,1]],
  ['Có bao nhiêu dòng theo khu vực?',[3,2,1]],
  ['Đếm số ô trống trong cột Doanh thu theo khu vực',[1,0,1]],
  ['Đếm số ô không trống cột Doanh thu theo cột Khu vực',[2,2,0]],
  ['Đếm số giá trị khác nhau của cột “Mặt hàng” theo khu vực',[1,2,1]]
 ]){
  assert.deepEqual(calc(question).split('\n').slice(2,5),['| A | '+want[0]+' |','| B | '+want[1]+' |','| *(Trống)* | '+want[2]+' |'])
 }
})
test('Bare header names, uppercase, accents, quoted headers and aliases for extrema',()=>{
 for(const [q,n] of [['Tính tổng Doanh thu','-1,2'],['Trung bình doanh thu','-0,3'],['Giá trị thấp nhất DOANH THU','-1,5'],['Tìm cao nhất của cột "Doanh thu"','0,2'],['tong doanh thu','-1,2']])
  assert.ok(calc(q).includes('**'+n+'**'),q)
 assert.match(calc('Tổng Doanh thu theo từng Khu vực'),/B \| 0,3 \| 2/)
 assert.match(calc('Đếm dòng theo “Giá theo tháng”','Giá theo tháng;x\nĐông;0'),/Đông \| 1/)
})
test('Distinct text counts normalize NFC, retain case and ignore missing data',()=>{
 const d='Tên\nTrà\nTrà\nTRÀ\n""\n\n'
 assert.match(calc('Đếm giá trị khác nhau cột Tên',d),/là \*\*2\*\*/)
 assert.match(calc('Đếm ô có dữ liệu cột tên',d),/là \*\*3\*\*/)
 assert.match(calc('Đếm ô trống cột tên',d),/là \*\*1\*\*/)
 assert.match(calc('Đếm số dòng',d),/\*\*4 dòng/)
})
test('Header only, empty columns and repeated column names do not invent values',()=>{
 assert.match(calc('Đếm số dòng theo K','K;V'),/0 dòng/)
 assert.match(calc('Đếm ô trống cột V','K;V'),/là \*\*0\*\*/)
 assert.match(calc('Đếm ô trống cột V','K;V\nA;\nB;'),/là \*\*2\*\*/)
 assert.match(calc('Đếm dòng theo K','K;K\n1;2'),/duy nhất/)
 assert.match(calc('Đếm ô trống cột bị thiếu'),/duy nhất/)
 assert.match(calc('Đếm ô trống cột V theo K','K;V\nA;1\nB;2;3'),/Chưa tách/)
 assert.match(calc('Đếm ô trống cột K theo K','K;V\n;1\nN;2'),/N \| 0/)
})
test('Unrelated prose and non-table files do not invoke calculator',()=>{
 for(const q of ['Tổng hợp kết quả','Hãy tổng kết báo cáo','Tổng quan học kỳ','Đếm theo điều kiện','Tính tổng từ 1 đến 100','Tóm tắt tệp','Thống kê','Đếm số dòng có giá trị âm'])
  assert.equal(tableOperation(q,[{ext:'tsv'}]),null,q)
 assert.equal(tableOperation('Tổng cột X',[{ext:'txt'}]),null)
})
test('Generated cross-check against exact tenths for TSV and semicolon CSV',()=>{
 for(let k=1;k<=80;k++){
  const sep=k%2?'\t':';',ext=k%2?'tsv':'csv',rows=['K'+sep+'Tiền'],groups=new Map()
  for(let i=0;i<55+k;i++){
   const key='G'+((i*11+k)%5),empty=(i+k)%6===0,v=(i*37+k*13)%71-35
   const g=groups.get(key)||{n:0,empty:0,total:0}
   if(empty)g.empty++
   else {g.n++;g.total+=v}
   groups.set(key,g)
   rows.push(key+sep+(empty?'':(v/10).toFixed(1).replace('.',',')))
  }
  const s=rows.join('\r\n')
  const sum=calc('Tổng tiền theo K',s,ext)
  const count=calc('Đếm số dòng theo K',s,ext)
  const blanks=calc('Đếm ô trống cột Tiền theo K',s,ext)
  for(const [key,g] of groups){
   assert.ok(sum.includes('| '+key+' | '+String(g.total/10).replace('.',',')+' | '+g.n+' |'))
   assert.ok(count.includes('| '+key+' | '+(g.n+g.empty)+' |'))
   assert.ok(blanks.includes('| '+key+' | '+g.empty+' |'))
  }
 }
})
