const {test,before}=require('node:test')
const assert=require('node:assert/strict')
let plus
before(async()=>{plus=await import('../../app/plus.js')})
const tree=(type,attrs,...children)=>typeof type==='function'?type(attrs):{type,attrs,children:children.flat(2)}
const collect=node=>node&&typeof node==='object'?[node,...node.children.flatMap(collect)]:[]
test('Defaults for legacy preferences and invalid values',()=>{
 assert.deepEqual(plus.responseMode({style:'detail'}),{style:'detail',role:'general'})
 assert.deepEqual(plus.responseMode({style:'toString',role:'%%'}),{style:'normal',role:'general'})
})
test('Each role selects the intended prompt and leaves strict formats in force',()=>{
 const expected={general:'',learn:'gia sư',code:'tên hàm',write:'Biên tập',analysis:'suy luận'}
 for(const [id] of plus.chatModes){
   const hint=plus.guide('Chỉ xuất JSON hợp lệ',[],id)
   assert.ok(hint.includes(expected[id]))
   assert.match(hint,/Chỉ xuất JSON/)
   assert.match(plus.guide('Dựa vào tài liệu', [{}],id),/đúng dữ kiện/)
 }
 assert.equal(plus.guide('Xin chào',[],'general').trim(),'')
})
test('Rendered selector toggles controls and preserves the other preference',()=>{
 const Picker=plus.replySettings({createElement:tree})
 let state={role:'general',style:'short'}
 const select=(open,busy=false)=>collect(Picker({mode:state,open,temporary:true,choose:s=>state=s,busy})).filter(n=>n.type==='button')
 assert.equal(select(false).length,1)
 const buttons=select(true)
 assert.equal(buttons.length,9)
 assert.ok(select(true,true).every(b=>b.attrs.disabled))
 buttons.find(b=>b.attrs.key==='code').attrs.onClick()
 assert.deepEqual(state,{role:'code',style:'short'})
 select(true).find(b=>b.attrs.key==='detail').attrs.onClick()
 assert.deepEqual(state,{role:'code',style:'detail'})
 assert.equal(select(true).filter(b=>b.attrs['aria-pressed']).length,2)
})
test('Temporary sessions use local state and reset on leaving',()=>{
 const src=require('node:fs').readFileSync(require('node:path').resolve(__dirname,'../../app/app.js'),'utf8')
 assert.match(src,/replyMode = p \? temporaryMode : Plus.responseMode\(oa\)/)
 assert.match(src,/if\(p\)setTemporaryMode\(value\);else ot\(value\)/)
 assert.match(src,/x\(B\),setTemporaryMode\(Plus.responseMode\(\)\)/)
 assert.match(src,/style: replyMode.style,/)
 assert.match(src,/Plus.guide\(ha,Bn,replyMode.role\)/)
})
