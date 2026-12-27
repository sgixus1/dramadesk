package main

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"
)

var seriesNumber = regexp.MustCompile("^[0-9]{1,24}$")

func describe(v map[string]any, s *Show) {
	s.Intro, _ = v["series_intro"].(string)
	s.Rating, _ = v["rating"].(float64)
	if n, ok := v["accessible_episode_cnt"].(float64); ok && n >= 0 && n <= float64(s.Count) {
		a := int(n)
		s.Access = &a
	}
	if tags, ok := v["tags"].([]any); ok && len(tags) > 0 {
		var names []string
		for _, x := range tags {
			if t, ok := x.(string); ok {
				names = append(names, t)
			}
		}
		s.Tags = strings.Join(names, " · ")
	}
	cast, _ := v["celebrities"].([]any)
	for _, x := range cast {
		m, _ := x.(map[string]any)
		n, _ := m["nickname"].(string)
		role, _ := m["sub_title"].(string)
		if n != "" {
			s.Cast = append(s.Cast, strings.TrimSpace(n+" "+role))
		}
	}
}
func fetchPage(ctx context.Context, path string) []Show {
	ctx, cancel := context.WithTimeout(ctx, 16*time.Second)
	defer cancel()
	r, e := get(ctx, "https://hongguoduanju.com/"+path)
	if e != nil {
		return nil
	}
	defer r.Close()
	b, e := io.ReadAll(io.LimitReader(r, 8<<20))
	if e != nil {
		return nil
	}
	return catalog(b)
}
func mergePages(pages [][]Show) []Show {
	byID := map[string]Show{}
	ranks := map[string]int{}
	for i, page := range pages {
		for _, s := range page {
			if s.Rank > 0 {
				ranks[s.ID] = s.Rank
				continue
			}
			old := byID[s.ID]
			if s.Intro == "" && old.Intro != "" {
				s = old
			}
			s.Featured = old.Featured || i == 0
			if i > 0 {
				s.Kind = []string{"", "Live action", "AI drama", "Motion comics"}[i]
			}
			byID[s.ID] = s
		}
	}
	out := []Show{}
	for _, s := range byID {
		s.Rank = ranks[s.ID]
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Rank != b.Rank {
			return a.Rank > 0 && (b.Rank == 0 || a.Rank < b.Rank)
		}
		if a.Featured != b.Featured {
			return a.Featured
		}
		return a.Title < b.Title
	})
	return out
}
func browse(ctx context.Context, num int) ([]Show, string) {
	paths := []string{"", "category/real-drama", "category/ai-drama", "category/comic-drama", "rank/hot-drama"}
	if num > 1 {
		paths = paths[:4]
		paths[0] = ""
		for i := 1; i <= 3; i++ {
			paths[i] += fmt.Sprintf("?page=%d", num)
		}
	}
	pages := make([][]Show, len(paths))
	done := make(chan int, len(paths))
	for i, path := range paths {
		if num > 1 && i == 0 {
			done <- 0
			continue
		}
		go func() { pages[i] = fetchPage(ctx, path); done <- i }()
	}
	n := 0
	for range paths {
		if len(pages[<-done]) > 0 {
			n++
		}
	}
	size := len(paths)
	if num > 1 {
		size--
	}
	return mergePages(pages), fmt.Sprintf("%d/%d", n, size)
}
