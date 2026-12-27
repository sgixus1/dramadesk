package main

import (
	"encoding/json"
	"fmt"
	"image/png"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestGuestPages(t *testing.T) {
	raw := []byte(`<script type="application/ld+json">{"@graph":[{"@type":"TVSeason","episode":[{"episodeNumber":2,"url":"https://hongguoduanju.com/player/123/b"},{"episodeNumber":1,"url":"https://hongguoduanju.com/player/123"},{"episodeNumber":3,"url":"https://hongguoduanju.com/player/999/x"},{"episodeNumber":4,"url":"https://example.org/player/123/z"},{"episodeNumber":8,"url":"https://hongguoduanju.com/player/123/r"}]}]}</script>`)
	a := publishedPages(raw, "123", 5)
	if len(a) != 2 || a[0].Number != 1 || a[1].Number != 2 {
		t.Fatal(a)
	}
	for _, link := range []string{a[0].URL, "https://example.org/player/123", "https://hongguoduanju.com/player/123?token=1"} {
		w := httptest.NewRecorder()
		handoff(w, httptest.NewRequest("GET", "/phone/token?page="+url.QueryEscape(link), nil))
		if link == a[0].URL {
			if _, e := png.Decode(w.Body); e != nil {
				t.Fatal(e)
			}
		} else if w.Code != 404 {
			t.Fatal("untrusted QR accepted")
		}
	}
}
func TestGuestWatchHistory(t *testing.T) {
	dir := t.TempDir()
	q, e := openManager(dir)
	if e != nil {
		t.Fatal(e)
	}
	post := func(path, body string) []Position {
		t.Helper()
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		if path == "/progress" {
			q.positions(w, r)
		} else {
			q.history(w, r)
		}
		if w.Code != 200 {
			t.Fatal(w.Body.String())
		}
		var a []Position
		if json.Unmarshal(w.Body.Bytes(), &a) != nil {
			t.Fatal("invalid response")
		}
		return a
	}
	post("/progress", `{"ID":"123","Title":"Preview","At":4,"Duration":10}`)
	if len(post("/progress", `{"ID":"123","Title":"Preview","At":0,"Duration":10,"Completed":true}`)) != 0 {
		t.Fatal("finished preview still in resume")
	}
	q, e = openManager(dir)
	if e != nil {
		t.Fatal(e)
	}
	a := post("/history", "")
	if len(a) != 1 || !a[0].Completed || a[0].At != 10 {
		t.Fatal(a)
	}
	post("/progress", fmt.Sprintf(`{"ID":"list/%s","Title":"Episodes","At":4,"Number":3,"Duration":10}`, strings.Repeat("b", 64)))
	if len(post("/history", `{"Op":"remove","ID":"123"}`)) != 1 {
		t.Fatal("remove")
	}
	post("/history", `{"Op":"clear"}`)
	q, e = openManager(dir)
	if e != nil || len(q.Progress)+len(q.History) != 0 {
		t.Fatal("clear")
	}
}
