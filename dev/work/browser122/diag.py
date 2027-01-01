from harness import *
from playwright.sync_api import expect
def machine(p,model='mini'):
 p.goto(url)
 p.locator('.model').first.wait_for()
 assert p.locator('.model').count()==5
 log('model list',p.locator('.model b').all_inner_texts())
 p.locator('#check-open').click()
 p.locator('#check-plan').select_option(model)
 p.screenshot(path='results/machine.png')
 expect(p.locator('#check-run')).to_be_enabled()
 p.locator('#check-run').click()
 p.locator('#check-save').wait_for(timeout=150000)
 with p.expect_download() as event:p.locator('#check-save').click()
 result=json.loads(event.value.path().read_bytes().decode('utf-8-sig'))
 log('download',result['Version'],result['Phase'],result['Rows'][0]['Phase'],result['Rows'][0]['Released'])
 assert result['Rows'][0]['Released'] and result['Rows'][0]['Phase']=='ok'
 Path('results/browser-measure.json').write_text(json.dumps(result,ensure_ascii=False,indent=2))
 p.locator('#check-close').click()
 p.locator('.model').filter(has_text='Mini').click()
 p.locator('#go').click()
 p.locator('.landing').wait_for(timeout=60000)
 log('chat UI available')
 p.screenshot(path='results/landing121.png')
if __name__=='__main__':
 with server('run/chat'),browser() as p:
  try:machine(p)
  except Exception:
   log('DOM',p.locator('body').inner_text()[-750:]);raise
