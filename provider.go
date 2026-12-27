package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var sourceKey = regexp.MustCompile("^[A-Za-z0-9_-]{1,128}$")

func validProvider(s string) bool {
	if s == "" {
		return true
	}
	if filepath.IsAbs(s) {
		info, e := os.Stat(s)
		return e == nil && info.IsDir()
	}
	u, e := url.Parse(s)
	return e == nil && validLink(s) && u.RawQuery == "" && !u.ForceQuery && !strings.Contains(s, "#")
}

func readProvider(root string) (string, error) {
	b, e := os.ReadFile(filepath.Join(root, "provider.dat"))
	if os.IsNotExist(e) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	plain, e := vault(b, true)
	return string(plain), e
}

func writeProvider(root, s string) error {
	if !validProvider(s) {
		return fmt.Errorf("Choose an existing folder or an HTTPS directory without credentials, query or fragment")
	}
	name := filepath.Join(root, "provider.dat")
	if s == "" {
		err := os.Remove(name)
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	b, e := vault([]byte(s), false)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(root, "provider-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), name)
}

func resolveManifest(ctx context.Context, base, id string, total int) (Job, error) {
	if !sourceKey.MatchString(id) || !filepath.IsLocal(id+".json") || total < 0 || total > 2000 {
		return Job{}, fmt.Errorf("Invalid series identifier or count")
	}
	if base == "" {
		return Job{}, fmt.Errorf("No distributor connected")
	}
	var body io.ReadCloser
	var err error
	if filepath.IsAbs(base) {
		name := filepath.Join(base, id+".json")
		info, statErr := os.Lstat(name)
		if statErr != nil || !info.Mode().IsRegular() {
			return Job{}, fmt.Errorf("No regular %s.json in the connected folder", id)
		}
		f, e := os.Open(name)
		if e != nil {
			return Job{}, fmt.Errorf("No readable %s.json in the connected folder", id)
		}
		body = f
	} else {
		if !validProvider(base) {
			return Job{}, fmt.Errorf("Check distributor address")
		}
		ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		body, err = get(ctx, strings.TrimRight(base, "/")+"/"+id+".json")
		if err != nil {
			return Job{}, fmt.Errorf("Distributor did not return a list for %s", id)
		}
	}
	defer body.Close()
	b, err := io.ReadAll(io.LimitReader(body, (3<<20)+1))
	if err != nil || len(b) > 3<<20 {
		return Job{}, fmt.Errorf("Cannot read distributor list (3 MiB maximum)")
	}
	j, err := readSeries(b)
	if err != nil {
		return Job{}, err
	}
	if j.Identity == nil || j.Identity.SeriesID != id || (total > 0 && j.Count != total) {
		return Job{}, fmt.Errorf("List rejected. Expected series %s with %d episodes and SHA-256 checks", id, total)
	}
	return j, nil
}

func providerAPI(w http.ResponseWriter, r *http.Request, root string) {
	var request struct {
		Op, Base, ID string
		Count        int
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&request) != nil {
		http.Error(w, "Invalid source request", 400)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	if request.Op == "save" {
		if err := writeProvider(root, strings.TrimSpace(request.Base)); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
	}
	base, e := readProvider(root)
	if e != nil {
		http.Error(w, "Could not read saved distributor settings", 500)
		return
	}
	if request.Op == "list" {
		keys := []string{}
		if filepath.IsAbs(base) {
			entries, e := os.ReadDir(base)
			if e != nil {
				http.Error(w, "Cannot open connected folder", 400)
				return
			}
			for _, f := range entries {
				if !f.Type().IsRegular() || !strings.HasSuffix(f.Name(), ".json") {
					continue
				}
				id := strings.TrimSuffix(f.Name(), ".json")
				if sourceKey.MatchString(id) {
					keys = append(keys, id)
				}
			}
		}
		json.NewEncoder(w).Encode(keys)
		return
	}
	if request.Op == "resolve" {
		j, e := resolveManifest(r.Context(), base, request.ID, request.Count)
		if e != nil {
			http.Error(w, e.Error(), 404)
			return
		}
		json.NewEncoder(w).Encode(j)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"base": base})
}
