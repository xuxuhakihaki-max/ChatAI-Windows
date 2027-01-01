// Developer-only checker for explicit scoring of synthetic cases. Never loaded by ChatAI.
// Run untrusted examples only in QuickJS/WASM, never in the Node process as native JS.
'use strict';
const {newQuickJSWASMModuleFromVariant,newVariant}=require('quickjs-emscripten-core');
const variant=require('@jitl/quickjs-wasmfile-release-sync').default;
const fs=require('node:fs');
const path=require('node:path');
let runtime;
function wasm(){
  if (!runtime) runtime=newQuickJSWASMModuleFromVariant(newVariant(variant,{
    wasmBinary:new Uint8Array(fs.readFileSync(path.resolve(__dirname,'../../app/quickjs.wasm'))).buffer,
  }));
  return runtime;
}
const feeTests=[[299999,30000],[300000,0],[300001,0],[0,30000],[123456,30000],[920000,0]];
function sourceOf(text, name){
  if(typeof text!=='string'||text.length>24000) return null;
  const blocks=Array.from(text.matchAll(/\x60{3}[ \t]*(?:javascript|js|node(?:\.js)?)?[ \t]*\r?\n([\s\S]*?)\x60{3}/gi),m=>m[1]);
  const sources=blocks.length?blocks:[text.trim()];
  const definitions=sources.filter(s=>new RegExp('\\b(?:function\\s+'+name+'\\b|(?:const|let|var)\\s+'+name+'\\s*=)').test(s));
  return definitions.length===1?definitions[0]:null;
}
async function gradeFee(text, tests=feeTests, name='phiShip'){
  if(!/^[A-Za-z_$][\w$]{0,45}$/.test(name)) throw Error('Tên hàm không hợp lệ');
  const program=sourceOf(text,name);
  if(!program)return {passed:false,reason:'Cần đúng một khối khai báo hàm '+name,checks:[]};
  const q=(await wasm()).newContext();
  q.runtime.setMemoryLimit(16*1024*1024);
  q.runtime.setMaxStackSize(512*1024);
  const end=performance.now()+900;
  q.runtime.setInterruptHandler(()=>performance.now()>end);
  const checks=[];
  let writes=0,assertions=0,badAssertions=0,fn;
  try{
    const print=q.newFunction('__write',()=>{writes++});
    q.setProp(q.global,'__write',print);print.dispose();
    const assert=q.newFunction('__assert',ok=>{
      assertions++;
      if(!ok || !q.eq(ok,q.true)) badAssertions++;
    });
    q.setProp(q.global,'__assert',assert);assert.dispose();
    const setup=q.evalCode('globalThis.console=Object.freeze({log:__write,warn:__write,error:__write,info:__write,assert:__assert});globalThis.print=__write;');
    if(setup.error){setup.error.dispose();return {passed:false,reason:'Không mở được QuickJS',checks}}
    setup.value.dispose();
    const declaration=q.evalCode('"use strict";\n'+program+'\n;'+name,'answer.js');
    if(declaration.error){
      declaration.error.dispose();
      return {passed:false,reason:'Mã không chạy được hoặc quá thời gian',checks};
    }
    fn=declaration.value;
    if(q.typeof(fn)!=='function')return {passed:false,reason:'Sai kiểu hàm',checks};
    for(const [input,expected] of tests){
      const n=q.newNumber(input);
      const prior=writes;
      const out=q.callFunction(fn,q.undefined,n);
      n.dispose();
      if(out.error){
        out.error.dispose();
        checks.push({input,expected,passed:false,reason:'Hàm báo lỗi hoặc quá thời gian'});
        break;
      }
      const type=q.typeof(out.value);
      const actual=type==='number'?q.getNumber(out.value):null;
      out.value.dispose();
      const printed=writes!==prior;
      checks.push({input,expected,actual,type,printed,passed:!printed&&type==='number'&&actual===expected});
    }
    const passed=tests.length>0 && checks.length===tests.length && checks.every(x=>x.passed) && badAssertions===0;
    return {passed,checks,assertions,badAssertions,reason:passed?'':'Sai giá trị, sai kiểu trả về, có in trong hàm hoặc kiểm thử đi kèm thất bại'};
  } finally {
    if(fn)fn.dispose();
    q.dispose();
  }
}
function gradeOrder(text,expected={ten:'bút chì',soluong:12}){
  let parsed
  const fail=reason=>({passed:false,reason})
  if(typeof text!=='string'||text.length>16000)return fail('Không có câu trả lời JSON')
  try{parsed=JSON.parse(text)}catch{return fail('JSON không hợp lệ hoặc còn văn bản thừa')}
  if(!parsed||Array.isArray(parsed)||typeof parsed!=='object')return fail('Cần một đối tượng')
  const keys=Object.keys(expected)
  // Reject duplicate keys even when JSON.parse would keep only the last value.
  const labels=text.match(/"(?:[^"\\]|\\.)*"\s*:/g)||[]
  if(labels.length!==keys.length||Object.keys(parsed).length!==keys.length||!keys.every(k=>Object.hasOwn(parsed,k)))return fail('Sai tên trường, thừa trường hoặc lặp khóa')
  for(const key of keys){
    if(typeof parsed[key]!==typeof expected[key])return fail('Sai kiểu dữ liệu của '+key)
    if(parsed[key]!==expected[key])return fail('Sai giá trị của '+key)
  }
  return {passed:true,keys,types:keys.map(k=>typeof parsed[k])}
}
function gradeSales(text,total=15,lost=3,price=45000){
  // Check the entire expression and its operands, not just the final digits.
  const fail=reason=>({passed:false,reason})
  if(typeof text!=='string'||text.length>360)return fail('Thiếu phép tính rõ ràng')
  const clean=text.normalize('NFC').toLowerCase().trim()
     .replace(/\*\*/g,'').replace(/^(?:(?:tổng )?doanh thu|tổng thu|tổng tiền|kết quả)\s*(?:là|:|=)?\s*/,'')
     .replace(/[−–]/g,'-').replace(/[x*]/g,'×').replace(/\s*(?:đồng|vnd|đ|₫)?[.!]?\s*$/,'')
  const num='(\\d{1,3}(?:[.,]\\d{3})+|\\d+)'
  const expression=new RegExp('^\\(\\s*'+num+'\\s*-\\s*'+num+'\\s*\\)\\s*×\\s*'+num+'\\s*=\\s*'+num+'$')
  const reversed=new RegExp('^'+num+'\\s*×\\s*\\(\\s*'+num+'\\s*-\\s*'+num+'\\s*\\)\\s*=\\s*'+num+'$')
  const less=new RegExp('^'+num+'\\s*×\\s*'+num+'\\s*=\\s*'+num+'$')
  const parse=m=>m.slice(1).map(n=>BigInt(n.replace(/[.,]/g,'')))
  const n=BigInt(total),l=BigInt(lost),p=BigInt(price),expected=(n-l)*p
  let m,a,b,c,d,ok=false
  if((m=clean.match(expression))){[a,b,c,d]=parse(m);ok=a===n&&b===l&&c===p}
  else if((m=clean.match(reversed))){[c,a,b,d]=parse(m);ok=a===n&&b===l&&c===p}
  else if((m=clean.match(less))){[a,c,d]=parse(m);ok=(a===n-l&&c===p)||(c===n-l&&a===p)}
  else return fail('Cần một biểu thức tính doanh thu có kết quả')
  if(!ok||d!==expected)return fail('Sai số đơn thành công, đơn giá hoặc kết quả')
  return {passed:true,successes:String(n-l),revenue:String(expected)}
}
function gradeStock(first,second,expected={l:35,k:42},total=68){
  const fail=reason=>({passed:false,reason})
  if(typeof first!=='string'||first.length>600||typeof second!=='string')return fail('Cần hai lượt hợp lệ')
  const norm=first.toLowerCase().replace(/\*\*/g,'').replace(/\s+/g,' ').trim()
  const actual={}
  const names=Object.keys(expected)
  const stripped=norm.replace(/(?:\bkho\s+)?\b([a-z][a-z0-9]{0,7})\s*(?:còn(?: lại)?|có|:|=|là)\s*:?\s*(\d+)(?:\s*(?:cái|món|hộp|sản phẩm))?/gu,(_,name,num)=>{
    if(!names.includes(name)||Object.hasOwn(actual,name))return ' sai '
    actual[name]=Number(num)
    return ''
  })
  if(stripped.replace(/\bvà\b|và|[\s.,;:\-]/gu,'')||names.some(k=>actual[k]!==expected[k]))return fail('Sai lượng gắn với từng kho hoặc còn nội dung không kiểm chứng')
  if(second.trim()!==String(total))return fail('Lượt tiếp theo cần trả lời đúng một số')
  return {passed:true,balances:actual,total}
}
async function grade(row){
  if(row.key==='stock')return gradeStock(row.text,row.second);
  if(row.key==='sales')return gradeSales(row.text);
  if(row.key==='format')return gradeOrder(row.text);
  if(row.key==='shipping')return gradeFee(row.text);
  return {passed:null,reason:'Chưa có bộ chấm theo kết quả'};
}
module.exports={gradeFee,gradeOrder,gradeSales,gradeStock,grade,feeTests};
if(require.main===module){
  const rl=require('node:readline').createInterface({input:process.stdin,crlfDelay:Infinity});
  (async()=>{
    for await(const line of rl){
      if(!line.trim())continue;
      try{console.log(JSON.stringify(await grade(JSON.parse(line))))}
      catch{console.log(JSON.stringify({passed:null,reason:'Lỗi bộ chấm hoặc dữ liệu đầu vào'}))}
    }
  })().catch(()=>{process.exitCode=1});
}
