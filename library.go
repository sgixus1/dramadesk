package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Position struct {
	Completed    bool
	Number       int
	ID, Title    string
	Episode      int
	At, Duration float64
	Updated      int64
}

var progressID = regexp.MustCompile(`^([0-9]{1,24}|saved/[A-Z2-7]{26}|list/[a-f0-9]{64})$`)

func (q *manager) positions(w http.ResponseWriter, r *http.Request) {
	if q == nil {
		http.Error(w, "Library unavailable", 503)
		return
	}
	q.Lock()
	defer q.Unlock()
	if r.ContentLength != 0 {
		var v Position
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192)).Decode(&v) != nil || !progressID.MatchString(v.ID) || len(v.Title) > 1000 || v.Episode < 0 || v.Episode > 1999 || v.At < 0 || v.At > v.Duration {
			http.Error(w, "Invalid playback position", 400)
			return
		}
		if q.Progress == nil {
			q.Progress = map[string]Position{}
		}
		q.remember(v)
		if v.At == 0 || v.Completed {
			delete(q.Progress, v.ID)
		} else {
			v.Updated = time.Now().UnixMilli()
			q.Progress[v.ID] = v
		}
		if len(q.Progress) > 120 {
			var oldest string
			for id, p := range q.Progress {
				if oldest == "" || p.Updated < q.Progress[oldest].Updated {
					oldest = id
				}
			}
			delete(q.Progress, oldest)
		}
		if q.persist() != nil {
			http.Error(w, "Progress save failed", 500)
			return
		}
	}
	a := []Position{}
	for _, p := range q.Progress {
		a = append(a, p)
	}
	sort.Slice(a, func(i, j int) bool { return a[i].Updated > a[j].Updated })
	json.NewEncoder(w).Encode(a)
}

var archiveItem = regexp.MustCompile(`^https://archive\.org/(?:details|metadata)/([A-Za-z0-9_-][A-Za-z0-9._-]{0,159})/?$`)
var leading = regexp.MustCompile(`(?i)^(?:ep(?:isode)?|chapter|part)?[ ._-]*([0-9]{1,3})(?:[ ._-]|$)`)
var trailing = regexp.MustCompile(`(?i)[ ._-](?:(?:ep(?:isode)?|chapter|part)[ ._-]*)?([0-9]{1,3})$`)

func archiveSeries(id string, r io.Reader) (Job, error) {
	var a struct {
		Metadata struct {
			Title      string
			Mediatype  string
			Identifier string
			Restricted any `json:"access-restricted-item"`
		}
		Files []struct {
			Name, SHA1 string
			Private    any
		}
	}
	if json.NewDecoder(io.LimitReader(r, 12<<20)).Decode(&a) != nil || a.Metadata.Identifier != id || a.Metadata.Mediatype != "movies" || strings.TrimSpace(a.Metadata.Title) == "" || fmt.Sprint(a.Metadata.Restricted) == "true" {
		return Job{}, fmt.Errorf("Expected a public Internet Archive video collection")
	}
	checks := map[string]string{}
	numbered := map[int]string{}
	for _, f := range a.Files {
		if !strings.HasSuffix(strings.ToLower(f.Name), ".mp4") || strings.ContainsAny(f.Name, "/\\") || fmt.Sprint(f.Private) == "true" {
			continue
		}
		base := strings.TrimSpace(f.Name[:len(f.Name)-4])
		m := leading.FindStringSubmatch(base)
		if m == nil {
			m = trailing.FindStringSubmatch(base)
		}
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		if n < 1 || numbered[n] != "" {
			return Job{}, fmt.Errorf("Ambiguous episode numbering. Supply an explicit list instead")
		}
		numbered[n] = "https://archive.org/download/" + id + "/" + url.PathEscape(f.Name)
		if len(f.SHA1) == 40 {
			checks[numbered[n]] = strings.ToLower(f.SHA1)
		}
	}
	if len(numbered) < 2 {
		return Job{}, fmt.Errorf("This item needs at least two numbered public MP4 files")
	}
	links := make([]string, len(numbered))
	var gaps []int
	for i := range links {
		links[i] = numbered[i+1]
		if links[i] == "" {
			gaps = append(gaps, i+1)
		}
	}
	if len(gaps) > 0 {
		return Job{}, fmt.Errorf("This Internet Archive item has %d numbered MP4 files but none for episode %s. Nothing was imported", len(numbered), episodeRanges(gaps))
	}
	return Job{Verify: true, Checksums: checks, Title: a.Metadata.Title, Count: len(links), Links: strings.Join(links, "\n")}, nil
}
