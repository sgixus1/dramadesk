package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type availability struct {
	Pages            []EpisodePage
	Count            int
	Reported         *int
	Preview          bool
	Protected        bool
	Unlocked, Locked []int
}

var episodeButton = regexp.MustCompile(`(?s)<button[^>]*aria-label="第([0-9]+)集"[^>]*>(.*?)</button>`)

func publicStatus(b []byte, id string) (availability, bool) {
	var data struct {
		Loader map[string]struct {
			ID        string `json:"series_id"`
			Protected bool   `json:"protectedPlayback"`
			Detail    struct {
				Total  int  `json:"episode_cnt"`
				Access *int `json:"accessible_episode_cnt"`
			} `json:"seriesDetail"`
		} `json:"loaderData"`
	}
	_, raw, _ := bytes.Cut(b, []byte("_ROUTER_DATA = "))
	if json.NewDecoder(bytes.NewReader(raw)).Decode(&data) != nil {
		return availability{}, false
	}
	d := data.Loader["player_(series_id)/page"]
	if d.ID != id || d.Detail.Total < 1 {
		return availability{}, false
	}
	a := availability{Count: d.Detail.Total, Reported: d.Detail.Access, Preview: clip.Match(b), Protected: d.Protected}
	for _, m := range episodeButton.FindAllSubmatch(b, 100) {
		n, _ := strconv.Atoi(string(m[1]))
		if n < 1 || n > a.Count {
			continue
		}
		if strings.Contains(string(m[2]), "lock.") {
			a.Locked = append(a.Locked, n)
		} else if a.Reported != nil && n <= *a.Reported {
			a.Unlocked = append(a.Unlocked, n)
		}
	}
	a.Pages = publishedPages(b, id, d.Detail.Total)
	return a, true
}
func checkPublic(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if !seriesNumber.MatchString(id) {
		http.Error(w, "Invalid series", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 22*time.Second)
	defer cancel()
	page, e := get(ctx, "https://hongguoduanju.com/player/"+id)
	if e == nil {
		defer page.Close()
		if b, err := io.ReadAll(io.LimitReader(page, 4<<20)); err == nil {
			if a, ok := publicStatus(b, id); ok {
				json.NewEncoder(w).Encode(a)
				return
			}
		}
	}
	http.Error(w, "Player availability could not be verified.", 502)
}
