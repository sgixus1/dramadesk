package main

import (
	"context"
	"crypto/sha1"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSourceIntegrity(t *testing.T) {
	p := filepath.Join("history", "2G.bundle.b64")
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	seen := map[string]int{}
	expected := fmt.Sprintf("%x", sha1.Sum(b))
	if err := verifyInput(ctx, p, expected, 3, seen); err != nil {
		t.Fatal(err)
	}
	if err := verifyInput(ctx, p, "", 7, seen); err == nil || !strings.Contains(err.Error(), "3 and 7") {
		t.Fatal(err)
	}
	if err := verifyInput(ctx, p, strings.Repeat("0", 40), 1, map[string]int{}); err == nil {
		t.Fatal("wrong checksum accepted")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := verifyInput(cancelled, p, "", 1, seen); err != context.Canceled {
		t.Fatal(err)
	}
}
func TestPickerRuntime(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows picker")
	}
	out, e := tool(context.Background(), "", "powershell", "-NoProfile", "-STA", "-Command", "Add-Type -AssemblyName System.Windows.Forms; $f=New-Object System.Windows.Forms.FolderBrowserDialog; $f.GetType().Name; $f.Dispose()")
	if e != nil || out != "FolderBrowserDialog" {
		t.Fatal(e, out)
	}
}
