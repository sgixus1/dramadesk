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
 p.fill('#query',target);p.locator('.card').first.click();title=p.inner_text('#name');print(title,p.inner_text('#access'),flush=True)
 p.click('#fav');p.locator("#fav").filter(has_text="Saved").wait_for()
 p.click('#use')
 for k,v in dict(film='Phase2C',count='2',folder=str(clips),output=d).items():p.fill('#'+k,v)
 p.click('#start');p.wait_for_selector('#history .job',state='attached',timeout=25000)
 print(p.text_content('#history'),flush=True);assert Path(d,'Phase2C.mp4').exists()
 p.close();app.terminate();app.wait()
 start();p.click('#saved');p.wait_for_selector('.card');assert p.locator('.card').count()==1 and p.inner_text('.card strong')==title
 assert 'Phase2C' in p.text_content('#history');print('Restored favourite and history. Browser errors:',errors,flush=True)
 assert not errors
 app.terminate();b.close()
