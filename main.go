package main

import (
	"bytes"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed ui.html
var page []byte
var bin, _ = os.Executable()
var client = &http.Client{Timeout: 30 * time.Minute}

func get(ctx context.Context, url string) (io.ReadCloser, error) {
	req, e := http.NewRequestWithContext(ctx, "GET", url, nil)
	if e != nil {
		return nil, e
	}
	res, e := client.Do(req)
	if e != nil {
		return nil, e
	}
	if res.StatusCode != 200 {
		res.Body.Close()
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return res.Body, nil
}

type Show struct {
	ID, Title, Cover, Tags, Intro, Kind string
	Cast                                []string
	Access                              *int
	Rating                              float64
	Featured                            bool
	Rank                                int
	Count                               int
}

func catalog(b []byte) []Show {
	_, b, _ = bytes.Cut(b, []byte("_ROUTER_DATA = "))
	var data any
	json.NewDecoder(bytes.NewReader(b)).Decode(&data)
	out := []Show{}
	seen := map[string]bool{}
	var walk func(any)
	walk = func(a any) {
		switch v := a.(type) {
		case []any:
			for _, x := range v {
				walk(x)
			}
		case map[string]any:
			id, _ := v["series_id"].(string)
			title, _ := v["series_title"].(string)
			if title == "" {
				title, _ = v["series_name"].(string)
			}
			if key, ok := v["seriesId"].(string); ok && seriesNumber.MatchString(key) && v["rankType"] == "hot_play" {
				if n, ok := v["rank"].(float64); ok && n > 0 {
					out = append(out, Show{ID: key, Rank: int(n)})
				}
			}
			cover, _ := v["series_cover"].(string)
			count, _ := v["episode_cnt"].(float64)
			if title != "" && seriesNumber.MatchString(id) && !seen[id] && count > 0 {
				seen[id] = true
				tags := []string{}
				cats, _ := v["category_list"].([]any)
				for _, c := range cats {
					m, _ := c.(map[string]any)
					if t, ok := m["name"].(string); ok {
						tags = append(tags, t)
					}
				}
				s := Show{ID: id, Title: title, Cover: cover, Tags: strings.Join(tags, " · "), Count: int(count)}
				describe(v, &s)
				out = append(out, s)
			}
			for _, x := range v {
				walk(x)
			}
		}
	}
	walk(data)
	sort.Slice(out, func(i, j int) bool { return out[i].Title < out[j].Title })
	return out
}

type Job struct {
	Identity                           *Identity
	Verify                             bool
	Checksums                          map[string]string
	Selected                           []int
	cache                              string
	Title, Folder, Links, Output, Subs string
	Count                              int
	Original, Wide, GPU                bool
}

var number = regexp.MustCompile("[0-9]+")

func sources(j Job) ([]string, error) {
	if j.Count < 1 || j.Count > 2000 {
		return nil, fmt.Errorf("Enter the complete episode count (1–2000)")
	}
	if j.Identity != nil && strings.TrimSpace(j.Links) == "" {
		return nil, fmt.Errorf("Manifest links required")
	}
	a := make([]string, j.Count)
	if strings.TrimSpace(j.Links) != "" {
		lines := strings.Split(strings.TrimSpace(j.Links), "\n")
		if len(lines) != len(a) {
			return nil, fmt.Errorf("Expected %d links, received %d", len(a), len(lines))
		}
		seen := map[string]bool{}
		for i, l := range lines {
			l = strings.TrimSpace(l)
			if !strings.HasPrefix(l, "https://") || seen[l] {
				return nil, fmt.Errorf("Invalid or repeated HTTPS link at %d", i+1)
			}
			seen[l] = true
			a[i] = l
		}
	} else {
		files, e := os.ReadDir(j.Folder)
		if e != nil {
			return nil, e
		}
		for _, f := range files {
			if f.IsDir() || !strings.EqualFold(filepath.Ext(f.Name()), ".mp4") {
				continue
			}
			n := number.FindAllString(strings.TrimSuffix(f.Name(), filepath.Ext(f.Name())), -1)
			if len(n) == 0 {
				continue
			}
			i, _ := strconv.Atoi(n[len(n)-1])
			if i < 1 || i > len(a) || a[i-1] != "" {
				return nil, fmt.Errorf("Duplicate or out-of-range episode in %s", f.Name())
			}
			a[i-1] = filepath.Join(j.Folder, f.Name())
		}
	}
	if err := j.Identity.validate(a); err != nil {
		return nil, err
	}
	if len(j.Selected) > 0 {
		var picked []string
		last := 0
		for _, n := range j.Selected {
			if n <= last || n > j.Count || a[n-1] == "" {
				return nil, fmt.Errorf("Invalid or missing episode %d", n)
			}
			picked = append(picked, a[n-1])
			last = n
		}
		if len(picked) != j.Count && j.Subs != "" {
			return nil, fmt.Errorf("Remove full-film subtitles for a partial export")
		}
		return picked, nil
	}
	for i, s := range a {
		if s == "" {
			return nil, fmt.Errorf("Missing episode %d", i+1)
		}
	}
	return a, nil
}
func toolCommand(ctx context.Context, dir, name string, args ...string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		if name == "powershell" {
			name = filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
		} else {
			name = filepath.Join(filepath.Dir(bin), name+".exe")
		}
	}
	c := exec.CommandContext(ctx, name, args...)
	hide(c)
	c.Dir = dir
	return c
}
func tool(ctx context.Context, dir, name string, args ...string) (string, error) {
	b, e := toolCommand(ctx, dir, name, args...).Output()
	if e != nil {
		if exit, ok := e.(*exec.ExitError); ok && len(exit.Stderr) > 0 {
			b = exit.Stderr
		}
		if len(b) > 450 {
			b = b[len(b)-450:]
		}
		return "", fmt.Errorf("%v %s", e, b)
	}
	return strings.TrimSpace(string(b)), nil
}
func probe(ctx context.Context, d, p string) (float64, error) {
	s, e := tool(ctx, d, "ffprobe", "-v", "error", "-protocol_whitelist", "file", "-f", "mov", "-show_entries", "format=duration:stream=codec_type", "-of", "json", p)
	if e != nil {
		return 0, e
	}
	var v struct {
		Format  struct{ Duration string }
		Streams []struct {
			Kind string `json:"codec_type"`
		}
	}
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return 0, fmt.Errorf("Invalid ffprobe response: %w", err)
	}
	t, _ := strconv.ParseFloat(v.Format.Duration, 64)
	k := map[string]bool{}
	for _, s := range v.Streams {
		k[s.Kind] = true
	}
	if !k["audio"] || !k["video"] || !(t > 0) {
		return 0, fmt.Errorf("Expected MP4 video with audio")
	}
	return t, nil
}
func signature(ctx context.Context, d, p string) (string, error) {
	s, e := tool(ctx, d, "ffprobe", "-v", "error", "-protocol_whitelist", "file", "-f", "mov", "-show_data_hash", "sha256", "-show_entries", "stream=codec_name,codec_type,profile,width,height,pix_fmt,r_frame_rate,time_base,sample_rate,channels,channel_layout,extradata_hash,sample_aspect_ratio,color_space,color_transfer,color_primaries:stream_side_data=rotation", "-of", "json", p)
	if e != nil {
		return "", e
	}
	var v struct{ Streams []map[string]any }
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return "", err
	}
	// MP4 chapter tracks are metadata, not a third media stream.
	av := v.Streams[:0]
	for _, stream := range v.Streams {
		if stream["codec_type"] != "data" {
			av = append(av, stream)
		}
	}
	v.Streams = av
	if len(v.Streams) != 2 || v.Streams[0]["codec_name"] != "h264" || v.Streams[1]["codec_name"] != "aac" {
		return "", fmt.Errorf("Original mode requires one H.264 video followed by one AAC audio stream. Choose portrait or landscape to convert.")
	}
	// All copied video tracks are remuxed at 90 kHz before concatenation.
	delete(v.Streams[0], "time_base")
	normalized, err := json.Marshal(v.Streams)
	return string(normalized), err
}
func run(ctx context.Context, j Job, log func(string)) error {
	e := compile(ctx, j, log)
	if e != nil && j.GPU && !j.Original && ctx.Err() == nil && strings.HasPrefix(e.Error(), "AMF:") {
		log("AMD encoding failed. Restarting all episodes on CPU.")
		j.GPU = false
		return compile(ctx, j, log)
	}
	return e
}
func compile(ctx context.Context, j Job, log func(string)) error {
	a, e := sources(j)
	if e != nil {
		return e
	}
	title := regexp.MustCompile(`[<>:"/\\|?*[:cntrl:]]`).ReplaceAllString(j.Title, "_")
	if strings.TrimSpace(title) == "" {
		return fmt.Errorf("Name the film")
	}
	if !filepath.IsAbs(j.Output) {
		return fmt.Errorf("Choose an output folder")
	}
	if e = os.MkdirAll(j.Output, 0755); e != nil {
		return e
	}
	dest := filepath.Join(j.Output, title+".mp4")
	if _, e = os.Stat(dest); !os.IsNotExist(e) {
		return fmt.Errorf("Output exists or inaccessible. Choose another title")
	}
	d, e := os.MkdirTemp(j.Output, ".drama-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(d)
	if j.Identity != nil {
		cache := j.cache
		if cache == "" {
			cache = d
		}
		a, e = fetchVerified(ctx, j, a, cache, log)
		if e != nil {
			return e
		}
	}
	w, h := "1080", "1920"
	if j.Wide {
		w, h = h, w
	}
	enc := []string{"-c:v", "libx264", "-preset", "veryfast", "-crf", "18"}
	if j.GPU {
		enc = []string{"-c:v", "h264_amf", "-b:v", "8M"}
	}
	var list, meta strings.Builder
	meta.WriteString(";FFMETADATA1\n")
	var elapsed float64
	total := 0.0
	var sig string
	seen := map[string]int{}
	var ends []float64
	for i, p := range a {
		expected := j.Checksums[p]
		episode := i + 1
		if len(j.Selected) > 0 {
			episode = j.Selected[i]
		}
		if strings.HasPrefix(p, "https://") {
			log(fmt.Sprintf("Downloading %d / %d", i+1, len(a)))
			cache := j.cache
			if cache == "" {
				cache = d
			}
			var err error
			p, err = download(ctx, cache, p, i+1, log)
			if err != nil {
				return err
			}
		}
		if j.Identity == nil && (j.Verify || expected != "") {
			log(fmt.Sprintf("Verifying episode %d", episode))
			if err := verifyInput(ctx, p, expected, episode, seen); err != nil {
				return err
			}
		}
		if j.Original {
			log(fmt.Sprintf("Checking original streams %d / %d", i+1, len(a)))
		} else {
			log(fmt.Sprintf("Encoding %d / %d", i+1, len(a)))
		}
		t, err := probe(ctx, d, p)
		if err != nil {
			return fmt.Errorf("Episode %d: %v", i+1, err)
		}
		if j.Original {
			current, err := signature(ctx, d, p)
			if err != nil {
				return fmt.Errorf("Episode %d: %v", i+1, err)
			}
			if i > 0 && current != sig {
				return fmt.Errorf("Episode %d differs from episode 1. Choose portrait or landscape to convert.", i+1)
			}
			sig = current
		}
		total += t
		part := fmt.Sprintf("%04d.mp4", i+1)
		args := []string{"-nostdin", "-v", "error", "-xerror", "-protocol_whitelist", "file", "-f", "mov", "-i", p, "-map", "0:v:0", "-map", "0:a:0", "-vf", "scale=" + w + ":" + h + ":force_original_aspect_ratio=decrease:force_divisible_by=2,pad=" + w + ":" + h + ":(ow-iw)/2:(oh-ih)/2,setsar=1,fps=30,format=yuv420p", "-ar", "48000", "-ac", "2", "-c:a", "aac", "-b:a", "192k"}
		if j.Original {
			args = []string{"-nostdin", "-v", "error", "-xerror", "-protocol_whitelist", "file", "-f", "mov", "-i", p, "-map", "0:v:0", "-map", "0:a:0", "-c", "copy", "-video_track_timescale", "90000"}
		} else {
			args = append(args, enc...)
		}
		if j.Original {
			_, e = tool(ctx, d, "ffmpeg", append(args, part)...)
		} else {
			encoder := "CPU"
			if j.GPU {
				encoder = "AMD AMF"
			}
			label := fmt.Sprintf("%s · %d / %d · Episode %d", encoder, i+1, len(a), episode)
			e = encodePart(ctx, d, append(args, part), t, label, log)
		}
		if e != nil {
			if j.GPU && !j.Original {
				return fmt.Errorf("AMF: %v", e)
			}
			return fmt.Errorf("Episode %d: %v", i+1, e)
		}
		duration, err := probe(ctx, d, part)
		if err != nil {
			return err
		}

		fmt.Fprintf(&meta, "[CHAPTER]\nTIMEBASE=1/1000\nSTART=%.0f\nEND=%.0f\ntitle=Episode %d\n", elapsed*1000, (elapsed+duration)*1000, episode)
		elapsed += duration
		ends = append(ends, elapsed)
		fmt.Fprintf(&list, "file '%s'\n", part)
	}
	log("Merging and checking duration…")
	if e = os.WriteFile(filepath.Join(d, "list"), []byte(list.String()), 0600); e != nil {
		return e
	}
	if e = os.WriteFile(filepath.Join(d, "chapters.txt"), []byte(meta.String()), 0600); e != nil {
		return e
	}
	args := []string{"-v", "error", "-nostdin", "-f", "concat", "-safe", "1", "-i", "list", "-f", "ffmetadata", "-i", "chapters.txt"}
	if j.Subs != "" {
		args = append(args, "-f", "srt", "-i", j.Subs, "-map", "0:v", "-map", "0:a", "-map", "2:s", "-c", "copy", "-c:s", "mov_text")
	} else {
		args = append(args, "-c", "copy")
	}
	// A high automatic movie timescale can overflow QuickTime chapter packet durations.
	if _, e = tool(ctx, d, "ffmpeg", append(args, "-map_chapters", "1", "-movie_timescale", "1000", "-movflags", "+faststart", "movie.mp4")...); e != nil {
		return e
	}
	t, e := probe(ctx, d, "movie.mp4")
	if e != nil {
		return e
	}
	tol := 0.25 + 0.07*float64(len(a))
	if t < total-tol || t > total+tol {
		return fmt.Errorf("Duration check failed %.2f vs %.2f", t, total)
	}
	if e = verifyChapters(ctx, d, ends, j.Selected); e != nil {
		return e
	}
	if _, e = os.Stat(dest); !os.IsNotExist(e) {
		return fmt.Errorf("Destination conflict")
	}
	if e = os.Rename(filepath.Join(d, "movie.mp4"), dest); e == nil {
		log("Saved  " + dest)
	}
	return e
}

var busy atomic.Bool
var last atomic.Int64

func main() {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		panic(e)
	}
	token := rand.Text()
	origin := "http://" + l.Addr().String()
	url := origin + "/#" + token
	home, _ := os.UserHomeDir()
	root, e := os.UserConfigDir()
	if e != nil {
		panic(e)
	}
	url, owner, e := session(filepath.Join(root, "DramaDesk"), url)
	if e != nil {
		panic(e)
	}
	last.Store(time.Now().Unix())
	go func() {
		for {
			time.Sleep(15 * time.Second)
			if !busy.Load() && time.Now().Unix()-last.Load() > 90 {
				os.Exit(0)
			}
		}
	}()
	if runtime.GOOS == "windows" {
		for _, key := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
			if exec.Command(filepath.Join(os.Getenv(key), "Microsoft", "Edge", "Application", "msedge.exe"), "--app="+url).Start() == nil {
				break
			}
		}
	} else {
		fmt.Println(url)
	}
	if !owner {
		return
	}
	queue, loadErr := openManager(filepath.Join(root, "DramaDesk"))
	var pl playlist
	var covers atomic.Value
	savedCovers := map[string]string{}
	if queue != nil {
		for id, s := range queue.Stars {
			savedCovers[id] = s.Cover
		}
	}
	covers.Store(savedCovers)
	http.Serve(l, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != l.Addr().String() {
			http.Error(w, "host", 403)
			return
		}
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self'; media-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; frame-ancestors 'none'")
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		if r.URL.Path == "/phone/"+token && r.Method == "GET" {
			handoff(w, r)
			return
		}
		if prefix := "/watch/" + token + "/"; strings.HasPrefix(r.URL.Path, prefix) && r.Method == "GET" {
			name := strings.TrimPrefix(r.URL.Path, prefix)
			if strings.HasPrefix(name, "playlist/") {
				pl.stream(w, r, strings.TrimPrefix(name, "playlist/"))
				return
			}
			media(w, r, name, queue)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/poster/"+token+"/") {
			if raw, ok := covers.Load().(map[string]string)[filepath.Base(r.URL.Path)]; ok {
				ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
				defer cancel()
				body, err := get(ctx, raw)
				if err == nil {
					defer body.Close()
					b, _ := io.ReadAll(io.LimitReader(body, 5<<20))
					mime := http.DetectContentType(b)
					if strings.HasPrefix(mime, "image/") {
						w.Header().Set("Content-Type", mime)
						w.Header().Set("Cache-Control", "private,max-age=1800")
						w.Write(b)
						return
					}
				}
			}
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("X-Key") != token || r.Method != "POST" {
			http.Error(w, "session", 403)
			return
		}
		last.Store(time.Now().Unix())
		switch r.URL.Path {
		case "/history":
			queue.history(w, r)
		case "/availability":
			checkPublic(w, r)
		case "/progress":
			queue.positions(w, r)
		case "/playlist":
			pl.prepare(w, r)
		case "/chapters":
			chapters(w, r, queue)
		case "/receipt":
			queue.receipt(w, r)
		case "/series":
			importSeries(w, r)
		case "/queue":
			if loadErr != nil {
				http.Error(w, "Cannot open saved queue. Original state preserved.", 500)
				return
			}
			queue.serve(w, r, covers.Load().(map[string]string))
		case "/ping":
			fmt.Fprint(w, filepath.Join(home, "Videos", "DramaDesk"))
		case "/details":
			id := r.URL.Query().Get("id")
			if !seriesNumber.MatchString(id) {
				http.Error(w, "Invalid ID", 400)
				return
			}
			for _, s := range fetchPage(r.Context(), "detail?series_id="+id) {
				if s.ID == id && s.Count > 0 {
					json.NewEncoder(w).Encode(s)
					return
				}
			}
			http.Error(w, "No additional details", 404)
		case "/catalog":
			num, _ := strconv.Atoi(r.URL.Query().Get("page"))
			if num < 1 || num > 34 {
				num = 1
			}
			var shows []Show
			var feeds string
			pages := 34
			if target := r.URL.Query().Get("series"); target != "" {
				if !seriesNumber.MatchString(target) {
					http.Error(w, "Invalid series", 400)
					return
				}
				for _, entry := range fetchPage(r.Context(), "detail?series_id="+target) {
					if entry.ID == target && entry.Count > 0 {
						shows = []Show{entry}
						break
					}
				}
				feeds = "1/1"
				pages = 1
			} else if genre := r.URL.Query().Get("genre"); genre != "" {
				shows, pages = genrePage(r.Context(), genre, num)
				feeds = "1/1"
			} else {
				shows, feeds = browse(r.Context(), num)
			}
			w.Header().Set("X-Pages", strconv.Itoa(pages))
			w.Header().Set("X-Feeds", feeds)
			if len(shows) == 0 {
				http.Error(w, "No catalogue pages available", 502)
				return
			}
			urls := map[string]string{}
			for id, u := range covers.Load().(map[string]string) {
				urls[id] = u
			}
			if queue != nil {
				queue.Lock()
				for id, star := range queue.Stars {
					urls[id] = star.Cover
				}
				queue.Unlock()
			}
			for i, s := range shows {
				if strings.HasPrefix(s.Cover, "https://") {
					urls[s.ID] = s.Cover
					shows[i].Cover = "/poster/" + token + "/" + s.ID
				}
			}
			covers.Store(urls)
			json.NewEncoder(w).Encode(shows)
		case "/pick":
			if runtime.GOOS == "windows" {
				s, err := tool(r.Context(), "", "powershell", "-NoProfile", "-STA", "-Command", `[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false);Add-Type -AssemblyName System.Windows.Forms;$f=New-Object System.Windows.Forms.FolderBrowserDialog;if($f.ShowDialog() -eq 'OK'){$f.SelectedPath}`)
				if err != nil {
					http.Error(w, "Folder picker unavailable. Paste the full path.", 500)
					return
				}
				fmt.Fprint(w, s)
			}
		case "/run":
			if !busy.CompareAndSwap(false, true) {
				http.Error(w, "Already exporting", 409)
				return
			}
			defer busy.Store(false)
			var j Job
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 10<<20)).Decode(&j) != nil {
				http.Error(w, "Invalid job", 400)
				return
			}
			log := func(s string) { fmt.Fprintln(w, strings.ReplaceAll(s, "\n", " ")); w.(http.Flusher).Flush() }
			if err := run(r.Context(), j, log); err != nil {
				log("Stopped · " + err.Error())
			}
		}
	}))
}
