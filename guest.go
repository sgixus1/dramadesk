package main

import (
	"encoding/json"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	qr "github.com/skip2/go-qrcode"
)

type EpisodePage struct {
	Number int    `json:"episodeNumber"`
	Name   string `json:"name"`
	URL    string `json:"url"`
}

var structured = regexp.MustCompile(`(?is)<script[^>]*type=["']application/ld\+json["'][^>]*>(.*?)</script>`)
var official = regexp.MustCompile(`^https://hongguoduanju\.com/player/([0-9]{1,24})(/[a-zA-Z0-9_-]{1,128})?$`)

func publishedPages(b []byte, id string, total int) []EpisodePage {
	seen := map[int]bool{}
	paths := map[string]bool{}
	out := []EpisodePage{}
	for _, match := range structured.FindAllSubmatch(b, 32) {
		var data struct {
			Graph []struct {
				Kind     string        `json:"@type"`
				Episodes []EpisodePage `json:"episode"`
			} `json:"@graph"`
		}
		if json.Unmarshal(match[1], &data) != nil {
			continue
		}
		for _, season := range data.Graph {
			if season.Kind != "TVSeason" {
				continue
			}
			for _, ep := range season.Episodes {
				u := official.FindStringSubmatch(ep.URL)
				if u == nil || u[1] != id || ep.Number < 1 || ep.Number > total || seen[ep.Number] || paths[ep.URL] {
					continue
				}
				seen[ep.Number] = true
				paths[ep.URL] = true
				out = append(out, ep)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out
}
func handoff(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("page")
	if !official.MatchString(url) {
		http.NotFound(w, r)
		return
	}
	png, e := qr.Encode(url, qr.Medium, 320)
	if e != nil {
		http.Error(w, "QR unavailable", 500)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(png)
}
func (q *manager) history(w http.ResponseWriter, r *http.Request) {
	if q == nil {
		http.Error(w, "Library unavailable", 503)
		return
	}
	q.Lock()
	defer q.Unlock()
	if r.ContentLength != 0 {
		var item struct{ Op, ID string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&item) != nil {
			http.Error(w, "Bad record", 400)
			return
		}
		switch item.Op {
		case "remove":
			delete(q.History, item.ID)
			delete(q.Progress, item.ID)
		case "clear":
			q.History = nil
			q.Progress = nil
		default:
			http.Error(w, "Unknown action", 400)
			return
		}
		if q.persist() != nil {
			http.Error(w, "History save failed", 500)
			return
		}
	}
	result := make([]Position, 0, len(q.History))
	for _, v := range q.History {
		result = append(result, v)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Updated > result[j].Updated })
	json.NewEncoder(w).Encode(result)
}
func (q *manager) remember(v Position) {
	if q.History == nil {
		q.History = map[string]Position{}
	}
	if v.At == 0 && !v.Completed {
		return
	}
	if v.Completed {
		v.At = v.Duration
	}
	v.Updated = time.Now().UnixMilli()
	q.History[v.ID] = v
	if len(q.History) > 250 {
		oldest := ""
		for id, p := range q.History {
			if oldest == "" || p.Updated < q.History[oldest].Updated {
				oldest = id
			}
		}
		delete(q.History, oldest)
	}
}
func (q *manager) migrateHistory() {
	if q.History != nil {
		return
	}
	q.History = map[string]Position{}
	for k, p := range q.Progress {
		if strings.TrimSpace(p.Title) != "" {
			q.History[k] = p
		}
	}
}
