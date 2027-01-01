"""Exercise four real, local models sequentially via the on-device measurement panel."""
from switch_real import *
def check_all(p):
 errors=[]
 p.on('pageerror',lambda exc:errors.append(str(exc)))
 p.on('crash',lambda *_:errors.append('page crashed'))
 p.on('dialog',lambda d:d.accept())
 p.set_default_timeout(18000)
 p.goto(url+'/')
 p.locator('#check-open').click()
 p.locator('#check-plan').select_option('core')
 expect(p.locator('#check-availability')).to_contain_text('Tệp đã đủ')
 p.locator('#check-run').click()
 expect(p.locator('#check-run')).to_have_text('Dừng đo')
 p.locator('#check-run').click()
 expect(p.locator('#check-save')).to_be_visible(timeout=35000)
 assert not workers()
 log('OK panel cancelled; worker released')
 p.locator('#check-run').click()
 expect(p.locator('#check-run')).to_have_text('Dừng đo')
 expect(p.locator('#check-results article')).to_have_count(4)
 expected=['mini','four','pro','nova']
 old=()
 start=time.monotonic()
 while True:
  if Path('results/halt').exists():return
  data=client.get('/api/status').json()
  rep=data.get('check')
  assert rep
  statuses=tuple((row['ID'],row['Phase']) for row in rep['Rows'])
  assert [id for id,ph in statuses]==expected
  assert len(workers())<=1
  if statuses!=old:log('states',statuses,round(time.monotonic()-start,1));old=statuses
  if rep['Phase']!='running':break
  assert time.monotonic()-start<1920
  p.wait_for_timeout(900)
 expect(p.locator('#check-save')).to_be_visible(timeout=30000)
 with p.expect_download() as got:p.locator('#check-save').click()
 report=json.loads(got.value.path().read_text())
 Path('results/check-four.json').write_text(json.dumps(report,ensure_ascii=False,indent=2))
 for row in report['Rows']:
  log('measurement',row['ID'],row['Phase'],row['Device'],row['ReadyMS'],row['RequestMS'],row['GenerationTPS'],row['Released'],row['Problem'])
 assert report['Phase']=='complete' and [x['ID'] for x in report['Rows']]==expected
 for row in report['Rows']:
  assert row['Phase']=='ok' and row['Released'] and row['ReadyMS'] and row['RequestMS'] and row['EndToEndTPS']>0
 assert not errors and not workers() and 'RunID' not in report
 p.reload()
 p.locator('#check-open').click()
 expect(p.locator('#check-plan')).to_have_value('core')
 expect(p.locator('#check-results article')).to_have_count(4)
 p.locator('#check-close').click()
 expect(p.locator('#go')).to_be_enabled()
 log('OK all engines released, JSON report, reload and model selection')
if __name__=='__main__':
 with server('run/chat'),browser() as p:check_all(p)
