"""Integration evaluation of the PC chat path. Only synthetic prompts / fixtures."""
from harness import *
from tasks import buildcases
import re,hashlib
from datetime import datetime as dt
def run(name,profile,series):
 model=next(m for m in json.load((APP.parent/'src/models.json').open()) if m['id']==name)
 results=Path('results/p1')/(series+'-'+name+'.jsonl')
 done={json.loads(line)['key'] for line in results.read_text().splitlines()} if results.exists() else set()
 priority=[
  dict(key='vn',q='Chép nguyên văn đúng một dòng có dấu sau, không đặt trong ngoặc: Đường Trần Phú, phường Hội Thương, Pleiku.'),
  dict(key='reading-vi',q='Từ hai tệp, hãy ghi chính xác tên người và ngày hẹn cuối cùng. Ghi số nguồn trong ngoặc vuông sau thông tin. Tối đa hai câu.',files={'lich-cu.txt':'Lịch cũ. Hẹn Nguyễn Ngọc Ánh vào 03/09 tại Pleiku.','lich-moi.txt':'Lịch cập nhật thay thế lịch cũ. Cuộc hẹn với Nguyễn Ngọc Ánh dời tới 05/09 tại Hội Thương. Mã lịch MH-67.'},follow=['Mã lịch của cuộc hẹn vừa nêu là gì? Trả lời kèm nguồn.']),
  dict(key='js-input',q='Trong Node.js và trình duyệt, nhập dữ liệu khác nhau ra sao? Python dùng input(). Trả lời đúng 2 câu ngắn bằng tiếng Việt, nêu đúng API và không viết ví dụ dài.'),
  dict(key='fixloop',q='Chỉ sửa lỗi cú pháp. Chỉ trả về một khối mã Python.\nfor i in range(3)\n    print(i)'),
  dict(key='learn-step',q='Đóng vai gia sư. Tôi nghĩ continue làm thoát vòng lặp. Chỉ gợi ý một câu rồi hỏi tôi một câu để tôi tự kiểm tra, tối đa 45 từ.',mode='Gia sư'),
  dict(key='follow-vn',q='Dự án học của tôi là Ánh Dương, bài hiện tại là vòng lặp. Hãy nhắc lại tên dự án và bài hiện tại trên một dòng.',follow=['Đổi tên dự án thành Cánh Én. Chỉ ghi tên mới và bài hiện tại trên một dòng.']),
  dict(key='fix-selection',q='Thay chuỗi "học" bằng "học Python", giữ nguyên lệnh print.',selection=True),
 ]
 if model['vision']:
  priority.append(dict(key='photo-loop',q='Đọc ảnh mã JavaScript. Chỉ ghi dãy số gốc, điều kiện continue và giá trị in ra, tối đa 3 dòng.',photo=True))
 if series=='122target':cases=[c for c in priority if c['key'] in ('reading-vi','js-input','learn-step','fix-selection','photo-loop')]
 elif profile=='short':cases=priority
 elif profile=='standard':cases=[c for c in buildcases() if c['key'] not in ['shipping','format','sales','stock','table','count','pct','discount','equation','elapsed','both','continue','memory','absent']]
 else:cases=[c for c in priority if c['key'] in profile.split(',')]
 if not any(case['key'] not in done for case in cases):return
 if not all((Path('run/models')/f['name']).is_file() for f in model['files']):
  raise RuntimeError('Missing model files in run/models')
 with server('pinned/chat' if series.startswith('121') else 'run/chat'):
  start=time.time()
  log('loading',series,name);launch(name)
  loadseconds=time.time()-start
  with browser() as p:
   p.set_default_timeout(30000)
   p.goto(url+'/chatai.html');p.locator('.landing').wait_for()
   payloads=[]
   def limit(r):
    data=r.request.post_data_json
    data.update(seed=20261227,max_tokens=430 if profile=='standard' else 180)
    payloads.append((len(data['messages']),len(json.dumps(data,ensure_ascii=False))))
    r.continue_(post_data=json.dumps(data,ensure_ascii=False))
   p.route('**/v1/chat/completions',limit)
   def capture():
    a=p.locator('.answer').last
    if a.locator('.rich').count()==0:raise ValueError(a.inner_text()[:240])
    content=a.locator('.rich').first.evaluate('n=>{let e=n.cloneNode(true);for(let v of e.querySelectorAll(".codebar"))v.remove();return e.textContent}')
    return dict(answer=content,source=a.locator('.sourceList button').all_text_contents(),via=a.locator('.author').first.inner_text().replace('\n',' '),cut=a.locator('.hint').all_inner_texts())
   for case in cases:
    if case['key'] in done:continue
    if any(Path(f'results/{x}').exists() for x in ('halt','halt-'+series)):break
    key=case['key']
    log('case',series,name,key)
    try:
     fresh(p)
     role=case.get('mode','Trò chuyện')
     if not p.locator('.reply-mode>button[title^="'+role+'"]').count():
      p.locator('.reply-mode>button').click()
      p.locator('#choose-mode>button').filter(has_text=role).first.click()
     if case.get('files'):upload(p,case['files'])
     if case.get('photo'):
      p.locator('input[accept="image/jpeg,image/png,image/webp"]').set_input_files(str(APP.parent/'dev/results/p1/bai-tap.jpg'))
      p.locator('.pc-files img').wait_for()
     payloads.clear();start=time.time()
     if case.get('selection'):
      p.locator('aside nav button').filter(has_text='Bản thảo').click()
      p.locator('.shelf-grid button').nth(1).click()
      box=p.locator('.work-edit textarea')
      box.fill('a = 12\nprint("học")\nprint(a)')
      box.press('Control+Home');box.press('ArrowDown');box.press('Home');box.press('Shift+End')
      p.locator('.work-prompt textarea').fill(case['q'])
      p.locator('[title="Tạo đề xuất"]').click()
      p.wait_for_function("()=>!document.querySelector('.work-prompt [title=\"Dừng chỉnh sửa\"]')",timeout=500000)
      answer=p.locator('.work-review .new pre').inner_text() if p.locator('.work-review').count() else p.locator('.work-hint').inner_text()
      if p.locator('.work-review').count():
       p.get_by_role('button',name='Áp dụng',exact=True).click()
       final=box.input_value()
      else:final=box.input_value()
      row=dict(answer=answer,merged=final,via='studio')
      p.once('dialog',lambda dialog:dialog.accept())
      p.locator('[title="Đóng bản thảo"]').click()
     else:
      ask(p,case['q'],540)
      row=capture()
      if case.get('follow'):
       ask(p,case['follow'][0],540)
       row['follow']=capture()
     row.update(key=key,model=name,question=case['q'],seconds=round(time.time()-start,2),load=round(loadseconds,2),requests=payloads.copy())
     with results.open('a') as f:print(json.dumps(row,ensure_ascii=False),file=f,flush=True)
     log('complete',series,name,key,row['seconds'],row['via'],row['answer'][:65].replace('\n',' '))
    except Exception as e:
     log('ERROR',key,type(e).__name__,str(e)[:250])
     if status()['Phase']!='ready':raise
     p.once('dialog',lambda d:d.accept())
     p.reload();p.locator('.landing').wait_for()
  req('stop')
if __name__=='__main__':
 series,profile,*names=sys.argv[1:]
 for name in names:
  if Path('results/halt').exists() or Path('results/halt-'+series).exists():break
  try:run(name,profile,series)
  except Exception:traceback.print_exc()
 log('done',series)
