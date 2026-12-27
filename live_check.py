from playwright.sync_api import sync_playwright
from pathlib import Path
import sys,subprocess,tempfile,os
with tempfile.TemporaryDirectory() as d,sync_playwright() as pw:
 b=pw.chromium.launch(executable_path=os.getenv('CHROMIUM'),args=['--no-sandbox','--disable-gpu'])
 errors=[]
 def start():
  global app,p
  app=subprocess.Popen([sys.argv[1]],env=dict(os.environ,XDG_CONFIG_HOME=d),stdout=subprocess.PIPE,text=True)
  p=b.new_page();p.on('pageerror',lambda e:errors.append(str(e)));p.goto(app.stdout.readline().strip());p.wait_for_selector('.card',timeout=40000);print(p.inner_text('#info'),flush=True)
 clips=Path(d,'episodes');clips.mkdir()
 for n in [1,2]:
  subprocess.run(['ffmpeg','-v','error','-f','lavfi','-i','testsrc2=size=120x180','-f','lavfi','-i','sine=frequency='+str(220*n),'-t','1','-c:v','libx264',str(clips/f'{n}.mp4')],check=True)
 start()
 before=p.locator('.card').count();p.click('#more');p.locator("#info").filter(has_text="Page 2 · 3/3").wait_for(timeout=40000);print(p.inner_text('#info'),flush=True)
 assert p.locator('.card').count()>before
 target=p.locator('.card strong').first.inner_text()
 p.select_option('#sort',index=2);assert p.locator('.card').count()>before
 p.select_option('#sort',index=0)
 p.click('#preview')
 p.locator('#notice').filter(has_text='Loading video').wait_for(state='hidden',timeout=50000)
 p.wait_for_timeout(2200)
 info=p.eval_on_selector('#video','v=>[v.currentTime,v.videoWidth,v.videoHeight,v.error?.message]')
 print('Live preview',info,flush=True);assert info[0]>0 and info[1]>0
 p.click('#screen button')
 p.fill('#query',target);p.locator('.card').first.click();title=p.inner_text('#name');print(title,p.inner_text('#access'),flush=True)
 p.click('#fav');p.locator("#fav").filter(has_text="Saved").wait_for()
 p.click('#use')
 for k,v in dict(film='Phase2D',count='2',folder=str(clips),output=d).items():p.fill('#'+k,v)
 p.click('#start');p.wait_for_selector('#history .job',state='attached',timeout=25000)
 print(p.text_content('#history'),flush=True);assert Path(d,'Phase2D.mp4').exists()
 p.click('#work summary');p.click('#history .job button:first-child')
 p.wait_for_timeout(1200);assert p.eval_on_selector('#video','v=>v.currentTime>0')
 p.click('#screen button');p.click('#howmany');p.locator('#parts button').first.click()
 p.click('#start');p.locator('#history .job').nth(1).wait_for(state='attached',timeout=20000)
 assert Path(d,'Phase2D [EP 2].mp4').exists()
 print('Local playback and partial export passed',flush=True)
 p.close();app.terminate();app.wait()
 start();p.click('#saved');p.wait_for_selector('.card');assert p.locator('.card').count()==1 and p.inner_text('.card strong')==title
 assert 'Phase2D' in p.text_content('#history');print('Restored favourite and history. Browser errors:',errors,flush=True)
 assert not errors
 app.terminate();b.close()
