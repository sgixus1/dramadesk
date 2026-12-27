package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompile(t *testing.T) {
	d := t.TempDir()
	ctx := context.Background()
	for _, s := range []string{"02", "01"} {
		if _, e := tool(ctx, d, "ffmpeg", "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=120x180", "-f", "lavfi", "-i", "sine=frequency="+s+"00", "-t", "1", s+".mp4"); e != nil {
			t.Fatal(e)
		}
	}
	j := Job{Folder: d, Title: "电影", Output: filepath.Join(d, "out"), Count: 3}
	if _, e := sources(j); e == nil {
		t.Fatal("missing episode accepted")
	}
	j.Count = 2
	a, e := sources(j)
	if e != nil || !strings.HasSuffix(a[0], "01.mp4") {
		t.Fatal(a, e)
	}
	j.Subs = filepath.Join(d, "film.srt")
	os.WriteFile(j.Subs, []byte("1\n00:00:00,000 --> 00:00:00,700\n你好\n"), 0600)
	if e = run(ctx, j, func(s string) { t.Log(s) }); e != nil {
		t.Fatal(e)
	}
	if e = run(ctx, j, func(string) {}); e == nil {
		t.Fatal("overwrite")
	}
	s := httptest.NewTLSServer(http.FileServer(http.Dir(d)))
	defer s.Close()
	old := client
	client = s.Client()
	defer func() { client = old }()
	j.Title = "Original"
	j.Original = true
	if e = run(ctx, j, func(s string) { t.Log(s) }); e != nil {
		t.Fatal(e)
	}
	res, err := tool(ctx, d, "ffprobe", "-v", "error", "-select_streams", "v", "-show_entries", "stream=width,height", "-of", "csv=p=0", filepath.Join(j.Output, "Original.mp4"))
	if err != nil || res != "120,180" {
		t.Fatal(res, err)
	}
	j.Original = false
	j.GPU = true
	j.Title = "Wide"
	j.Wide = true
	j.Links = s.URL + "/01.mp4\n" + s.URL + "/02.mp4"
	if e = run(ctx, j, func(s string) { t.Log(s) }); e != nil {
		t.Fatal(e)
	}
	j.Links = s.URL + "/01.mp4\n" + s.URL + "/01.mp4"
	if _, e = sources(j); e == nil {
		t.Fatal("duplicate accepted")
	}
}
func TestCatalog(t *testing.T) {
	s := catalog([]byte(`_ROUTER_DATA = {"series_id":"1","series_title":"剧","episode_cnt":12}`))
	if len(s) != 1 || s[0].Count != 12 {
		t.Fatal(s)
	}
}
