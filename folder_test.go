package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func touch(t *testing.T, dir string, names ...string) string {
	t.Helper()
	for _, n := range names {
		if e := os.WriteFile(filepath.Join(dir, n), []byte(n), 0600); e != nil {
			t.Fatal(e)
		}
	}
	return dir
}

func TestEpisodeRanges(t *testing.T) {
	for want, in := range map[string][]int{"": nil, "7": {7}, "5, 9–10": {5, 9, 10}, "1–3": {1, 2, 3}} {
		if got := episodeRanges(in); got != want {
			t.Fatalf("%v: %q, want %q", in, got, want)
		}
	}
	var odd []int
	for i := 1; i < 60; i += 2 {
		odd = append(odd, i)
	}
	if got := episodeRanges(odd); !strings.HasSuffix(got, "23, …") {
		t.Fatal(got)
	}
}

// The reported failure: a 437-episode title exported from a folder without media.
func TestFolderProblems(t *testing.T) {
	gaps := t.TempDir()
	for i := 1; i <= 437; i++ {
		if i != 5 && i != 9 && i != 10 {
			touch(t, gaps, fmt.Sprintf("%03d.mp4", i))
		}
	}
	for _, c := range []struct{ name, dir, want string }{
		{"blank", "", "does not download anything"},
		{"relative", "episodes", "full path"},
		{"absent", filepath.Join(gaps, "none"), "Cannot open"},
		{"empty", t.TempDir(), "No MP4 files in"},
		{"other files", touch(t, t.TempDir(), "001.mkv", "notes.txt"), "No MP4 files in"},
		{"unnumbered", touch(t, t.TempDir(), "trailer.mp4"), "None of the 1 MP4"},
		{"out of range", touch(t, t.TempDir(), "Episode 1 1080.mp4"), "reads as episode 1080, outside 1–437"},
		{"repeated", touch(t, t.TempDir(), "1.mp4", "01.mp4"), "both read as episode 1"},
		{"gaps", gaps, "Missing 3 of 437 selected episodes: 5, 9–10."},
	} {
		_, e := sources(Job{Folder: c.dir, Count: 437})
		if e == nil || !strings.Contains(e.Error(), c.want) {
			t.Fatalf("%s: %v", c.name, e)
		}
	}
	a, e := sources(Job{Folder: gaps, Count: 437, Selected: []int{4, 6, 437}})
	if e != nil || len(a) != 3 || filepath.Base(a[2]) != "437.mp4" {
		t.Fatal("partial selection of present files", a, e)
	}
	if _, e = sources(Job{Folder: gaps, Count: 437, Selected: []int{4, 5}}); e == nil || !strings.Contains(e.Error(), "Missing 1 of 2 selected episodes: 5.") {
		t.Fatal(e)
	}
	for _, bad := range [][]int{{2, 1}, {0}, {438}} {
		if _, e = sources(Job{Folder: gaps, Count: 437, Selected: bad}); e == nil {
			t.Fatal("accepted selection", bad)
		}
	}
	inspect := func(j Job) (found []int, problem string) {
		raw, _ := json.Marshal(j)
		w := httptest.NewRecorder()
		inspectFolder(w, httptest.NewRequest("POST", "/folder", strings.NewReader(string(raw))))
		var v struct {
			Found   []int
			Problem string
		}
		if json.Unmarshal(w.Body.Bytes(), &v) != nil || v.Found == nil {
			t.Fatal(w.Code, w.Body.String())
		}
		return v.Found, v.Problem
	}
	if found, problem := inspect(Job{Folder: gaps, Count: 437}); len(found) != 434 || !strings.Contains(problem, "5, 9–10") {
		t.Fatal(len(found), problem)
	} else if _, problem = inspect(Job{Folder: gaps, Count: 437, Selected: found}); problem != "" {
		t.Fatal(problem)
	}
}

func TestEmptyFolderNeverQueued(t *testing.T) {
	q, e := openManager(filepath.Join(t.TempDir(), "state"))
	if e != nil {
		t.Fatal(e)
	}
	out := t.TempDir()
	for _, dir := range []string{"", t.TempDir()} {
		if e = q.change("add", "", Job{Title: "剧", Count: 437, Folder: dir, Output: out}, Show{}); e == nil || len(q.Jobs) != 0 {
			t.Fatal(dir, e, len(q.Jobs))
		}
	}
}

func TestProtectedPlayer(t *testing.T) {
	const page = `<script>window._ROUTER_DATA = {"loaderData":{"player_(series_id)/page":{"series_id":"77","protectedPlayback":%t,"seriesDetail":{"episode_cnt":437,"accessible_episode_cnt":3}}}}</script>`
	for _, locked := range []bool{true, false} {
		a, ok := publicStatus([]byte(fmt.Sprintf(page, locked)), "77")
		if !ok || a.Protected != locked || a.Count != 437 || *a.Reported != 3 {
			t.Fatal(ok, a)
		}
	}
}

func TestArchiveGapMessage(t *testing.T) {
	raw := `{"metadata":{"identifier":"classic","mediatype":"movies","title":"Film"},"files":[{"name":"01 A.mp4"},{"name":"04 B.mp4"}]}`
	if _, e := archiveSeries("classic", strings.NewReader(raw)); e == nil || !strings.Contains(e.Error(), "Internet Archive item has 2 numbered MP4 files but none for episode 2") {
		t.Fatal(e)
	}
}
