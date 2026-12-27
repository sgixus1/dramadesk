package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
)

type Identity struct {
	SeriesID, LicenseURL string
	Parts                []Part
}
type Part struct {
	EpisodeID, URL, SHA256 string
}

var validDigest = regexp.MustCompile("^[a-f0-9]{64}$")

func (id *Identity) validate(links []string) error {
	if id == nil {
		return nil
	}
	if len(id.SeriesID) > 256 || len(links) == 0 || len(id.Parts) != len(links) || strings.TrimSpace(id.SeriesID) == "" || strings.TrimSpace(id.SeriesID) != id.SeriesID || !validLink(id.LicenseURL) {
		return fmt.Errorf("Require a series ID, HTTPS license reference and all episodes")
	}
	ids, hashes := map[string]bool{}, map[string]bool{}
	for i, p := range id.Parts {
		k := strings.TrimSpace(p.EpisodeID)
		if len(k) > 512 || k != p.EpisodeID || k == "" || ids[k] || hashes[p.SHA256] || !validDigest.MatchString(p.SHA256) || p.URL != links[i] || !validLink(p.URL) {
			return fmt.Errorf("Episode %d has changed order, missing or repeated identity, or invalid SHA-256", i+1)
		}
		ids[k], hashes[p.SHA256] = true, true
	}
	return nil
}

// Each worker owns a distinct cache slot. Never start merging until all workers have exited.
func fetchVerified(ctx context.Context, j Job, urls []string, dir string, log func(string)) ([]string, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	files := make([]string, len(urls))
	var wg sync.WaitGroup
	var once sync.Once
	var first error
	var mu sync.Mutex
	done := 0
	for worker := 0; worker < min(4, len(urls)); worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := worker; i < len(urls) && ctx.Err() == nil; i += 4 {
				n := i + 1
				if len(j.Selected) > 0 {
					n = j.Selected[i]
				}
				notify := func(s string) {
					mu.Lock()
					defer mu.Unlock()
					log(fmt.Sprintf("%d/%d verified · %s", done, len(urls), s))
				}
				p, e := download(ctx, dir, urls[i], n, notify)
				if e == nil {
					e = verifyInput(ctx, p, j.Identity.Parts[n-1].SHA256, n, map[string]int{})
					if e != nil && ctx.Err() == nil && p == filepath.Join(dir, fmt.Sprintf("source-%04d.mp4", n)) {
						os.Remove(p)
					}
				}
				if e != nil {
					once.Do(func() { first = e; cancel() })
					return
				}
				files[i] = p
				mu.Lock()
				done++
				log(fmt.Sprintf("%d/%d verified · Episode %d", done, len(urls), n))
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if first != nil {
		return nil, first
	}
	return files, ctx.Err()
}

// A receipt contains the ordered public identity fields only. Never retain
// media links or license URLs after a completed job.
type Receipt struct {
	SeriesID string
	Total    int
	Episodes []ReceiptEpisode
}
type ReceiptEpisode struct {
	Number            int
	EpisodeID, SHA256 string
}

func (j Job) receipt() *Receipt {
	if j.Identity == nil {
		return nil
	}
	result := &Receipt{SeriesID: j.Identity.SeriesID, Total: j.Count}
	for i, part := range j.Identity.Parts {
		if len(j.Selected) != 0 && !slices.Contains(j.Selected, i+1) {
			continue
		}
		result.Episodes = append(result.Episodes, ReceiptEpisode{i + 1, part.EpisodeID, part.SHA256})
	}
	return result
}

func (q *manager) receipt(w http.ResponseWriter, r *http.Request) {
	if q != nil {
		q.Lock()
		defer q.Unlock()
		for _, x := range q.Jobs {
			if x.ID == r.URL.Query().Get("id") && x.Status == "Saved" && x.Receipt != nil {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(x.Receipt)
				return
			}
		}
	}
	http.NotFound(w, r)
}
