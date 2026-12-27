from playwright.sync_api import sync_playwright
from PIL import Image
import os,sys,io,tempfile,subprocess,zxingcpp
with tempfile.TemporaryDirectory() as profile,sync_playwright() as pw:
 proc=subprocess.Popen([sys.argv[1]],stdout=subprocess.PIPE,text=True,env=dict(os.environ,XDG_CONFIG_HOME=profile))
 try:
  browser=pw.chromium.launch(executable_path=os.getenv('CHROMIUM'),args=['--no-sandbox','--disable-gpu'])
  p=browser.new_page();errors=[];p.on('pageerror',lambda e:errors.append(str(e)))
  p.goto(proc.stdout.readline().strip());p.wait_for_selector('#refresh:enabled',timeout=40000)
  p.fill('#query','7722558818290256921');p.click('#lookup');p.wait_for_selector('#sheet[open]',timeout=50000)
  p.click('#check');p.wait_for_selector('#publicPages a',timeout=45000)
  urls=p.locator('#publicPages a').evaluate_all('a=>a.map(x=>x.href)')
  print('Guest series pages:',len(urls),p.inner_text('#verified'),flush=True)
  assert len(urls)>=2
  p.locator('#publicPages button').nth(1).click()
  qr=p.locator('#mobileQR');qr.evaluate('n=>n.decode()')
  decoded=zxingcpp.read_barcode(Image.open(io.BytesIO(qr.screenshot())))
  assert decoded and decoded.text==urls[1]
  print('QR decoded and matched published episode 2 page',flush=True)
  p.click('#mobile button');p.click('#close');p.click('#watchLog');p.wait_for_selector('#log[open]')
  assert 'No watch history' in p.inner_text('#logInfo')
  assert not errors,errors
 finally:proc.terminate()
