import { SquareTerminal, FileText, CodeXml, PencilLine, Trash2, FilePlus2, Play, Square, X, Sparkles, ChevronDown, Save, Download, Copy, Undo2, History, ArrowUp, ExternalLink, Check, BookOpen, Eye, Columns2, CircleStop, Search, Globe, Plus, MessageSquare, Clock3, FlaskConical, Calculator, FileSpreadsheet, ChartColumn, ChevronLeft, ChevronRight, Ellipsis, CircleHelp, Split, WandSparkles, BookMarked, SlidersHorizontal, Database, GraduationCap, CheckCheck, Pencil, Folder, Clipboard, Image, ZoomIn, Maximize2, Minimize2, CornerDownLeft, RefreshCw, FileCode, Layers, Braces, Settings2 } from 'lucide'
const all={SquareTerminal, FileText, CodeXml, PencilLine, Trash2, FilePlus2, Play, Square, X, Sparkles, ChevronDown, Save, Download, Copy, Undo2, History, ArrowUp, ExternalLink, Check, BookOpen, Eye, Columns2, CircleStop, Search, Globe, Plus, MessageSquare, Clock3, FlaskConical, Calculator, FileSpreadsheet, ChartColumn, ChevronLeft, ChevronRight, Ellipsis, CircleHelp, Split, WandSparkles, BookMarked, SlidersHorizontal, Database, GraduationCap, CheckCheck, Pencil, Folder, Clipboard, Image, ZoomIn, Maximize2, Minimize2, CornerDownLeft, RefreshCw, FileCode, Layers, Braces, Settings2}
export function widgets(React){
 const {createElement:h}=React
 function I({name,size=18,...props}){
  return <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true" {...props}>{(all[name]||all.FileText).map(([tag,attrs],i)=>h(tag,{...attrs,key:i}))}</svg>
 }
 function Tool({icon,tip,children,className='',...rest}){
  return <button type="button" title={tip} aria-label={tip} className={'studio-tool '+className} {...rest}>{icon&&<I name={icon}/>}{children}</button>
 }
 return {I,Tool}
}
