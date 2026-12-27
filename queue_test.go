package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func waitFor(t *testing.T, q *manager, i int, status string) {
	t.Helper()
	var state, msg string
	for n := 0; n < 500; n++ {
		q.Lock()
		state = q.Jobs[i].Status
		msg = q.Jobs[i].Message
		q.Unlock()
		if state == status {
			return
		}
		if state == "Failed" {
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	t.Fatalf("expected %s, saw %s %s", status, state, msg)
}
func TestQueueRecovery(t *testing.T) {
	dir := t.TempDir()
	if _, e := tool(context.Background(), dir, "ffmpeg", "-v", "error", "-f", "lavfi", "-i", "testsrc2=size=120x180", "-f", "lavfi", "-i", "sine=frequency=330", "-t", "1", "-c:v", "libx264", "a.mp4"); e != nil {
		t.Fatal(e)
	}
	var one, two atomic.Int32
	second := make(chan struct{})
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/1" {
			one.Add(1)
		} else if two.Add(1) == 1 {
			close(second)
			<-r.Context().Done()
			return
		}
		http.ServeFile(w, r, filepath.Join(dir, "a.mp4"))
	}))
	defer server.Close()
	old := client
	client = server.Client()
	defer func() { client = old }()
	root := filepath.Join(dir, "state")
	q, e := openManager(root)
	if e != nil {
		t.Fatal(e)
	}
	job := Job{Links: server.URL + "/1\n" + server.URL + "/2", Title: "queue", Output: dir, Count: 2, Original: true}
	act := func(op string, i int) {
		t.Helper()
		q.Lock()
		defer q.Unlock()
		id := ""
		if i >= 0 {
			id = q.Jobs[i].ID
		}
		if err := q.change(op, id, job, Show{}); err != nil {
			t.Fatal(err)
		}
	}
	act("add", -1)
	select {
	case <-second:
	case <-time.After(20 * time.Second):
		t.Fatal("no request")
	}
	job.Title = "cancel"
	act("add", -1)
	waitFor(t, q, 1, "Queued")
	act("cancel", 1)
	waitFor(t, q, 1, "Cancelled")
	act("pause", 0)
	waitFor(t, q, 0, "Paused")
	q, e = openManager(root)
	if e != nil {
		t.Fatal(e)
	}
	waitFor(t, q, 0, "Paused")
	act("resume", 0)
	waitFor(t, q, 0, "Saved")
	if one.Load() != 1 || two.Load() != 2 {
		t.Fatal(one.Load(), two.Load())
	}
	t.Log("HTTPS requests for episodes 1 and 2 after restart:", one.Load(), two.Load())
	if _, e = os.Stat(filepath.Join(dir, "queue.mp4")); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(dir, "cancel.mp4")); !os.IsNotExist(e) {
		t.Fatal("cancelled export written")
	}
	q, e = openManager(root)
	if e != nil || q.Jobs[0].Task != nil {
		t.Fatal("history", e)
	}
}
