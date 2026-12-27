package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSeriesEndToEnd(t *testing.T) {
	d := t.TempDir()
	ctx := context.Background()
	for i := 1; i <= 2; i++ {
		if _, e := tool(ctx, d, "ffmpeg", "-v", "error", "-f", "lavfi", "-i", fmt.Sprintf("color=c=0x%06x:size=120x180", i*7000000), "-f", "lavfi", "-i", fmt.Sprintf("sine=frequency=%d", 220*i), "-t", "1", "-c:v", "libx264", fmt.Sprint(i, ".mp4")); e != nil {
			t.Fatal(e)
		}
	}
	mux := http.NewServeMux()
	server := httptest.NewTLSServer(mux)
	defer server.Close()
	mux.Handle("/", http.FileServer(http.Dir(d)))
	mux.HandleFunc("/series", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"title":"Series","count":2,"episodes":[{"number":2,"url":"%s/2.mp4"},{"number":1,"url":"%s/1.mp4"}]}`, server.URL, server.URL)
	})
	old := client
	client = server.Client()
	defer func() { client = old }()
	res := httptest.NewRecorder()
	importSeries(res, httptest.NewRequest("POST", "/series", strings.NewReader(server.URL+"/series")))
	var j Job
	if e := json.Unmarshal(res.Body.Bytes(), &j); e != nil || j.Links != server.URL+"/1.mp4\n"+server.URL+"/2.mp4" {
		t.Fatal(e, res.Body.String())
	}
	j.Output = d
	j.Original = true
	manager, e := openManager(filepath.Join(d, "library"))
	if e != nil {
		t.Fatal(e)
	}
	manager.Lock()
	e = manager.change("add", "", j, Show{})
	manager.Unlock()
	if e != nil {
		t.Fatal(e)
	}
	waitFor(t, manager, 0, "Saved")
	file, e := os.ReadFile(filepath.Join(d, "Series.mp4"))
	if e != nil {
		t.Fatal(e)
	}
	req := httptest.NewRequest("GET", "/watch/test", nil)
	req.Header.Set("Range", "bytes=30-79")
	out := httptest.NewRecorder()
	media(out, req, "saved/"+manager.Jobs[0].ID, manager)
	if out.Code != 206 || !bytes.Equal(out.Body.Bytes(), file[30:80]) {
		t.Fatal(out.Code)
	}
	if _, err := signature(ctx, d, filepath.Join(d, "Series.mp4")); err != nil {
		t.Fatal("chaptered output cannot be reused", err)
	}
	t.Log("HTTPS manifest sorted, downloaded, merged and served correct playback range")
}
func TestRejectBadSeries(t *testing.T) {
	for _, list := range []string{`[]`, `[{"number":1,"url":"https://example.com/a"},{"number":1,"url":"https://example.com/b"}]`, `[{"number":1,"url":"http://example.com/a"},{"number":2,"url":"https://example.com/b"}]`, `[{"number":1,"url":"https://example.com/a"},{"number":2,"url":"https://example.com/a"}]`} {
		if _, e := readSeries([]byte(`{"title":"Test","count":2,"episodes":` + list + `}`)); e == nil {
			t.Fatal(list)
		}
	}
	j := Job{Links: "https://example.com/a\nhttps://example.com/b", Count: 2, Selected: []int{2}, Subs: "full.srt"}
	if _, e := sources(j); e == nil {
		t.Fatal("accepted mistimed subtitles")
	}
}
