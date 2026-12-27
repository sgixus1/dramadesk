package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

type blob struct {
	size  uint32
	bytes *byte
}

func vault(data []byte, decrypt bool) ([]byte, error) {
	if len(data) == 0 {
		return nil, syscall.EINVAL
	}
	name := "CryptProtectData"
	if decrypt {
		name = "CryptUnprotectData"
	}
	proc := syscall.NewLazyDLL("crypt32.dll").NewProc(name)
	in := blob{uint32(len(data)), &data[0]}
	var out blob
	ok, _, err := proc.Call(uintptr(unsafe.Pointer(&in)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&out)))
	runtime.KeepAlive(data)
	if ok == 0 {
		return nil, err
	}
	defer syscall.LocalFree(syscall.Handle(unsafe.Pointer(out.bytes)))
	return append([]byte(nil), unsafe.Slice(out.bytes, out.size)...), nil
}
