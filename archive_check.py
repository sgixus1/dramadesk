"""Live range checks without retaining media files."""
import json,sys,subprocess,tempfile,os,urllib.request,concurrent.futures
with tempfile.TemporaryDirectory() as tmp:
 app=subprocess.Popen([sys.argv[1]],env=dict(os.environ,XDG_CONFIG_HOME=tmp),stdout=subprocess.PIPE,text=True)
 try:
  base,key=app.stdout.readline().strip().split('#')
  def post(path,data):
   req=urllib.request.Request(base+path,data=data,headers={'X-Key':key})
   with urllib.request.urlopen(req,timeout=50) as response:return json.load(response)
  j=post('series',b'https://archive.org/details/undersea-kingdom-1936')
  assert j['Count']==12 and j['Links'].splitlines()[0].endswith('01%20Beneath%20the%20Ocean%20Floor.mp4')
  print(j['Title'],j['Count'],flush=True)
  pl=post('playlist',json.dumps(j).encode())
  def check(i):
   req=urllib.request.Request(base+'watch/'+key+'/playlist/'+pl['key']+'/'+str(i),headers={'Range':'bytes=0-1023'})
   with urllib.request.urlopen(req,timeout=60) as response:
    data=response.read(1024);assert data[4:8]==b'ftyp' and response.status==206
    print(i,response.status,response.headers.get('Content-Range'),flush=True)
  with concurrent.futures.ThreadPoolExecutor(3) as pool:list(pool.map(check,range(1,13)))
  print('All 12 MP4 range checks passed')
 finally:app.terminate()
