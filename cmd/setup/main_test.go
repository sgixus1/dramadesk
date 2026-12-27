package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSafeInstall(t *testing.T) {
	src, parent := t.TempDir(), t.TempDir()
	var data string
	os.Mkdir(filepath.Join(src, "source"), 0755)
	for _, f := range []string{"DramaDesk.exe", "ffmpeg.exe", "ffprobe.exe", "source/main.go"} {
		p := filepath.Join(src, f)
		os.WriteFile(p, []byte(f), 0600)
		h, _ := digest(p)
		data += h + "  " + f + "\n"
	}
	os.WriteFile(filepath.Join(src, "INSTALL.sha256"), []byte(data), 0600)
	first, e := install(src, parent)
	if e != nil || filepath.Base(first) != "DramaDesk" {
		t.Fatal(first, e)
	}
	next, e := install(src, parent)
	if e != nil || first == next {
		t.Fatal(next, e)
	}
	os.WriteFile(filepath.Join(src, "DramaDesk.exe"), []byte("damaged"), 0600)
	if _, e = install(src, parent); e == nil {
		t.Fatal("corrupt copy accepted")
	}
	items, _ := os.ReadDir(parent)
	if len(items) != 2 {
		t.Fatal("incomplete install left behind")
	}
}

func TestFullPackage(t *testing.T) {
	src := os.Getenv("DRAMADESK_PACKAGE")
	if src == "" {
		t.Skip("release packaging check")
	}
	dst, e := install(src, t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range []string{"DramaDesk.exe", "Install-DramaDesk.exe", "ffmpeg.exe", "ffprobe.exe", "source/ui.html", "source/vendor/github.com/skip2/go-qrcode/LICENSE"} {
		x, e := digest(filepath.Join(dst, f))
		if e != nil {
			t.Fatal(e)
		}
		y, e := digest(filepath.Join(src, f))
		if e != nil || x != y {
			t.Fatal(f, e)
		}
	}
}
