package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func digest(p string) (string, error) {
	f, e := os.Open(p)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, f)
	return fmt.Sprintf("%x", h.Sum(nil)), e
}
func install(src, parent string) (string, error) {
	data, e := os.ReadFile(filepath.Join(src, "INSTALL.sha256"))
	if e != nil {
		return "", fmt.Errorf("Extract the whole ZIP first. %w", e)
	}
	if e = os.MkdirAll(parent, 0755); e != nil {
		return "", e
	}
	dir, e := os.MkdirTemp(parent, ".DramaDesk-stage-")
	if e != nil {
		return "", e
	}
	defer os.RemoveAll(dir)
	tracked := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		want, path, ok := strings.Cut(strings.TrimSuffix(line, "\r"), "  ")
		if !ok || !fs.ValidPath(path) || !filepath.IsLocal(path) || strings.ContainsAny(path, ":\\") || len(want) != 64 {
			return "", fmt.Errorf("Invalid package manifest")
		}
		tracked[path] = true
		in := filepath.Join(src, path)
		out := filepath.Join(dir, path)
		if e = os.MkdirAll(filepath.Dir(out), 0755); e != nil {
			return "", e
		}
		f, err := os.Open(in)
		if err != nil {
			return "", err
		}
		g, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0755)
		if err != nil {
			f.Close()
			return "", err
		}
		_, err = io.Copy(g, f)
		f.Close()
		ce := g.Close()
		if err != nil {
			return "", err
		}
		if ce != nil {
			return "", ce
		}
		got, err := digest(out)
		if err != nil || got != want {
			return "", fmt.Errorf("File check failed for %s", path)
		}
	}
	for _, name := range []string{"DramaDesk.exe", "ffmpeg.exe", "ffprobe.exe", "source/main.go"} {
		if !tracked[name] {
			return "", fmt.Errorf("Incomplete package: %s", name)
		}
	}
	if e = os.WriteFile(filepath.Join(dir, "INSTALL.sha256"), data, 0644); e != nil {
		return "", e
	}
	dst := filepath.Join(parent, "DramaDesk")
	for i := 1; ; i++ {
		_, e = os.Lstat(dst)
		if os.IsNotExist(e) {
			break
		}
		if e != nil {
			return "", e
		}
		dst = filepath.Join(parent, fmt.Sprintf("DramaDesk-2J-%d", i))
	}
	return dst, os.Rename(dir, dst)
}
func setup() error {
	if runtime.GOOS != "windows" {
		return fmt.Errorf("Windows required")
	}
	src, e := os.Executable()
	if e != nil {
		return e
	}
	fmt.Println("Copying and verifying DramaDesk under D:\\AI ...")
	dir, e := install(filepath.Dir(src), `D:\AI`)
	if e != nil {
		return e
	}
	fmt.Println("Installed:", dir)
	cmd := exec.Command(filepath.Join(dir, "DramaDesk.exe"))
	cmd.Dir = dir
	return cmd.Start()
}
func main() {
	if e := setup(); e != nil {
		fmt.Println("Setup stopped:", e)
		fmt.Println("Press Enter to close.")
		fmt.Scanln()
		os.Exit(1)
	}
}
