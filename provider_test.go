package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestProviderDirectory(t *testing.T) {
	root := t.TempDir()
	const id = "undersea-kingdom-1936"
	if err := os.WriteFile(filepath.Join(root, id+".json"), undersea, 0600); err != nil {
		t.Fatal(err)
	}
	if err := writeProvider(root, root); err != nil {
		t.Fatal(err)
	}
	base, err := readProvider(root)
	if err != nil || base != root {
		t.Fatal(err)
	}
	j, err := resolveManifest(context.Background(), base, id, 12)
	if err != nil || j.Identity == nil || j.Identity.SeriesID != id || len(j.Identity.Parts) != 12 {
		t.Fatal(err)
	}
	if _, err = resolveManifest(context.Background(), base, id, 437); err == nil {
		t.Fatal("wrong total")
	}
	const target = "7722534784567626814"
	if err = os.WriteFile(filepath.Join(root, target+".json"), undersea, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = resolveManifest(context.Background(), base, target, 12); err == nil {
		t.Fatal("wrong series")
	}
	for _, key := range []string{"../" + id, "", id + "/x", ".."} {
		if _, err = resolveManifest(context.Background(), base, key, 0); err == nil {
			t.Fatal(key)
		}
	}
	if err = writeProvider(root, ""); err != nil {
		t.Fatal(err)
	}
	if base, err = readProvider(root); err != nil || base != "" {
		t.Fatal("disconnect")
	}
}
func TestProviderHTTPS(t *testing.T) {
	if !validProvider("https://archive.org/metadata/") {
		t.Fatal("HTTPS directory")
	}
	for _, s := range []string{"http://archive.org", "https://archive.org/?test", "https://archive.org/#test", "https://user@archive.org"} {
		if validProvider(s) {
			t.Fatal(s)
		}
	}
}
