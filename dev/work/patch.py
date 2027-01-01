from pathlib import Path
old=Path('base/app')
ui=Path('build/ChatAI/app')
s=(old/'app.js').read_text()
def sub(a,b,n=1):
 global s
 assert s.count(a)==n,(a,s.count(a))
 s=s.replace(a,b)
def before(a,b):sub(a,b+a)
def after(a,b):sub(a,a+b)
s='import * as Plus from "./plus.js";\n'+s
before('    let s = document.createElement("button");\n    ((s.type = "button"),\n      (s.textContent = "Sao chép mã")',"""    const editCode=document.createElement("button")
    editCode.type="button";editCode.className="open-code";editCode.dataset.lang=n
    editCode.textContent="Mở mã";editCode.title="Mở mã trong bản thảo";r.appendChild(editCode)
""")
before('      o.target.closest(".codebar button") &&',"""      if(o.target.closest(".open-code")){
        const code=o.target.closest("pre").querySelector("code").textContent
        return window.dispatchEvent(new CustomEvent("chatai-edit-code",{detail:{text:code,lang:o.target.dataset.lang}}))
      }
""")
after('const Desk = deskFactory(ne,n0,Lf), jsx=L.jsx, jxs=L.jsxs',"""
const Work=Plus.splitStudio(ne,n0,Lf,(value,config)=>fI.sanitize(value,config),(messages,signal,progress)=>Km(kh.find(m=>m.id==="pc"),messages,signal,progress))
""")
after('function gE() {',"""
  const [page,setPage]=ne.useState(null), [studioBusy,setStudioBusy]=ne.useState(false),dirty=ne.useRef(false)
""")
sub('F = !!le || !!P;', '''F = !!le || !!P || studioBusy;
  const books=e?.notebooks||[]
  const closePage=()=>{
    if(dirty.current&&!window.confirm("Bản thảo chưa lưu. Đóng và bỏ thay đổi?"))return false
    setPage(null);return true
  }
  const openPage=doc=>{
    if(F||!closePage())return
    ye();A(false)
    setPage(p||!doc.tag?doc:books.find(v=>v.tag===doc.tag)||doc)
  }
  function openAnswer(msg){openPage(Plus.newPage("markdown",msg.edited??msg.text,W?.title,msg.refs||[],msg.id))}
  const savePage=doc=>{
    if(p||o.current||!Plus.isNotebook(doc))return false
    je({notebooks:[doc,...(t.current.notebooks||[]).filter(v=>v.id!==doc.id)]})
    return true
  }
  const dropPage=doc=>{
    if(!window.confirm("Xóa “"+doc.title+"” cùng các phiên bản của bản thảo này?"))return
    if(page?.id===doc.id&&!closePage())return
    je({notebooks:books.filter(v=>v.id!==doc.id)})
  }
  ne.useEffect(()=>{
    const show=ev=>{if(ev.detail?.text&&ev.detail?.lang)openPage(Plus.newPage(ev.detail.lang,ev.detail.text))}
    window.addEventListener("chatai-edit-code",show)
    return ()=>window.removeEventListener("chatai-edit-code",show)
  })
''')
before('  return { chats: e.chats, memory:', '''  if(e.notebooks!=null&&(!t(e.notebooks,Plus.isNotebook)||!l(e.notebooks)))throw Error("Bản thảo không hợp lệ.")
''')
sub('projects:e.projects||[], guidance:e.guidance||""','projects:e.projects||[], notebooks:e.notebooks||[],guidance:e.guidance||""')
sub('className: "root " + (d ?', 'className: "root " + (page?"studio-open ":"") + (d ?')
before('              jxs("button",{disabled:F||p,onClick:()=>te("projects"', '''              jxs("button",{disabled:F,onClick:()=>te("shelf",{title:"Bản thảo"}),children:[jsx(Work.I,{name:"Columns2"}),"Bản thảo",!!books.length&&!p&&jsx("small",{children:books.length})]}),
''')
before('              We==="draft"', '''              We==="shelf"&&jsx(Work.Shelf,{books:p?[]:books,open:openPage,drop:dropPage,temporary:p}),
''')
sub('onClick:()=>te("draft",{title:"Bản thảo",msg:C})','onClick:()=>openAnswer(C)',2)
sub('C.edited&&jxs("button"', '(C.edited||(!p&&books.some(v=>v.tag===C.id)))&&jxs("button"')
before('      c &&\n        (0, L.jsxs)(\n          yb,', '''      page&&jsx(Work.Studio,{initial:page,close:closePage,save:savePage,copy:Hl,busy:!!le||!!P,temporary:p,stored:p?null:books.find(v=>v.id===page.id),busyChange:setStudioBusy,dirtyChange:v=>{dirty.current=v}},page.id),
''')
after('    let U = () => {\n      sessionStorage.removeItem("pc-resume")','\n      if(!closePage()){ye();return}')
sub('            (je(B), filter(""),Ba(),','            if(!closePage())return; dirty.current=false; (je(B), filter(""),Ba(),')
sub('        (je({ chats: [], memory: [], files: [], projects:[],guidance:"" })','        if(!closePage())return; (je({ chats: [], memory: [], files: [], notebooks:[],projects:[],guidance:"" })')
sub('và tài liệu trong trình duyệt này?',', bản thảo và tài liệu trong trình duyệt này?')
sub('trí nhớ ,','trí nhớ,')
sub('            " tài liệu? Dữ liệu','            " tài liệu và " + B.notebooks.length + " bản thảo? Dữ liệu')
sub('if (tt.current || Le ||','if (studioBusy||tt.current || Le ||')
sub('        (je({ files: e.files.filter((U) => U.id !== C.id), chats: pe.map(B) })','        (je({ files: e.files.filter((U) => U.id !== C.id), chats: pe.map(B),notebooks:books.map(v=>({...v,refs:v.refs.filter(item=>item.id!==C.id)})) })')

sub('Desk.smart(ha,ea)||','Plus.checkMissing(ha,ea)||(!ea.length&&Plus.calculate(ha))||Desk.smart(ha,ea)||')
before('      if (Ct) Nt = xf("assistant", Ct.text, { via: Ct.via });','      if(!Ct&&!ea.length&&!chosen&&!img&&!B){Ct=await Plus.lessonOutput(ha,Sl.signal);Lt(Sl.signal)}\n')
sub('nb(ha, ea, U.id === "pc" ? 5 : 3)', 'Plus.evidence(ha,ea,Re,ob,U.id==="pc"?6:3)')
sub('l.map((h, I) => "[" + (I + 1) + "] " + u(h.text)).join(\x60\n\x60)','Plus.promptRefs(l,u)')
sub('Bạn không truy cập web.', 'Nếu cần thông tin mới, gợi ý người dùng đính kèm nguồn qua Tra cứu. Không tự nhận đã tìm trên web.')
before('        if(!p) nr[0].content+=','        nr[0].content+=Plus.guide(ha,Bn,oa.role)\n')
sub('m = n ? 9e3 : l.length', 'm = n ? Math.min(14000,Math.max(1800,21800-i.join("").length-e.length)) : l.length')

# extensions
(ui/'app.js').write_text(s)
