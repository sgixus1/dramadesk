package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOrderedFeeds(t *testing.T) {
	for _, s := range []string{`#EXTM3U
#PLAYLIST:Film
#EXTINF:3,One
https://example.org/a.mp4
https://example.org/b.mp4`, `<rss xmlns:itunes="https://example.org"><channel><title>Film</title><item><itunes:episode>2</itunes:episode><enclosure type="video/mp4" url="https://example.org/b.mp4"/></item><item><itunes:episode>1</itunes:episode><enclosure type="video/mp4" url="https://example.org/a.mp4"/></item></channel></rss>`} {
		j, e := readSeries([]byte(s))
		if e != nil || j.Count != 2 || j.Title != "Film" || j.Links != "https://example.org/a.mp4\nhttps://example.org/b.mp4" {
			t.Fatal(j, e)
		}
	}
	for _, s := range []string{"#EXTM3U\n#EXT-X-KEY:METHOD=AES-128\nhttps://example.org/a.mp4", "#EXTM3U\nfile:///a.mp4", "#EXTM3U\nhttps://example.org/a.mp4\nhttps://example.org/a.mp4", `<rss><channel><title>A</title><item><episode>2</episode><enclosure type="video/mp4" url="https://example.org/b.mp4"/></item></channel></rss>`} {
		if _, e := readSeries([]byte(s)); e == nil {
			t.Fatal("unexpected success", s)
		}
	}
}
func TestFeedPlayback(t *testing.T) {
	mux := http.NewServeMux()
	sv := httptest.NewTLSServer(mux)
	defer sv.Close()
	mux.HandleFunc("/feed", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "#EXTM3U\n%s/1.mp4\n%s/2.mp4", sv.URL, sv.URL)
	})
	mux.HandleFunc("/2.mp4", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "bytes=1-3" {
			http.Error(w, "range", 400)
			return
		}
		w.Header().Set("Content-Type", "video/mp4")
		w.WriteHeader(206)
		fmt.Fprint(w, "abc")
	})
	old := client
	client = sv.Client()
	defer func() { client = old }()
	out := httptest.NewRecorder()
	importSeries(out, httptest.NewRequest("POST", "/series", strings.NewReader(sv.URL+"/feed")))
	var p playlist
	response := httptest.NewRecorder()
	p.prepare(response, httptest.NewRequest("POST", "/playlist", bytes.NewReader(out.Body.Bytes())))
	var data struct{ Key string }
	json.Unmarshal(response.Body.Bytes(), &data)
	if data.Key == "" {
		t.Fatal(response.Body.String())
	}
	req := httptest.NewRequest("GET", "/watch", nil)
	req.Header.Set("Range", "bytes=1-3")
	w := httptest.NewRecorder()
	p.stream(w, req, data.Key+"/2")
	if w.Code != 206 || w.Body.String() != "abc" {
		t.Fatal(w.Code)
	}
	w = httptest.NewRecorder()
	p.stream(w, req, data.Key+"/3")
	if w.Code != 404 {
		t.Fatal(w.Code)
	}
}
