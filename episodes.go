package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var genreRoute = regexp.MustCompile("^(romance|period|suspense|family|comeback|horror|action|adventure|clan|comedy|costume|cute-kids|disaster|drama|fantasy|growth|legend|sci-fi|supernatural|thriller|urban|variety|war|wonder|youth)$")
var pagination = regexp.MustCompile(`"pagination":\{[^}]*"pageNum":(\d+)[^}]*"totalPages":(\d+)`)

func genrePage(ctx context.Context, g string, n int) ([]Show, int) {
	if !genreRoute.MatchString(g) {
		return nil, 0
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	u := "https://hongguoduanju.com/category/real-drama/" + g
	if n > 1 {
		u += fmt.Sprintf("?page=%d", n)
	}
	r, e := get(ctx, u)
	if e != nil {
		return nil, 0
	}
	defer r.Close()
	b, e := io.ReadAll(io.LimitReader(r, 8<<20))
	m := pagination.FindSubmatch(b)
	if e != nil || len(m) != 3 || string(m[1]) != strconv.Itoa(n) {
		return nil, 0
	}
	total, _ := strconv.Atoi(string(m[2]))
	a := catalog(b)
	for i := range a {
		a[i].Kind = "Live action"
	}
	return a, total
}
func feed(raw string) (Job, error) {
	bad := fmt.Errorf("Use an ordered non-HLS M3U or numbered RSS feed with unique HTTPS MP4 enclosures")
	title := "Imported series"
	var links []string
	if strings.HasPrefix(raw, "#EXTM3U") {
		for _, line := range strings.Split(raw, "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "#EXT-X-") {
				return Job{}, bad
			}
			if strings.HasPrefix(line, "#PLAYLIST:") {
				title = strings.TrimSpace(strings.TrimPrefix(line, "#PLAYLIST:"))
			}
			if line != "" && !strings.HasPrefix(line, "#") {
				links = append(links, line)
			}
		}
	} else {
		var x struct {
			XMLName xml.Name `xml:"rss"`
			Title   string   `xml:"channel>title"`
			Items   []struct {
				N     int `xml:"episode"`
				Media []struct {
					URL  string `xml:"url,attr"`
					Type string `xml:"type,attr"`
				} `xml:"enclosure"`
			} `xml:"channel>item"`
		}
		if xml.Unmarshal([]byte(raw), &x) != nil {
			return Job{}, bad
		}
		title = strings.TrimSpace(x.Title)
		links = make([]string, len(x.Items))
		for _, v := range x.Items {
			if v.N < 1 || v.N > len(links) || links[v.N-1] != "" || len(v.Media) != 1 || v.Media[0].Type != "video/mp4" {
				return Job{}, bad
			}
			links[v.N-1] = v.Media[0].URL
		}
	}
	if title == "" || len(links) < 1 || len(links) > 2000 {
		return Job{}, bad
	}
	seen := map[string]bool{}
	for _, l := range links {
		if !validLink(l) || seen[l] || strings.Contains(strings.ToLower(l), ".m3u8") {
			return Job{}, bad
		}
		seen[l] = true
	}
	return Job{Title: title, Count: len(links), Links: strings.Join(links, "\n")}, nil
}

type playlist struct {
	sync.Mutex
	key   string
	paths []string
}

func (p *playlist) prepare(w http.ResponseWriter, r *http.Request) {
	var j Job
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 10<<20)).Decode(&j) != nil {
		http.Error(w, "Invalid playlist", 400)
		return
	}
	if j.Links == "" && !filepath.IsAbs(j.Folder) {
		http.Error(w, "Select a numbered MP4 folder", 400)
		return
	}
	paths, e := sources(j)
	if e != nil {
		http.Error(w, e.Error(), 400)
		return
	}
	if j.Links != "" {
		for _, l := range paths {
			if !validLink(l) {
				http.Error(w, "Invalid link", 400)
				return
			}
		}
	}
	p.Lock()
	defer p.Unlock()
	p.key = rand.Text()
	p.paths = paths
	raw, _ := json.Marshal(paths)
	json.NewEncoder(w).Encode(map[string]any{"identity": fmt.Sprintf("list/%x", sha256.Sum256(raw)), "key": p.key, "count": len(paths)})
}
func (p *playlist) stream(w http.ResponseWriter, r *http.Request, key string) {
	k, n, _ := strings.Cut(key, "/")
	i, e := strconv.Atoi(n)
	p.Lock()
	if e != nil || p.key != k || i < 1 || i > len(p.paths) {
		p.Unlock()
		http.NotFound(w, r)
		return
	}
	path := p.paths[i-1]
	p.Unlock()
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if validLink(path) {
		req, _ := http.NewRequestWithContext(r.Context(), "GET", path, nil)
		if rg := r.Header.Get("Range"); byteRange.MatchString(rg) {
			req.Header.Set("Range", rg)
		}
		res, e := client.Do(req)
		if e != nil {
			http.Error(w, "Unavailable", 502)
			return
		}
		defer res.Body.Close()
		if (res.StatusCode != 200 && res.StatusCode != 206) || !strings.HasPrefix(res.Header.Get("Content-Type"), "video/mp4") {
			http.Error(w, "MP4 required", 502)
			return
		}
		for _, h := range []string{"Content-Length", "Content-Range", "Accept-Ranges"} {
			if v := res.Header.Get(h); v != "" {
				w.Header().Set(h, v)
			}
		}
		w.Header().Set("Content-Type", "video/mp4")
		w.WriteHeader(res.StatusCode)
		io.Copy(w, res.Body)
		return
	}
	f, e := os.Open(path)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "video/mp4")
	http.ServeContent(w, r, "episode.mp4", info.ModTime(), f)
}
func chapters(w http.ResponseWriter, r *http.Request, q *manager) {
	path := ""
	if q != nil {
		q.Lock()
		for _, j := range q.Jobs {
			if j.ID == r.URL.Query().Get("id") && j.Status == "Saved" && strings.HasPrefix(j.Message, "Saved  ") {
				path = strings.TrimPrefix(j.Message, "Saved  ")
				break
			}
		}
		q.Unlock()
	}
	if !filepath.IsAbs(path) {
		http.NotFound(w, r)
		return
	}
	data, e := tool(r.Context(), filepath.Dir(path), "ffprobe", "-v", "error", "-protocol_whitelist", "file", "-f", "mov", "-show_entries", "chapter=start_time:chapter_tags=title", "-of", "json", path)
	if e != nil {
		http.NotFound(w, r)
		return
	}
	fmt.Fprint(w, data)
}
