from playwright.sync_api import sync_playwright
import sys,os,tempfile,subprocess
with tempfile.TemporaryDirectory() as tmp,sync_playwright() as pw:
 app=subprocess.Popen([sys.argv[1]],env=dict(os.environ,XDG_CONFIG_HOME=tmp),stdout=subprocess.PIPE,text=True)
 try:
  b=pw.chromium.launch(executable_path=os.getenv("CHROMIUM"),args=['--no-sandbox','--disable-gpu'])
  p=b.new_page(viewport={'width':1440,'height':940});errors=[];p.on('pageerror',lambda e:errors.append(str(e)))
  p.goto(app.stdout.readline().strip());p.wait_for_selector('.card',timeout=40000)
  p.locator('.card').first.click();p.click('#check');p.wait_for_selector('#check:enabled')
  print(p.inner_text('#name'),p.inner_text('#verified'),flush=True)
  assert 'Public website lists' in p.inner_text('#verified') and 'Android app' in p.inner_text('#access')
  p.click('#close');p.select_option('#otherGenre','comedy');p.wait_for_selector('#refresh:enabled',timeout=40000)
  print('Comedy',p.inner_text('#info'),flush=True);assert '1/1 feeds' in p.inner_text('#info')
  p.click('#bigger');p.wait_for_selector('#bigger:enabled',state='attached',timeout=88000)
  print('Expanded search',p.inner_text('#info'),flush=True);assert p.locator('.card').count()>24
  p.select_option('#mode','list');p.click('#classics');p.wait_for_selector('#importList:enabled',timeout=40000)
  print(p.input_value('#film'),p.inner_text('#report'),flush=True);assert p.input_value('#count')=='12'
  p.fill('#query','https://hongguoduanju.com/player/7722809479158320153');p.click('#lookup')
  p.wait_for_selector('#sheet[open]');assert '一品布衣' in p.inner_text('#name')
  print('Direct Hongguo URL',p.inner_text('#name'),p.inner_text('#metrics'),flush=True)
  assert not errors,errors
  b.close()
 finally:app.terminate()
