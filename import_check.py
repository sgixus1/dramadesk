from playwright.sync_api import sync_playwright
import tempfile,subprocess,os,json
with tempfile.TemporaryDirectory() as d,sync_playwright() as pw:
 a=subprocess.Popen([os.environ['DESK_BINARY']],env=dict(os.environ,XDG_CONFIG_HOME=d),stdout=subprocess.PIPE,text=True)
 b=pw.chromium.launch(executable_path=os.getenv('CHROMIUM'),args=['--no-sandbox','--disable-gpu']);p=b.new_page();p.goto(a.stdout.readline().strip());p.select_option('#mode','list')
 clips=[dict(number=i,url=f'https://example.invalid/{i}.mp4') for i in (2,1)]
 for n in (3,2):
  p.fill('#manifest',json.dumps(dict(title="测试",count=n,episodes=clips)));p.click('#importList');p.wait_for_selector('#importList:enabled')
  print(p.inner_text('#report'),flush=True)
  if n==3: assert p.input_value('#film')==''
 assert p.input_value('#links').splitlines()==[v['url'] for v in reversed(clips)] and p.input_value('#count')=='2'
 print('Manifest UI validation and ordering passed')
 feeds=[
 ("order.m3u", "#EXTM3U\n#PLAYLIST:Ordered\nhttps://example.invalid/1.mp4\nhttps://example.invalid/2.mp4"),
 ("series.rss", '<rss><channel><title>Feed</title><item><episode>2</episode><enclosure type="video/mp4" url="https://example.invalid/2.mp4"/></item><item><episode>1</episode><enclosure type="video/mp4" url="https://example.invalid/1.mp4"/></item></channel></rss>')]
 for name,data in feeds:
  p.fill('#film','')
  with p.expect_response(lambda resp: resp.url.endswith('/series')) as loaded:
   p.set_input_files('#file',{'name':name,'mimeType':'text/plain','buffer':data.encode()})
  assert loaded.value.ok
  p.wait_for_timeout(250)
  assert p.input_value('#film') in ('Ordered','Feed') and p.input_value('#links').splitlines()==[v['url'] for v in reversed(clips)]
  print(name,'file import passed')
 b.close();a.terminate()
