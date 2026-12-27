from playwright.sync_api import sync_playwright
import tempfile,subprocess,os,json
with tempfile.TemporaryDirectory() as d,sync_playwright() as pw:
 a=subprocess.Popen([os.environ['DESK_BINARY']],env=dict(os.environ,XDG_CONFIG_HOME=d),stdout=subprocess.PIPE,text=True)
 b=pw.chromium.launch(executable_path=os.getenv('CHROMIUM'),args=['--no-sandbox','--disable-gpu']);p=b.new_page();p.goto(a.stdout.readline().strip());p.click('#importer summary')
 clips=[dict(number=i,url=f'https://example.invalid/{i}.mp4') for i in (2,1)]
 for n in (3,2):
  p.fill('#manifest',json.dumps(dict(title="测试",count=n,episodes=clips)));p.click('#importList');p.wait_for_selector('#importList:enabled')
  print(p.inner_text('#report'),flush=True)
  if n==3: assert p.input_value('#film')==''
 assert p.input_value('#links').splitlines()==[v['url'] for v in reversed(clips)] and p.input_value('#count')=='2'
 print('Manifest UI validation and ordering passed')
 b.close();a.terminate()
