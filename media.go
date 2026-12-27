package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var clip = regexp.MustCompile(`<video\b[^>]*\bsrc="(/video/public/[a-zA-Z0-9_-]+/[0-9]+p\.mp4)"`)
var byteRange = regexp.MustCompile(`^bytes=[0-9]+-[0-9]*$`)

func media(w http.ResponseWriter, r *http.Request, name string, q *manager) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	fail := func() { http.Error(w, "Playback unavailable", 404) }
	if strings.HasPrefix(name, "saved/") && q != nil {
		id := strings.TrimPrefix(name, "saved/")
		path := ""
		q.Lock()
		for _, j := range q.Jobs {
			if j.ID == id && j.Status == "Saved" && strings.HasPrefix(j.Message, "Saved  ") {
				path = strings.TrimPrefix(j.Message, "Saved  ")
				break
			}
		}
		q.Unlock()
		if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Ext(path), ".mp4") {
			fail()
			return
		}
		f, e := os.Open(path)
		if e != nil {
			fail()
			return
		}
		defer f.Close()
		info, e := f.Stat()
		if e != nil || !info.Mode().IsRegular() {
			fail()
			return
		}
		w.Header().Set("Content-Type", "video/mp4")
		http.ServeContent(w, r, "film.mp4", info.ModTime(), f)
		return
	}
	if !seriesNumber.MatchString(name) {
		fail()
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	const site = "https://hongguoduanju.com"
	page, e := get(ctx, site+"/player/"+name)
	if e != nil {
		fail()
		return
	}
	b, e := io.ReadAll(io.LimitReader(page, 4<<20))
	page.Close()
	m := clip.FindSubmatch(b)
	if e != nil || len(m) != 2 {
		fail()
		return
	}
	req, _ := http.NewRequestWithContext(r.Context(), "GET", site+string(m[1]), nil)
	if rg := r.Header.Get("Range"); byteRange.MatchString(rg) {
		req.Header.Set("Range", rg)
	}
	res, e := client.Do(req)
	if e != nil {
		fail()
		return
	}
	defer res.Body.Close()
	if (res.StatusCode != 200 && res.StatusCode != 206) || !strings.HasPrefix(res.Header.Get("Content-Type"), "video/mp4") {
		fail()
		return
	}
	for _, h := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges"} {
		if v := res.Header.Get(h); v != "" {
			w.Header().Set(h, v)
		}
	}
	w.WriteHeader(res.StatusCode)
	io.Copy(w, res.Body)
}

type seriesList struct {
	SeriesID, LicenseURL string
	Title                string
	Count                int
	Episodes             []struct {
		Number                 int
		EpisodeID, SHA256, URL string
	}
}

func validLink(s string) bool {
	u, e := url.Parse(s)
	return e == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Fragment == "" && !strings.ContainsAny(s, "\r\n\t ")
}
func readSeries(raw []byte) (Job, error) {
	rawString := strings.TrimSpace(strings.TrimPrefix(string(raw), "\ufeff"))
	if strings.HasPrefix(rawString, "#EXTM3U") || strings.HasPrefix(rawString, "<") {
		return feed(rawString)
	}
	var m seriesList
	if json.Unmarshal(raw, &m) != nil || strings.TrimSpace(m.Title) == "" || m.Count < 1 || m.Count > 2000 || len(m.Episodes) != m.Count {
		return Job{}, fmt.Errorf("Expected a title, count and a complete numbered episode list")
	}
	links := make([]string, m.Count)
	seen := map[string]bool{}
	for _, ep := range m.Episodes {
		if ep.Number < 1 || ep.Number > m.Count || links[ep.Number-1] != "" || !validLink(ep.URL) || seen[ep.URL] {
			return Job{}, fmt.Errorf("Duplicate, missing or invalid episode %d", ep.Number)
		}
		links[ep.Number-1] = ep.URL
		seen[ep.URL] = true
	}
	j := Job{Title: m.Title, Count: m.Count, Links: strings.Join(links, "\n")}
	strict := m.SeriesID != "" || m.LicenseURL != ""
	for _, ep := range m.Episodes {
		strict = strict || ep.EpisodeID != "" || ep.SHA256 != ""
	}
	if strict {
		id := &Identity{SeriesID: m.SeriesID, LicenseURL: m.LicenseURL, Parts: make([]Part, m.Count)}
		for _, ep := range m.Episodes {
			id.Parts[ep.Number-1] = Part{ep.EpisodeID, ep.URL, strings.ToLower(ep.SHA256)}
		}
		if err := id.validate(links); err != nil {
			return Job{}, err
		}
		j.Identity = id
	}
	return j, nil
}

//go:embed undersea.json
var undersea []byte

func importSeries(w http.ResponseWriter, r *http.Request) {
	b, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 3<<20))
	if e != nil {
		http.Error(w, "List exceeds 3 MiB", 400)
		return
	}
	if string(b) == "archive:undersea-kingdom-1936" {
		b = undersea
	}
	if validLink(string(b)) {
		ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
		defer cancel()
		source := string(b)
		item := archiveItem.FindStringSubmatch(source)
		if item != nil {
			source = "https://archive.org/metadata/" + item[1]
		}
		body, err := get(ctx, source)
		if err != nil {
			http.Error(w, "Cannot load HTTPS series list", 400)
			return
		}
		defer body.Close()
		if item != nil {
			job, err := archiveSeries(item[1], body)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			json.NewEncoder(w).Encode(job)
			return
		}
		b, e = io.ReadAll(io.LimitReader(body, (3<<20)+1))
		if e != nil || len(b) > 3<<20 {
			http.Error(w, "Invalid list size", 400)
			return
		}
	}
	j, e := readSeries(b)
	if e != nil {
		http.Error(w, e.Error(), 400)
		return
	}
	json.NewEncoder(w).Encode(j)
}

type meter struct {
	start, last time.Time
	n           int64
	episode     int
	log         func(string)
}

func (m *meter) Write(b []byte) (int, error) {
	m.n += int64(len(b))
	if time.Since(m.last) > 500*time.Millisecond {
		m.last = time.Now()
		mb := float64(m.n) / 1048576
		m.log(fmt.Sprintf("Episode %d · %.1f MiB · %.2f MiB/s", m.episode, mb, mb/time.Since(m.start).Seconds()))
	}
	return len(b), nil
}
