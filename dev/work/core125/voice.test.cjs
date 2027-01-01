const {test}=require('node:test')
const assert=require('node:assert/strict')
const audio=import('../../../src/ui/voice-audio.js')
test('PCM uses 16 kHz signed little endian, independent of input device sample frequency',async()=>{
 const {encodeMic}=await audio
 for(const rate of [44100,48000,16000]){
  const buf=Buffer.from(encodeMic([new Float32Array(rate).fill(-.5)],rate),'base64')
  assert.equal(buf.length,32000)
  assert.equal(buf.readInt16LE(28),-16383)
 }
})
test('speech gate rejects clicks and quiet room, bounds pre-roll',async()=>{
 const {segmenter}=await audio
 const v=segmenter(48000)
 for(let i=0;i<1000;i++){
  const state=v.push(new Float32Array(1024).fill(i===2?.22:.001))
  assert.equal(state.started,false)
  assert.ok(v.frames.length<=22)
  if(i===999)assert.ok(state.idle)
 }
})
test('speech gate keeps buffered lead-in then submits on a pause or duration cap',async()=>{
 const {segmenter}=await audio
 const v=segmenter(48000)
 for(let i=0;i<22;i++)v.push(new Float32Array(1024))
 for(let i=0;i<14;i++)v.push(new Float32Array(1024).fill(.11))
 assert.ok(v.frames.length>24)
 let last
 for(let i=0;i<45;i++)last=v.push(new Float32Array(1024))
 assert.ok(last.done)
 const other=segmenter(48000)
 for(let i=0;i<1370;i++)last=other.push(new Float32Array(1024).fill(.2))
 assert.ok(last.done)
})
test('local readout omits URLs, citation tokens and long text while keeping the full message intact',async()=>{
 const {briefReply}=await audio
 const input='**Đây là kết quả.** [1, 2] https://example.org '+('trả lời '.repeat(120))
 const spoken=briefReply(input)
 assert.ok(spoken.startsWith('Đây là kết quả.')&&!spoken.includes('http')&&!spoken.includes('[')&&spoken.length<=220)
 assert.ok(input.includes('[1, 2]'))
})
test('quick intent prefilter excludes ordinary Auto Web Search and indirect requests',async()=>{
 const {couldOpen}=await import('../../../app/plus.js')
 for(const text of ['Mở YouTube.','Mở Zalo','mở Chrome','Tìm trên Google C++?','tìm YouTube hài Việt','tìm kiếm trên google: gì cũng được'])assert.ok(couldOpen(text),text)
 for(const text of ['Tin tức Việt Nam','tìm trên web thời tiết hôm nay','Chỉ tôi cách mở YouTube','mở YouTube\nnội dung khác','Viết giúp tôi câu mở Chrome'])assert.equal(couldOpen(text),false)
})
