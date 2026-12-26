//go:build !unix

package hextm

import "os"

func mmapReadOnly(f *os.File, size int) ([]byte, bool, error) {
	buf := make([]byte, size)
	if size == 0 {
		return buf, false, nil
	}
	_, err := f.ReadAt(buf, 0)
	if err != nil {
		return nil, false, err
	}
	return buf, false, nil
}

func munmapReadOnly(_ []byte) error {
	return nil
}
