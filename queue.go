package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

type entry struct {
	Receipt                          *Receipt `json:",omitempty"`
	HasReceipt                       bool
	ID, Title, Status, Message, Date string
	Task                             *Job
}
type records struct {
	History  map[string]Position
	Progress map[string]Position
	Jobs     []*entry
	Stars    map[string]Show
}
type manager struct {
	sync.Mutex
	records
	root    string
	active  *entry
	cancel  context.CancelFunc
	warning string
}

func openManager(root string) (*manager, error) {
	q := &manager{root: root, records: records{Stars: map[string]Show{}}}
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	b, e := os.ReadFile(filepath.Join(root, "library.dat"))
	if os.IsNotExist(e) {
		return q, nil
	}
	if e != nil {
		return nil, e
	}
	b, e = vault(b, true)
	if e != nil {
		return nil, e
	}
	if e = json.Unmarshal(b, &q.records); e != nil {
		return nil, e
	}
	q.migrateHistory()
	if q.Stars == nil {
		q.Stars = map[string]Show{}
	}
	for _, j := range q.Jobs {
		if j == nil || !regexp.MustCompile("^[A-Z2-7]{26}$").MatchString(j.ID) {
			return nil, fmt.Errorf("invalid queue record")
		}
		if j.Task != nil {
			j.Status = "Paused"
			j.Message = "Recovered after restart. Resume when ready."
		}
	}
	return q, nil
}
func (q *manager) save() error {
	b, e := json.Marshal(q.records)
	if e != nil {
		return e
	}
	b, e = vault(b, false)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(q.root, "state-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), filepath.Join(q.root, "library.dat"))
}
func (q *manager) persist() error {
	if err := q.save(); err != nil {
		q.warning = "Could not persist queue. Check free space."
		return err
	}
	q.warning = ""
	return nil
}
func (q *manager) start() {
	if q.active != nil {
		return
	}
	for _, j := range q.Jobs {
		if j.Status == "Queued" {
			ctx, cancel := context.WithCancel(context.Background())
			q.active = j
			q.cancel = cancel
			busy.Store(true)
			j.Status = "Running"
			j.Message = "Checking episodes"
			job := *j.Task
			job.cache = filepath.Join(q.root, j.ID)
			go func() {
				defer cancel()
				log := func(s string) { q.Lock(); defer q.Unlock(); j.Message = s }
				e := run(ctx, job, log)
				q.Lock()
				defer q.Unlock()
				switch {
				case e == nil:
					j.Status = "Saved"
					j.Receipt = job.receipt()
				case j.Status == "Cancelling":
					j.Status = "Cancelled"
					j.Message = ""
				case j.Status == "Pausing":
					j.Status = "Paused"
					j.Message = "Completed downloads retained"
				default:
					j.Status = "Failed"
					j.Message = e.Error()
				}
				if j.Status == "Saved" || j.Status == "Cancelled" {
					j.Task = nil
					j.Date = time.Now().Format(time.RFC3339)
					os.RemoveAll(job.cache)
				}
				q.active = nil
				q.cancel = nil
				q.persist()
				busy.Store(false)
				q.start()
			}()
			return
		}
	}
}
func (q *manager) change(op, id string, j Job, s Show) error {
	switch op {
	case "add":
		if _, e := sources(j); e != nil {
			return e
		}
		if strings.TrimSpace(j.Title) == "" || !filepath.IsAbs(j.Output) {
			return fmt.Errorf("Enter title and absolute output folder")
		}
		if n := len(j.Selected); n > 0 && n < j.Count {
			label := strings.Trim(strings.Join(strings.Fields(fmt.Sprint(j.Selected)), ","), "[]")
			if len(label) > 50 {
				label = fmt.Sprintf("%d-%d, %d selected", j.Selected[0], j.Selected[n-1], n)
			}
			j.Title += " [EP " + label + "]"
		}
		for _, x := range q.Jobs {
			if x.Task != nil && strings.EqualFold(filepath.Join(x.Task.Output, x.Title), filepath.Join(j.Output, j.Title)) {
				return fmt.Errorf("This export is already in the queue")
			}
		}
		q.Jobs = append(q.Jobs, &entry{ID: rand.Text(), Title: j.Title, Status: "Queued", Task: &j, Date: time.Now().Format(time.RFC3339)})
		if e := q.persist(); e != nil {
			q.Jobs = q.Jobs[:len(q.Jobs)-1]
			return e
		}
		q.start()
		return nil
	case "star":
		if !seriesNumber.MatchString(s.ID) {
			return fmt.Errorf("Invalid series")
		}
		if _, ok := q.Stars[s.ID]; ok {
			delete(q.Stars, s.ID)
		} else {
			q.Stars[s.ID] = s
		}
		return q.persist()
	}
	for i, x := range q.Jobs {
		if x.ID != id {
			continue
		}
		switch {
		case op == "remove" && x.Task == nil:
			delete(q.Progress, "saved/"+id)
			delete(q.History, "saved/"+id)
			q.Jobs = append(q.Jobs[:i], q.Jobs[i+1:]...)
		case op == "pause" && x.Status == "Running":
			x.Status = "Pausing"
			q.cancel()
		case op == "pause" && x.Status == "Queued":
			x.Status = "Paused"
		case op == "resume" && (x.Status == "Paused" || x.Status == "Failed"):
			x.Status = "Queued"
			x.Message = ""
		case op == "cancel" && x == q.active:
			x.Status = "Cancelling"
			q.cancel()
		case op == "cancel" && x.Task != nil:
			x.Task = nil
			x.Status = "Cancelled"
			x.Message = ""
			os.RemoveAll(filepath.Join(q.root, x.ID))
		default:
			return fmt.Errorf("Job has changed. Refresh and retry")
		}
		e := q.persist()
		q.start()
		return e
	}
	return fmt.Errorf("Unknown job")
}
func (q *manager) serve(w http.ResponseWriter, r *http.Request, photos map[string]string) {
	var req struct {
		Op, ID string
		Job    Job
		Show   Show
	}
	if r.ContentLength != 0 && json.NewDecoder(http.MaxBytesReader(w, r.Body, 10<<20)).Decode(&req) != nil {
		http.Error(w, "Invalid request", 400)
		return
	}
	q.Lock()
	defer q.Unlock()
	if req.Op != "" {
		req.Show.Cover = photos[req.Show.ID]
		if err := q.change(req.Op, req.ID, req.Job, req.Show); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
	}
	var jobs []entry
	for _, x := range q.Jobs {
		v := *x
		v.Task = nil
		v.HasReceipt = v.Receipt != nil
		v.Receipt = nil
		jobs = append(jobs, v)
	}
	var stars any
	if req.Op == "star" || r.URL.Query().Get("stars") == "1" {
		stars = q.Stars
	}
	json.NewEncoder(w).Encode(map[string]any{"jobs": jobs, "stars": stars, "warning": q.warning})
}
func download(ctx context.Context, d, url string, i int, log func(string)) (string, error) {
	if e := os.MkdirAll(d, 0700); e != nil {
		return "", e
	}
	p := filepath.Join(d, fmt.Sprintf("source-%04d.mp4", i))
	if _, e := os.Stat(p); e == nil {
		if _, e = probe(ctx, d, p); e == nil {
			log(fmt.Sprintf("Reusing episode %d", i))
			return p, nil
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		os.Remove(p)
	}
	tmp := p + ".partial"
	e := transfer(ctx, url, tmp, i, log)
	if e != nil {
		return "", e
	}
	defer os.Remove(tmp)
	if _, e = probe(ctx, d, tmp); e != nil {
		return "", fmt.Errorf("episode %d is not a readable MP4 with audio", i)
	}
	return p, os.Rename(tmp, p)
}
