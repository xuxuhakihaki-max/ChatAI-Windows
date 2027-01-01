export * from './studio.jsx'
export {calculate} from './numbers.js'
export * from './context.js'
import {shippingTool} from './shipping.js'
import {orderJSON} from './structured.js'
import {salesTool} from './sales.js'
import {stockTool} from './stock.js'

export {shippingTool,orderJSON,salesTool,stockTool}
export function localTask(question,history=[]){
  return shippingTool(question)||orderJSON(question)||salesTool(question)||stockTool(question,history)
}
export * from './vault.js'
export * from './backup.js'
export * from './versions.jsx'
export * from './modes.jsx'
export * from './documents.js'
export * from './live.jsx'
export {proposalFor} from './edits.js'
export * from './sources.js'
export * from './composer.js'
export * from './web.js'
export * from './web-sources.jsx'
export {contextHistory} from './history.js'

export * from './voice.jsx'

export * from './phone.js'

export * from './agent.jsx'
