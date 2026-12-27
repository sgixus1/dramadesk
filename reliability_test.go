package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestInterruptedTransfer(t *testing.T) {
	for _, changed := range []bool{false, true} {
		var hits atomic.Int32
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("ETag", `"v1"`)
			if hits.Add(1) == 1 {
				w.Header().Set("Content-Length", "6")
				fmt.Fprint(w, "abc")
				return
			}
			if r.Header.Get("If-Range") != `"v1"` || r.Header.Get("Range") != "bytes=3-" {
				t.Error("missing validators")
			}
			if changed {
				w.Header().Set("ETag", `"v2"`)
				fmt.Fprint(w, "new123")
				return
			}
			w.Header().Set("Content-Range", "bytes 3-5/6")
			w.WriteHeader(206)
			fmt.Fprint(w, "def")
		}))
		old := client
		client = srv.Client()
		file := filepath.Join(t.TempDir(), "media")
		err := transfer(context.Background(), srv.URL, file, 1, func(s string) { t.Log(s) })
		client = old
		srv.Close()
		b, _ := os.ReadFile(file)
		expected := "abcdef"
		if changed {
			expected = "new123"
		}
		if err != nil || string(b) != expected || hits.Load() != 2 {
			t.Fatal(err, string(b), hits.Load())
		}
	}
}
func TestArchiveSeries(t *testing.T) {
	for _, names := range [][]string{{"01 Start.mp4", "02 End.mp4"}, {"Film 02.mp4", "Film 01.mp4", "Trailer.mp4"}, {"01 A.mp4", "03 B.mp4"}, {"01 A.mp4", "01 B.mp4"}} {
		files := []map[string]string{}
		for _, n := range names {
			files = append(files, map[string]string{"name": n})
		}
		raw, _ := json.Marshal(map[string]any{"metadata": map[string]string{"identifier": "classic", "mediatype": "movies", "title": "Film"}, "files": files})
		j, e := archiveSeries("classic", strings.NewReader(string(raw)))
		if names[0] == "01 A.mp4" {
			if e == nil {
				t.Fatal(names)
			}
			continue
		}
		if e != nil || j.Count != 2 || !strings.Contains(strings.Split(j.Links, "\n")[0], "01") {
			t.Fatal(e, j)
		}
	}
}
func TestPositionRecovery(t *testing.T) {
	root := t.TempDir()
	q, e := openManager(root)
	if e != nil {
		t.Fatal(e)
	}
	for _, pos := range []int{12, 0} {
		w := httptest.NewRecorder()
		q.positions(w, httptest.NewRequest("POST", "/progress", strings.NewReader(fmt.Sprintf(`{"ID":"123","Title":"剧","At":%d,"Duration":60}`, pos))))
		q, e = openManager(root)
		if e != nil || w.Code != 200 || int(q.Progress["123"].At) != pos {
			t.Fatal(e, w.Code, q.Progress)
		}
	}
}
