from fixture import *
def run(p,s):
 issues=[]
 p.on('pageerror',lambda error:issues.append(str(error)))
 load(p)
 s.next=lambda req:['Đoạn mã mẫu\n\n~~~js\n'+'console.log(4); '*50+'\n~~~\n\n|Tên|Giá|\n|---|---|\n|'+'từ'*100+'|30.000|\n']
 ask(p,'Kiểm tra giao diện.',20)
 widths=[(1920,1080),(1366,768),(1024,650),(900,600),(768,560),(640,570),(390,844),(350,580)]
 for w,h in widths:
  p.set_viewport_size(dict(width=w,height=h))
  p.wait_for_timeout(250)
  p.locator('.reply-mode>button').click()
  p.locator('.reply-picker').wait_for()
  result=p.evaluate("""()=>{
    const selectors=['.reply-mode>button','.reply-picker','.composer','.send','.thread','.reply-length>button:last-child']
    return [document.documentElement.scrollWidth,...selectors.map(sel=>{
      const n=document.querySelector(sel),r=n.getBoundingClientRect()
      return [sel, ...[r.left,r.top,r.right,r.bottom].map(Math.round),n.scrollHeight-n.clientHeight]
    })]
  }""")
  bad=[a for a in result[1:] if a[1]<-1 or a[2]<-1 or a[3]>w+1 or a[4]>h+1]
  if bad or result[0]>w:log('WARN',w,h,bad,'total width',result[0])
  else:log('OK',w,h,'picker and composer within window')
  if w in (1366,900,390):p.screenshot(path=f'results/window-{w}.png')
  p.keyboard.press('Escape')
  expect(p.locator('.reply-picker')).to_have_count(0)
 assert not issues,issues
if __name__=='__main__':
 with fixture() as s,browser() as p:run(p,s)
