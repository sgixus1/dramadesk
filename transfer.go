package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var span = regexp.MustCompile(`^bytes ([0-9]+)-([0-9]+)/([0-9]+)$`)

func transfer(ctx context.Context, src, tmp string, n int, log func(string)) error {
	tagfile := tmp + ".etag"
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			log(fmt.Sprintf("Retrying episode %d · attempt %d/3", n, attempt+1))
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * time.Second):
			}
		}
		req, err := http.NewRequestWithContext(ctx, "GET", src, nil)
		if err != nil {
			return fmt.Errorf("invalid episode URL")
		}
		req.Header.Set("Accept-Encoding", "identity")
		tag, _ := os.ReadFile(tagfile)
		offset := int64(0)
		if st, e := os.Stat(tmp); e == nil && st.Size() > 0 && len(tag) >= 2 && tag[0] == '"' && tag[len(tag)-1] == '"' {
			offset = st.Size()
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
			req.Header.Set("If-Range", string(tag))
		}
		res, e := client.Do(req)
		if e != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			continue
		}
		code := res.StatusCode
		if code == http.StatusTooManyRequests && res.Header.Get("Retry-After") != "" {
			res.Body.Close()
			return fmt.Errorf("Episode %d rate limited. Retry after the provider's waiting period (%s)", n, res.Header.Get("Retry-After"))
		}
		if code == http.StatusRequestTimeout || code == http.StatusTooManyRequests || code >= 500 {
			res.Body.Close()
			continue
		}
		if code == 416 && offset > 0 {
			res.Body.Close()
			os.Remove(tagfile)
			os.Remove(tmp)
			continue
		}
		flags := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
		expected := res.ContentLength
		if code == 206 {
			m := span.FindStringSubmatch(res.Header.Get("Content-Range"))
			ok := offset > 0 && len(m) == 4 && res.Header.Get("ETag") == string(tag)
			if ok {
				start, _ := strconv.ParseInt(m[1], 10, 64)
				end, _ := strconv.ParseInt(m[2], 10, 64)
				total, _ := strconv.ParseInt(m[3], 10, 64)
				ok = start == offset && end >= start && end == total-1
				expected = total - offset
			}
			if !ok {
				res.Body.Close()
				os.Remove(tmp)
				os.Remove(tagfile)
				continue
			}
			flags = os.O_WRONLY | os.O_APPEND
			log(fmt.Sprintf("Resuming episode %d from byte %d", n, offset))
		} else if code == 200 {
			os.Remove(tagfile)
		} else {
			res.Body.Close()
			return fmt.Errorf("episode %d: HTTP %d. Check link and expiry", n, code)
		}
		f, err := os.OpenFile(tmp, flags, 0600)
		if err != nil {
			res.Body.Close()
			return err
		}
		if code == 200 {
			if t := res.Header.Get("ETag"); strings.HasPrefix(t, "\"") && strings.HasSuffix(t, "\"") {
				_ = os.WriteFile(tagfile, []byte(t), 0600)
			}
		}
		written, err := io.Copy(f, io.TeeReader(res.Body, &meter{start: time.Now(), episode: n, log: log}))
		res.Body.Close()
		ce := f.Close()
		if ce != nil {
			return ce
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err == nil && written > 0 && (expected < 0 || written == expected) {
			os.Remove(tagfile)
			return nil
		}
		if _, disk := err.(*os.PathError); disk {
			return err
		}
	}
	return fmt.Errorf("episode %d interrupted after 3 attempts. Retry to continue", n)
}
