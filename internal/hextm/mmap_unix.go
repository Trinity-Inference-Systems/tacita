//go:build unix

package hextm

import (
	"os"
	"syscall"
)

func mmapReadOnly(f *os.File, size int) ([]byte, bool, error) {
	if size == 0 {
		return nil, false, nil
	}
	b, err := syscall.Mmap(int(f.Fd()), 0, size, syscall.PROT_READ, syscall.MAP_PRIVATE)
	if err != nil {
		// Fall back to regular read if filesystem doesn't support mmap.
		buf := make([]byte, size)
		_, rerr := f.ReadAt(buf, 0)
		if rerr != nil {
			return nil, false, rerr
		}
		return buf, false, nil
	}
	return b, true, nil
}

func munmapReadOnly(b []byte) error {
	if len(b) == 0 {
		return nil
	}
	return syscall.Munmap(b)
}
