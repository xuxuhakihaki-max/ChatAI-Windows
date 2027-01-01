import {validSourceLink} from './web.js'
import {validNumbers} from './sources.js'
import {responseMode} from './modes.jsx'
import {isNotebook} from './studio.jsx'
import {limitVariants} from './versions.jsx'

export function readBackup(e) {
  let a = (o, n = 1e3) => typeof o == "string" && o.length <= n,
    t = (o, n) => Array.isArray(o) && o.every(n),
    l = (o) =>
      o.every((n) => n && a(n.id, 100) && n.id && Number.isFinite(n.ts)) &&
      new Set(o.map((n) => n.id)).size === o.length;
  const pathOK = o => !!o &&
    t(
          o.messages,
          (n) =>
            ["assistant", "user"].includes(n?.role) &&
            a(n.text, 5e4) && (n.edited==null||a(n.edited,5e4)) &&
            (!n.via || a(n.via)) &&
            (n.fileIDs==null || (t(n.fileIDs,id=>a(id,100)) && n.fileIDs.length<=3)) &&
            (n.lostFile==null||typeof n.lostFile==='boolean') &&
            (!n.docs || t(n.docs, (u) => a(u))) &&
            (n.lostSource==null||typeof n.lostSource==="boolean") &&
            (n.refs==null||validNumbers(n.refs)) &&
            (!n.refs ||
              t(
                n.refs,
                (u) =>
                  a(u?.name) && validSourceLink(u) &&
                  a(u?.text, 1800) &&
                  Number.isInteger(u.part) &&
                  Number.isInteger(u.page) &&
                  a(u.id),
              )),
        ) &&
        l(o.messages) &&
        (!o.docs || (t(o.docs, (n) => a(n)) && o.docs.length<=3))
  const orderOK=k=>Number.isInteger(k)&&k>=0&&k<=limitVariants
  const versionsOK=chat=>{
    if(chat.variants==null)return chat.order==null||chat.order===0
    if(!Array.isArray(chat.variants)||chat.variants.length>limitVariants||!orderOK(chat.order))return false
    const orders=new Set([chat.order])
    for(const path of chat.variants){
      if(!pathOK(path)||path.variants!=null||!Number.isFinite(path.ts)||!orderOK(path.order)||orders.has(path.order))return false
      orders.add(path.order)
    }
    return Math.max(...orders)===orders.size-1
  }
  if (
    e?.v !== 1 ||
    !t(
      e.chats,
      (o) =>
        a(o?.title, 200) && (o.project==null || a(o.project,100)) &&
        typeof o.pinned == "boolean" &&
        pathOK(o) && versionsOK(o),
    ) ||
    !l(e.chats) ||
    !t(
      e.memory,
      (o) =>
        a(o?.key, 6e3) &&
        a(o.text, 15e3) &&
        ["note", "lesson", "fact"].includes(o.kind),
    ) ||
    !l(e.memory) ||
    !t(
      e.files,
      (o) =>
        a(o?.name) &&
        a(o.ext) &&
        Number.isInteger(o.length) && o.length>=0 && o.length<=450000 &&
        t(o.pages, (n) => a(n?.text, 45e4) && Number.isInteger(n.n)) && o.pages.length<=150 && o.pages.reduce((n,p)=>n+p.text.length,0)<=450000,
    ) ||
    !l(e.files)
  )
    throw Error(
      "Tệp không phải bản sao ChatAI hợp lệ.",
    );
  if((e.guidance!=null&&!a(e.guidance,1200))||(e.projects!=null&&!t(e.projects,x=>a(x.id,100)&&a(x.name,60)&&a(x.prompt,1400))))throw Error()
  if(Object.hasOwn(e,"notebooks")&&(!t(e.notebooks,isNotebook)||!l(e.notebooks)))throw Error("Bản thảo không hợp lệ.")
  return { chats: e.chats, memory: e.memory, files: e.files, projects:e.projects||[], notebooks:e.notebooks||[],guidance:e.guidance||"" };
}

export function backupSnapshot(profile){
  // A current profile without notebooks must keep the same restore protection
  // as 1.1. Mark preference transfer independently of the notebook list.
  const {composerEpoch,...portable}=profile
  return {...portable,replyPreferences:1,options:{...profile.options,...responseMode(profile.options)}}
}

export function restoreData(source,base){
  const value=readBackup(source)
  const legacy=!Object.hasOwn(source,'notebooks')
  if(legacy)value.notebooks=base.notebooks||[]
  // Never import device/model or privacy preferences from someone else's file.
  if((!legacy||source.replyPreferences===1)&&source.options?.role&&source.options?.style){
    const next=responseMode(source.options)
    if(next.role===source.options.role&&next.style===source.options.style)value.options={...base.options,...next}
  }
  return {value,legacy}
}
