package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

// Exercise the same published file list as the desktop importer, including
// the reverse-order input and source names containing spaces.
func TestLicensedOrderAndReceipt(t *testing.T) {
	j, e := readSeries(undersea)
	if e != nil {
		t.Fatal(e)
	}
	if j.Identity == nil || j.Count != 12 || j.Identity.SeriesID != "undersea-kingdom-1936" {
		t.Fatal("identity missing")
	}
	j.Selected = []int{1, 9, 12}
	links, e := sources(j)
	if e != nil {
		t.Fatal(e)
	}
	r := j.receipt()
	if r.Total != 12 || len(r.Episodes) != 3 || len(links) != 3 {
		t.Fatal("incorrect selection")
	}
	for i, n := range j.Selected {
		p := r.Episodes[i]
		if p.Number != n || !strings.HasPrefix(p.EpisodeID, fmt.Sprintf("%02d ", n)) || !strings.Contains(links[i], strings.ReplaceAll(p.EpisodeID, " ", "%20")) {
			t.Fatal(n, p)
		}
	}
	b, e := json.Marshal(r)
	if e != nil || strings.Contains(string(b), "https://") {
		t.Fatal("receipt includes source links")
	}
	list := strings.Split(j.Links, "\n")
	list[0], list[1] = list[1], list[0]
	j.Links = strings.Join(list, "\n")
	if _, e := sources(j); e == nil {
		t.Fatal("reordered source list accepted")
	}
}
func TestManifestIntegrity(t *testing.T) {
	var m seriesList
	for _, key := range []string{"license", "id", "digest", "count", "repeated hash", "repeated id", "format"} {
		if err := json.Unmarshal(undersea, &m); err != nil {
			t.Fatal(err)
		}
		ep := &m.Episodes[0]
		switch key {
		case "license":
			m.LicenseURL = ""
		case "id":
			m.SeriesID = ""
		case "digest":
			ep.SHA256 = ""
		case "count":
			m.Count--
		case "repeated hash":
			ep.SHA256 = m.Episodes[1].SHA256
		case "repeated id":
			ep.EpisodeID = m.Episodes[1].EpisodeID
		case "format":
			ep.SHA256 = ep.SHA256[1:]
		}
		b, e := json.Marshal(m)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = readSeries(b); e == nil {
			t.Fatalf("accepted %s", key)
		}
	}
	raw, e := os.ReadFile("undersea.json")
	if e != nil {
		t.Fatal(e)
	}
	expected := fmt.Sprintf("%x", sha256.Sum256(raw))
	if e = verifyInput(context.Background(), "undersea.json", expected, 12, map[string]int{}); e != nil {
		t.Fatal(e)
	}
	if e = verifyInput(context.Background(), "undersea.json", m.Episodes[1].SHA256, 12, map[string]int{}); e == nil {
		t.Fatal("mismatched payload")
	}
}
