import {fold} from './numbers.js'

// Keep free-form questions on the language model. Add runtime facts only for
// JavaScript input tasks. These are also used to explain actual QuickJS errors.
export function inputContext(question){
 const q=fold(question)
 if(!/\b(node(?:\.?js)?|javascript|js|javas|trinh duyet|quickjs)\b/.test(q)||
  !/\b(input|stdin|readline|prompt|nhap (?:lieu|du lieu|tu |ten|gia tri|so|vao)|ban phim)\b/.test(q))return ''
 const tips=['Phân biệt môi trường nhập dữ liệu. Python có input(). JavaScript chuẩn không có hàm input().']
 if(/\b(node(?:\.?js)?|terminal|console|vs ?code|cmd)\b/.test(q)||!/\b(trinh duyet|browser|html)\b/.test(q))
   tips.push('Node.js trong terminal không có sẵn prompt hay window. process.stdin là luồng, không phải hàm. Ví dụ CommonJS dùng const rl = require("node:readline").createInterface({input: process.stdin, output: process.stdout}); rl.question("Tên? ", ten => { console.log(ten); rl.close(); });')
 if(/\b(trinh duyet|browser|html|web)\b/.test(q)||!/\b(node(?:\.?js)?|terminal|cmd)\b/.test(q))
   tips.push('Trình duyệt có window.prompt() hoặc đọc .value của ô nhập HTML. Không cần gửi HTTP để nhập, document.write chỉ ghi ra trang.')
 if(/\b(chatai|quickjs|ban thao)\b/.test(q))
   tips.push('Trong ChatAI, ô Đầu vào cấp các dòng cho prompt() và readline() của QuickJS. Đây chỉ là mô phỏng cục bộ, không có DOM hay npm.')
 return tips.join(' ')+' Chỉ nêu môi trường, ví dụ và độ dài người dùng yêu cầu.'
}
export function runtimeHint(language,message){
 if(language!=='javascript')return ''
 if(/\bReferenceError\b[^\n]*\binput\b/i.test(message))
  return 'input() là hàm của Python. Trong bản thảo JavaScript, điền ô Đầu vào rồi dùng const ten = prompt("Tên? "); để lấy một dòng. Trong terminal Node.js, dùng node:readline với process.stdin.'
 if(/\bReferenceError\b[^\n]*\b(window|document|navigator|localStorage)\b/.test(message))
  return 'Bản thảo JavaScript chạy bằng QuickJS, chỉ có đầu vào và đầu ra văn bản. Mã dùng DOM cần môi trường trình duyệt. Có thể dùng prompt() để thử nhập một dòng ở đây.'
 if(/Thư viện .+ không có trong chế độ chạy thử/.test(message))
  return 'QuickJS chỉ mô phỏng một phần của fs và readline cho dữ liệu nhập. Các thư viện Node.js khác cần được chạy trong môi trường Node.js phù hợp.'
 return ''
}
