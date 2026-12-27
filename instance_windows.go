package main

import (
	"os"
	"path/filepath"
	"regexp"
	"syscall"
	"time"
)

// Hold the write handle for the process lifetime. Other instances may only read.
var sessionFile *os.File

func session(root, url string) (string, bool, error) {
	if e := os.MkdirAll(root, 0700); e != nil {
		return "", false, e
	}
	name := filepath.Join(root, "window.dat")
	p, e := syscall.UTF16PtrFromString(name)
	if e != nil {
		return "", false, e
	}
	h, e := syscall.CreateFile(p, syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ, nil, syscall.CREATE_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if e == nil {
		sessionFile = os.NewFile(uintptr(h), name)
		data, err := vault([]byte(url), false)
		if err != nil {
			return "", false, err
		}
		_, err = sessionFile.Write(data)
		return url, true, err
	}
	if e != syscall.Errno(32) {
		return "", false, e
	}
	for i := 0; i < 20; i++ {
		time.Sleep(100 * time.Millisecond)
		// Share writes with the original process while reading its window token.
		rd, err := syscall.CreateFile(p, syscall.GENERIC_READ, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
		if err != nil {
			continue
		}
		f := os.NewFile(uintptr(rd), name)
		buf := make([]byte, 4096)
		n, err := f.Read(buf)
		f.Close()
		if err != nil {
			continue
		}
		raw, err := vault(buf[:n], true)
		if err == nil && regexp.MustCompile(`^http://127\.0\.0\.1:[0-9]{1,5}/#[A-Z2-7]{26}$`).Match(raw) {
			return string(raw), false, nil
		}
	}
	return "", false, e
}
