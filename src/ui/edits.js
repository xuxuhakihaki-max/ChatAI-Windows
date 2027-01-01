// Build a reviewable, single-range change. Offsets match a native textarea
// (UTF-16 code units). Never find-and-replace another occurrence elsewhere.
export function proposalFor(text,range,raw,code){
 const [start,end]=range||[0,text.length]
 if(!Number.isInteger(start)||!Number.isInteger(end)||start<0||end>text.length||end<start)throw Error('Hãy chọn lại đoạn cần sửa.')
 const original=text.slice(start,end),left=text.slice(0,start),right=text.slice(end)
 const result=raw.replace(/\r\n?/g,'\n')
 const fenced=result.match(/^\s*(\x60{3}|~{3})[^\n]*\n([\s\S]*?)\n\1[ \t]*\n?\s*$/)
 let next=(fenced?fenced[2]:result).trimEnd().replace(/^(?:[ \t]*\n)+/,'')
 if(!next.trim())throw Error('Đề xuất chưa hoàn tất. Chọn đoạn ngắn hơn và thử lại.')
 if(range){
   // Reject an echoed document or repeated context instead of guessing what
   // to discard. Ignore short whitespace-only fragments.
   const before=left.slice(-600).trim(),after=right.slice(0,600).trim()
   const check=next.trim()
   if((before.length>=6&&check.startsWith(before)&&!original.trim().startsWith(before))||
      (after.length>=6&&check.endsWith(after)&&!original.trim().endsWith(after))){
     throw Error('Đề xuất lặp lại phần ngoài vùng chọn. Bản gốc vẫn còn. Hãy yêu cầu chỉ trả về đoạn đã chọn.')
   }
   if(!original.trim())throw Error('Hãy chọn đoạn có chữ hoặc mã cần sửa.')
   const leading=original.match(/^\s*/)[0],trailing=original.match(/\s*$/)[0]
   if(code){
     // If the selection starts after the indentation, the prefix is already
     // in "left". Restore it only on subsequent lines of the replacement.
     const first=(left+leading).split('\n').at(-1)
     const indent=/^[ \t]*$/.test(first)?first:''
     const lines=next.split('\n')
     const base=lines[0].match(/^[ \t]*/)[0]
     next=lines.map((line,i)=>{
       if(!i)return line.trimStart()
       if(!line.trim())return ''
       return indent+(base&&line.startsWith(base)?line.slice(base.length):line)
     }).join('\n')
   }else next=next.trim()
   next=leading+next+trailing
 }else if(code&&text.endsWith('\n'))next+='\n'
 const merged=left+next+right
 if(merged.length>100000)throw Error('Kết quả quá dài để lưu.')
 return {original,next,merged,base:text,start,end}
}
