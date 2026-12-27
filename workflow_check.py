"""Reproduces the reported 437-episode export and checks the three source workflows.

Usage: CHROMIUM=<browser> python workflow_check.py <DramaDesk binary> [screenshot folder]
Reads live public Hongguo metadata. The matching manifest is a fixture with unreachable hosts:
it proves matching and queueing rules only, never a Hongguo download."""
import json, os, subprocess, sys, tempfile, time
from pathlib import Path
from playwright.sync_api import sync_playwright
shots=Path(sys.argv[2]) if len(sys.argv)>2 else None
if shots: shots.mkdir(parents=True, exist_ok=True)
ID="7722534784567626814"
def manifest(n, sid=ID):
    return json.dumps(dict(Title="魔神人生：弃子问天第六季",Count=n,SeriesID=sid,LicenseURL="https://example.invalid/license",Episodes=[dict(Number=i,EpisodeID=f"ep-{i}",URL=f"https://example.invalid/{i}.mp4",SHA256=f"{i:064x}") for i in range(n,0,-1)]))
with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as d, sync_playwright() as pw:
    app=subprocess.Popen([sys.argv[1]],env=dict(os.environ,XDG_CONFIG_HOME=d),stdout=subprocess.PIPE,text=True); url=app.stdout.readline().strip(); b=pw.chromium.launch(executable_path=os.getenv("CHROMIUM"),args=["--no-sandbox","--disable-gpu"]); p=b.new_page(viewport={"width":1440,"height":1000}); errors=[]; p.set_default_timeout(10000)
    p.on("pageerror",lambda e:errors.append(str(e)))
    ok=lambda n,c,x="": (print("PASS" if c else "FAIL",n,x,flush=True), bad.append(n) if not c else None); bad=[]
    def until(js,ms=30000):
        end=time.time()+ms/1000
        while time.time()<end:
            if p.evaluate("()=>!!("+js+")"): return
            p.wait_for_timeout(80)
        raise TimeoutError(js)
    snap=lambda n: shots and p.locator("aside").screenshot(path=str(shots/n))
    T=lambda s:p.inner_text(s).replace("\n"," ")
    try:
        empty,gaps,dest=[Path(d,n) for n in("empty","gaps","films")]; [x.mkdir() for x in(empty,gaps,dest)]
        for n in range(1,438):
            if n not in(5,9,10):(gaps/f"{n:03}.mp4").write_bytes(b"x")
        p.goto(url); p.wait_for_selector("#refresh:enabled",timeout=60000)
        p.select_option("#mode","series"); ok("no title chosen", p.is_disabled("#start") and "Choose a series" in T("#seriesPanel"), T("#start"))
        p.fill("#query",ID); p.click("#lookup"); p.wait_for_selector("#sheet[open]",timeout=60000); p.click("#download")
        until("/publishes no|could not be checked/.test(document.querySelector('#seriesPanel').textContent)",60000)
        ok("source shown before export", all(x in T("#seriesPanel") for x in("437 in catalogue","3 streamable as guest","0 authorized downloads","episodes 1–437","starting at episode 4","does not bypass")), T("#seriesPanel"))
        ok("export disabled", p.is_disabled("#start"), T("#start")); p.fill("#output",str(dest))
        p.click("#listen"); p.wait_for_timeout(2500); ok("play selected explains itself","No authorized download source" in T("#warning"),T("#warning"))
        snap("2j-series.png")
        p.locator("#seriesPanel").get_by_text("Use my own files",exact=True).click(); ok("switch keeps title",p.input_value("#mode")=="local" and p.input_value("#count")=="437" and "第六季" in p.input_value("#film"))
        ok("no folder explained","does not download anything" in T("#audit"),T("#audit"))
        p.fill("#folder",str(empty)); p.wait_for_selector("#audit .problem"); p.click("#start"); seen=set(); t=time.time()
        while time.time()-t<6: p.wait_for_timeout(100); seen.add(T("#warning"))
        seen.discard(""); ok("error survives 6 s of polling",len(seen)==1 and "No MP4 files in" in T("#warning"),T("#warning")); ok("nothing queued","0" in T("#jobs"),T("#jobs"))
        snap("2j-empty.png")
        p.fill("#folder",str(gaps)); until("document.querySelector('#audit').textContent.includes('434 found')"); ok("gaps listed","Missing 3 of 437 selected episodes: 5, 9–10" in T("#audit"),T("#audit")); ok("old error cleared on edit",T("#warning")=="")
        p.click("#start"); p.wait_for_timeout(2500); ok("gap job refused, still visible","5, 9–10" in T("#warning") and "0" in T("#jobs"))
        snap("2j-gaps.png")
        p.get_by_text("Select only the 434 found").click(); until("document.querySelector('#audit').textContent.includes('434 selected · 434 found')"); ok("explicit partial selection","Partial selection · 434 of 437" in T("#audit") and not p.locator("#audit .problem").count(),T("#howmany"))
        p.select_option("#mode","series"); ok("back to series keeps status","437 in catalogue" in T("#seriesPanel") and p.is_disabled("#start"))
        until("document.querySelector('#seriesPanel').textContent.includes('publishes no')",30000)
        def load(raw):
            p.get_by_text("Add authorized list",exact=True).click(); p.fill("#manifest",raw); p.click("#importList"); p.wait_for_selector("#importList:enabled",timeout=30000); return T("#report")
        for name,raw in(("wrong title","archive:undersea-kingdom-1936"),("wrong count",manifest(436)),("wrong series ID",manifest(437,"7722558818290256921"))):
            r=load(raw); ok("list rejected: "+name,"List rejected" in r and p.is_disabled("#start") and "第六季" in p.input_value("#film"),r)
        load(manifest(437)); ok("matching list enables one-click download",p.is_enabled("#start") and p.is_visible("#sourceCard") and "437 authorized downloads" in T("#seriesPanel") and p.input_value("#mode")=="series",T("#start")+" | "+T("#howmany"))
        snap("2j-matched.png")
        p.click("#start"); p.locator("#jobs").filter(has_text="Queue · 1").wait_for(); p.locator(".job").filter(has_text="Failed").wait_for(state="attached",timeout=45000)
        s=p.locator(".job").first.text_content(); ok("series mode queues every episode; dead host is a network error","Missing" not in s and "episode" in s.lower(),s[:260])
        p.get_by_text("Clear manifest",exact=True).click(); ok("clearing blocks again",p.is_disabled("#start") and "0 authorized downloads" in T("#seriesPanel"))
        p.fill("#query","7722558818290256921"); p.click("#lookup"); p.wait_for_selector("#sheet[open]",timeout=60000); p.click("#download"); until("/publishes no|could not/.test(document.querySelector('#seriesPanel').textContent)",60000); ok("other title replaces status","第六季" not in T("#seriesPanel"),T("#seriesPanel")[:70])
        ok("no page errors",not errors,str(errors)); print("RESULT","FAILED "+str(bad) if bad else "ALL PASS")
    finally: b.close(); app.terminate(); app.wait()
    sys.exit(bool(bad))
