import {tableReply} from './tables.js'
import {unzipSync,strFromU8} from 'fflate'
import {evidence,rankChunks} from './retrieval.js'

function readXML(buffer){
  try{
    const doc=unzipSync(buffer,{filter:f=>f.name==='word/document.xml'&&f.originalSize<8500000})['word/document.xml']
    if(!doc||doc.byteLength>=8500000)throw Error()
    const xml=strFromU8(doc)
    if(/<!DOCTYPE|<!ENTITY/i.test(xml))throw Error()
    return xml
  }catch{throw Error('Tệp DOCX hỏng, được bảo vệ hoặc quá lớn.')}
}
function readText(bytes){
  const [a,b]=bytes
  const utf16=a===255&&b===254?'utf-16le':a===254&&b===255?'utf-16be':null
  let text
  try{text=new TextDecoder(utf16||'utf-8',{fatal:true}).decode(bytes)}
  catch{throw Error('Không nhận ra bảng mã. Hãy lưu tệp văn bản dạng UTF-8 hoặc UTF-16 có BOM.')}
  if(/[\0-\x08\x0e-\x1f]/.test(text))throw Error('Tệp chứa dữ liệu nhị phân. Hãy chọn tệp văn bản.')
  return text.replace(/\r\n?/g,'\n')
}
self.onmessage=async ({data})=>{
  try{
    const {file,kind,question,files,previous,limit}=data
    if(kind==='table'){
      self.postMessage({result:tableReply(file,data.task)})
    }else if(kind==='search'){
      const result=evidence(question,files,[{role:'user',text:previous}],rankChunks,limit)
      self.postMessage({result})
    }else{
      const bytes=new Uint8Array(await file.arrayBuffer())
      self.postMessage({result:kind==='docx'?readXML(bytes):readText(bytes)})
    }
  }catch(err){self.postMessage({error:err.message||'Không thể đọc tài liệu này.'})}
}
