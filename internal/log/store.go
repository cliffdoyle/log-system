package log

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"
	"sync"
)

var (
	enc = binary.BigEndian
)

const (
	lenWidth = 8
)

type store struct {
	*os.File
	mu   sync.Mutex
	Buf  *bufio.Writer
	Size uint64
}

func NewStore(f *os.File) (*store, error) {
	fi, err := os.Stat(f.Name())
	if err != nil {
		return nil, err
	}
	fmt.Println(fi)

	size := uint64(fi.Size())

	return &store{
		File: f,
		Size: size,
		Buf:  bufio.NewWriter(f),
	}, nil
}

func (s *store) Append(p []byte) (n uint64, pos uint64, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	pos = s.Size
	err = binary.Write(s.Buf, enc, uint64(len(p)))
	if err != nil {
		return 0, 0, err
	}
	w, err := s.Buf.Write(p)
	if err != nil {
		return 0, 0, err
	}
	w += lenWidth
	s.Size += uint64(w)
	return uint64(w), pos, nil
}

func (s *store) Read(pos uint64) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// var err error

	err := s.Buf.Flush()
	if err != nil {
		return nil, err
	}

	size := make([]byte, lenWidth)
	_, err1 := s.File.ReadAt(size, int64(pos))
	if err1 != nil {
		return nil, err1
	}

	b := make([]byte, enc.Uint64(size))
	_, err2 := s.File.ReadAt(b, int64(pos+lenWidth))
	if err2 != nil {
		return nil, err2
	}
	return b, nil
}

func (s *store) ReadAt(p []byte, off int64) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	err := s.Buf.Flush()
	if err != nil {
		return 0, err
	}
	return s.File.ReadAt(p, off)
}
