package hextm

import (
	"bytes"
	"os"
	"sync"
)

// SortedLineIndex provides zero-copy read-only mmap O(log N) binary search over
// UTF-8 byte-sorted key<TAB>value line files (zh.unihan, zh.pinyin, zh.valid,
// ja.kana, ja.readings, ja.valid, <lang>.capitals).
type SortedLineIndex struct {
	mu        sync.RWMutex
	closed    bool
	mmapped   bool
	data      []byte
	dataStart int
}

// LineEntry is a key/value pair returned by PrefixEntries.
type LineEntry struct {
	Key   string
	Value string
}

// OpenSortedLineIndex mmaps path for zero-copy binary search.
func OpenSortedLineIndex(path string) (*SortedLineIndex, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	size := int(info.Size())
	if size <= 0 {
		return nil, os.ErrNotExist
	}
	data, mmapped, err := mmapReadOnly(f, size)
	if err != nil {
		return nil, err
	}
	pos := 0
	for pos < size {
		b := data[pos]
		if b == '#' || b == '\n' || b == '\r' {
			for pos < size && data[pos] != '\n' {
				pos++
			}
			if pos < size {
				pos++
			}
		} else {
			break
		}
	}
	return &SortedLineIndex{
		mmapped:   mmapped,
		data:      data,
		dataStart: pos,
	}, nil
}

// Close unmaps the underlying file.
func (s *SortedLineIndex) Close() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	var err error
	if s.mmapped {
		err = munmapReadOnly(s.data)
	}
	s.data = nil
	return err
}

// Contains reports whether key exists in the index.
func (s *SortedLineIndex) Contains(key string) bool {
	_, ok := s.LookupValue(key)
	return ok
}

// LookupValue returns the value after '\t' (or "" if key-only) and true if key exists.
func (s *SortedLineIndex) LookupValue(key string) (string, bool) {
	if s == nil || key == "" {
		return "", false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.dataStart >= len(s.data) {
		return "", false
	}
	target := []byte(key)
	lo, hi := s.dataStart, len(s.data)
	for lo < hi {
		mid := lo + ((hi - lo) >> 1)
		ls := mid
		for ls > s.dataStart && s.data[ls-1] != '\n' {
			ls--
		}
		le := mid
		for le < len(s.data) && s.data[le] != '\n' {
			le++
		}
		lineEnd := le
		if lineEnd > ls && s.data[lineEnd-1] == '\r' {
			lineEnd--
		}
		keyEnd := ls
		for keyEnd < lineEnd && s.data[keyEnd] != '\t' {
			keyEnd++
		}
		cmp := bytes.Compare(s.data[ls:keyEnd], target)
		if cmp == 0 {
			if keyEnd < lineEnd && s.data[keyEnd] == '\t' {
				return string(s.data[keyEnd+1 : lineEnd]), true
			}
			return "", true
		}
		if cmp < 0 {
			nextLo := le + 1
			if nextLo <= lo {
				break
			}
			if nextLo > len(s.data) {
				nextLo = len(s.data)
			}
			lo = nextLo
		} else {
			if ls <= lo {
				break
			}
			hi = ls
		}
	}
	return "", false
}

// PrefixEntries returns up to limit entries whose keys start with prefix, in sorted order.
func (s *SortedLineIndex) PrefixEntries(prefix string, limit int) []LineEntry {
	if s == nil || prefix == "" || limit <= 0 {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed || s.dataStart >= len(s.data) {
		return nil
	}
	target := []byte(prefix)
	lo, hi := s.dataStart, len(s.data)
	for lo < hi {
		mid := lo + ((hi - lo) >> 1)
		ls := mid
		for ls > s.dataStart && s.data[ls-1] != '\n' {
			ls--
		}
		le := mid
		for le < len(s.data) && s.data[le] != '\n' {
			le++
		}
		lineEnd := le
		if lineEnd > ls && s.data[lineEnd-1] == '\r' {
			lineEnd--
		}
		keyEnd := ls
		for keyEnd < lineEnd && s.data[keyEnd] != '\t' {
			keyEnd++
		}
		if bytes.Compare(s.data[ls:keyEnd], target) < 0 {
			nextLo := le + 1
			if nextLo <= lo {
				break
			}
			if nextLo > len(s.data) {
				nextLo = len(s.data)
			}
			lo = nextLo
		} else {
			if ls <= lo {
				lo = ls
				break
			}
			hi = ls
		}
	}
	// Align lo to start of line
	for lo > s.dataStart && s.data[lo-1] != '\n' {
		lo--
	}
	out := make([]LineEntry, 0, min(limit, 16))
	pos := lo
	for pos < len(s.data) && len(out) < limit {
		le := pos
		for le < len(s.data) && s.data[le] != '\n' {
			le++
		}
		lineEnd := le
		if lineEnd > pos && s.data[lineEnd-1] == '\r' {
			lineEnd--
		}
		keyEnd := pos
		for keyEnd < lineEnd && s.data[keyEnd] != '\t' {
			keyEnd++
		}
		kBytes := s.data[pos:keyEnd]
		if !bytes.HasPrefix(kBytes, target) {
			if bytes.Compare(kBytes, target) > 0 {
				break
			}
		} else {
			val := ""
			if keyEnd < lineEnd && s.data[keyEnd] == '\t' {
				val = string(s.data[keyEnd+1 : lineEnd])
			}
			out = append(out, LineEntry{Key: string(kBytes), Value: val})
		}
		pos = le + 1
	}
	return out
}
