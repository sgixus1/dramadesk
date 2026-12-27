package main

import (
	"context"
	"crypto/sha1" // Internet Archive publishes SHA-1 for file integrity.
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
)

func verifyInput(ctx context.Context, path, expected string, number int, seen map[string]int) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	digest, archive := sha256.New(), sha1.New()
	buf := make([]byte, 256*1024)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := f.Read(buf)
		digest.Write(buf[:n])
		if len(expected) == 40 {
			archive.Write(buf[:n])
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	actual := digest.Sum(nil)
	if len(expected) == 40 {
		actual = archive.Sum(nil)
	}
	if expected != "" && fmt.Sprintf("%x", actual) != expected {
		return fmt.Errorf("Episode %d differs from the published checksum. Refresh the source list", number)
	}
	key := string(digest.Sum(nil))
	if prev := seen[key]; prev != 0 {
		return fmt.Errorf("Episodes %d and %d have identical files. Check the source list", prev, number)
	}
	seen[key] = number
	return nil
}

func verifyChapters(ctx context.Context, d string, ends []float64, selected []int) error {
	raw, e := tool(ctx, d, "ffprobe", "-v", "error", "-show_entries", "chapter=start_time,end_time:chapter_tags=title", "-of", "json", "movie.mp4")
	if e != nil {
		return e
	}
	var data struct {
		Chapters []struct {
			Start string `json:"start_time"`
			End   string `json:"end_time"`
			Tags  struct{ Title string }
		}
	}
	if json.Unmarshal([]byte(raw), &data) != nil || len(data.Chapters) != len(ends) {
		return fmt.Errorf("Incomplete chapter list")
	}
	start := 0.0
	for i, c := range data.Chapters {
		n := i + 1
		if len(selected) > 0 {
			n = selected[i]
		}
		a, ea := strconv.ParseFloat(c.Start, 64)
		b, eb := strconv.ParseFloat(c.End, 64)
		if ea != nil || eb != nil || c.Tags.Title != fmt.Sprintf("Episode %d", n) || b <= a || math.Abs(a-start) > .002 || math.Abs(b-ends[i]) > .002 {
			return fmt.Errorf("Chapter verification failed for episode %d", n)
		}
		start = ends[i]
	}
	return nil
}
