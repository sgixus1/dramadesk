from playwright.sync_api import sync_playwright
import os, tempfile,subprocess,sys
from pathlib import Path
with tempfile.TemporaryDirectory() as d,sync_playwright() as pw:
 folder=Path(d,'episodes');folder.mkdir()
 for n in [1,2,3]:
  subprocess.run(['ffmpeg','-v','error','-f','lavfi','-i','testsrc2=size=120x180','-f','lavfi','-i','sine=frequency='+str(220*n),'-t','4','-c:v','libx264',str(folder/f'{n}.mp4')],check=True)
 app=subprocess.Popen([sys.argv[1]],env=dict(os.environ,XDG_CONFIG_HOME=d),stdout=subprocess.PIPE,text=True)
 try:
  b=pw.chromium.launch(executable_path=os.getenv('CHROMIUM'),args=['--no-sandbox','--disable-gpu'])
  p=b.new_page();errors=[];p.on('pageerror',lambda e:errors.append(str(e)));p.goto(app.stdout.readline().strip())
  p.wait_for_selector('#refresh:enabled');p.click('button[data-route=horror]');p.wait_for_selector('button[data-route=horror][aria-pressed=true]')
  print('Horror',p.inner_text('#info'),flush=True)
  assert p.locator('.card').count()>0
  for k,v in dict(film='Navigation',count='3',folder=str(folder),output=d).items():p.fill('#'+k,v)
  p.click('#listen');p.wait_for_selector('#next:enabled');p.click('#next')
  assert p.input_value('#episode')=='1'
  p.select_option('#speed','1.5');p.wait_for_timeout(400)
  assert p.eval_on_selector('#video','v=>v.playbackRate===1.5')
  p.click('#back')
  for _ in range(100):
   if p.eval_on_selector('#video','v=>v.readyState>=2 && !v.paused'):break
   p.wait_for_timeout(60)
  p.eval_on_selector('#video','v=>v.currentTime=3.7')
  for _ in range(100):
   if p.input_value('#episode')=='1':break
   p.wait_for_timeout(60)
  assert p.input_value('#episode')=='1'
  p.click('#screen button');print('Local player next, previous, speed and automatic advance passed',flush=True)
  p.click('#howmany');p.locator('#parts button').nth(1).click();p.click('#start');p.click('#work summary')
  p.wait_for_selector('#history .job')
  with p.expect_download() as dl:p.get_by_text('Chapters TXT',exact=True).click()
  text=Path(dl.value.path()).read_text()
  assert '00:00 Episode 1' in text and 'Episode 3' in text and 'Episode 2' not in text,text
  print('Chapters TXT verified',flush=True)
  p.click('#history .job button:first-child')
  p.wait_for_selector('#next:enabled')
  labels=p.locator('#episode option').all_text_contents();print(labels,flush=True)
  assert labels==['Episode 1','Episode 3']
  p.click('#next');assert p.eval_on_selector('#video','v=>v.currentTime>=3.9')
  p.eval_on_selector('#video','v=>{v.pause();v.currentTime=5.2}')
  p.click('#screen button');p.wait_for_selector('#keep:not([hidden])')
  p.close();app.terminate();app.wait()
  app=subprocess.Popen([sys.argv[1]],env=dict(os.environ,XDG_CONFIG_HOME=d),stdout=subprocess.PIPE,text=True)
  p=b.new_page();p.on('pageerror',lambda e:errors.append(str(e)));p.goto(app.stdout.readline().strip())
  p.click('#resume button:first-child')
  for _ in range(100):
   if p.eval_on_selector('#video','v=>v.currentTime>5'):break
   p.wait_for_timeout(60)
  assert p.eval_on_selector('#video','v=>v.currentTime>5')
  print('Playback position restored after full application restart',flush=True)
  p.click('#screen button');p.click('#watchLog');p.wait_for_selector('#logItems article')
  assert 'Navigation' in p.inner_text('#logItems')
  print('Watch history persisted',flush=True)
  assert not errors,errors
  print('Chapter navigation passed',flush=True)
 finally:app.terminate()
