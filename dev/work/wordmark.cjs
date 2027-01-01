// Render the typeset name with the packaged Inter Bold font. No artwork is
// required. Node + Playwright are only needed when changing the wordmark.
const fs=require('node:fs'),path=require('node:path')
const {chromium}=require('playwright')
process.chdir(path.resolve(__dirname,'../..'))
const save=(file,data)=>fs.writeFileSync(file,data)
const u16=n=>{const b=Buffer.alloc(2);b.writeUInt16LE(n);return b}
const u32=n=>{const b=Buffer.alloc(4);b.writeUInt32LE(n);return b}
const join=(...xs)=>Buffer.concat(xs)
const name=Buffer.from('.rsrc\0\0\0')
function resources(png){
 const info=join(Buffer.from([192,192,0,0]),u16(1),u16(32),u32(png.length))
 const group=join(u16(0),u16(1),u16(1),info)
 save('src/ChatAI.ico',join(group,u32(22),png))
 // AMD64 COFF with a single .rsrc section, RT_ICON 2 and RT_GROUP_ICON 1.
 const node=(...pairs)=>join(Buffer.alloc(14),u16(pairs.length),...pairs.map(([id,off])=>join(u32(id),u32(off))))
 const sub=n=>0x80000000+n
 const leaf=(start,size)=>join(u32(start),u32(size),Buffer.alloc(8))
 const pad=Buffer.alloc((8-png.length%8)%8)
 const groupOffset=160+png.length+pad.length
 const rsrc=join(node([3,sub(32)],[14,sub(80)]),node([2,sub(56)]),node([1033,128]),
   node([1,sub(104)]),node([1033,144]),leaf(160,png.length),leaf(groupOffset,20),
   png,pad,group,u16(2),Buffer.alloc(4))
 const end=60+rsrc.length
 const header=join(u16(0x8664),u16(1),u32(0),u32(end+20),u32(1),u16(0),u16(0x104))
 const section=join(name,Buffer.alloc(8),u32(rsrc.length),u32(60),u32(end),u32(0),u16(2),u16(0),u32(0x40000040))
 const relocation=at=>join(u32(at),u32(0),u16(3))
 const sym=join(name,u32(0),u16(1),u16(0),u16(3),u32(4))
 save('src/chatai_windows_amd64.syso',join(header,section,rsrc,relocation(128),relocation(144),sym))
}
async function main(){
 const browser=await chromium.launch({executablePath:process.env.TEST_CHROMIUM||undefined,args:['--disable-gpu','--no-zygote','--single-process']})
 try{
  const p=await browser.newPage()
  const font=fs.readFileSync('app/700Bold.woff').toString('base64')
  await p.evaluate(async b=>{
   const font=new FontFace('Brand','url(data:font/woff;base64,'+b+')')
   document.fonts.add(await font.load())
  },font)
  async function word(w,h){
   const result=await p.evaluate(([w,h])=>{
    const c=document.createElement('canvas')
    c.width=w;c.height=h
    const x=c.getContext('2d')
    if(w===h){
     x.fillStyle='#191919'
     x.beginPath();x.roundRect(0,0,w,h,Math.round(w*.21));x.fill()
    }
    const size=Math.round(w*.298)
    x.font=size+'px Brand'
    x.letterSpacing=(-size*.055)+'px'
    const m=x.measureText('ChatAI')
    x.fillStyle=w===h?'white':'#191919'
    x.fillText('ChatAI',(w-m.actualBoundingBoxRight+m.actualBoundingBoxLeft)/2,(h+m.actualBoundingBoxAscent-m.actualBoundingBoxDescent)/2)
    return c.toDataURL('image/png').split(',')[1]
   },[w,h])
   return Buffer.from(result,'base64')
  }
  const small=await word(192,192)
  save('app/chat-192.png',small);save('app/chat-512.png',await word(512,512))
  const full=await word(1254,426)
  save('ChatAI.png',full);save('app/ChatAI.png',full)
  resources(small)
 }finally{await browser.close()}
}
main().catch(err=>{console.error(err);process.exitCode=1})
