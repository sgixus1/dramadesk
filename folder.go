package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// episodeRanges prints ascending episode numbers compactly, such as 5, 9–12.
func episodeRanges(list []int) string {
	var out []string
	for i := 0; i < len(list); {
		k := i
		for k+1 < len(list) && list[k+1] == list[k]+1 {
			k++
		}
		if k == i {
			out = append(out, strconv.Itoa(list[i]))
		} else {
			out = append(out, fmt.Sprintf("%d–%d", list[i], list[k]))
		}
		i = k + 1
	}
	if len(out) > 12 {
		out = append(out[:12], "…")
	}
	return strings.Join(out, ", ")
}

// scanFolder maps local MP4 files to episode numbers. Gaps stay empty so the
// caller can decide whether the current selection needs them.
func scanFolder(dir string, count int) ([]string, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, fmt.Errorf("Choose the folder that holds your numbered MP4 files. Combining local files does not download anything")
	}
	if !filepath.IsAbs(dir) {
		return nil, fmt.Errorf("Enter the full path of the episode folder")
	}
	files, e := os.ReadDir(dir)
	if e != nil {
		return nil, fmt.Errorf("Cannot open the episode folder. %w", e)
	}
	a := make([]string, count)
	total, numbered := 0, 0
	for _, f := range files {
		if f.IsDir() || !strings.EqualFold(filepath.Ext(f.Name()), ".mp4") {
			continue
		}
		total++
		n := number.FindAllString(strings.TrimSuffix(f.Name(), filepath.Ext(f.Name())), -1)
		if len(n) == 0 {
			continue
		}
		i, e := strconv.Atoi(n[len(n)-1])
		if e != nil || i < 1 || i > count {
			return nil, fmt.Errorf("%q reads as episode %s, outside 1–%d. The last number in the file name is the episode number", f.Name(), n[len(n)-1], count)
		}
		if a[i-1] != "" {
			return nil, fmt.Errorf("%q and %q both read as episode %d", filepath.Base(a[i-1]), f.Name(), i)
		}
		a[i-1] = filepath.Join(dir, f.Name())
		numbered++
	}
	if total == 0 {
		return nil, fmt.Errorf("No MP4 files in %s. Combining local files does not download anything", dir)
	}
	if numbered == 0 {
		return nil, fmt.Errorf("None of the %d MP4 files in %s has an episode number in its name", total, dir)
	}
	return a, nil
}

// selectEpisodes returns the wanted sources in order and reports every gap.
func selectEpisodes(a []string, selected []int) ([]string, error) {
	want := selected
	if len(want) == 0 {
		for i := range a {
			want = append(want, i+1)
		}
	}
	var picked []string
	var missing []int
	last := 0
	for _, n := range want {
		if n <= last || n > len(a) {
			return nil, fmt.Errorf("Invalid episode selection at %d", n)
		}
		last = n
		if a[n-1] == "" {
			missing = append(missing, n)
		}
		picked = append(picked, a[n-1])
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("Missing %d of %d selected episodes: %s. Add these files or select only the episodes you have", len(missing), len(want), episodeRanges(missing))
	}
	return picked, nil
}

// inspectFolder lets the window show local coverage before anything is queued.
func inspectFolder(w http.ResponseWriter, r *http.Request) {
	var j Job
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&j) != nil || j.Count < 1 || j.Count > 2000 {
		http.Error(w, "Enter the complete episode count (1–2000)", 400)
		return
	}
	result := struct {
		Found   []int
		Problem string
	}{Found: []int{}}
	a, e := scanFolder(j.Folder, j.Count)
	for i, p := range a {
		if p != "" {
			result.Found = append(result.Found, i+1)
		}
	}
	if e == nil {
		_, e = selectEpisodes(a, j.Selected)
	}
	if e != nil {
		result.Problem = e.Error()
	}
	json.NewEncoder(w).Encode(result)
}
