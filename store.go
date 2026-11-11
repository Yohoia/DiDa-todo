package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"
)

// store keeps Data in a JSON file. Saves are written by a goroutine, the
// latest one only, so that typing fast never waits for the disk.
type store struct {
	path    string
	lang    string // the language of the data a first launch makes
	ch      chan payload
	mu      sync.Mutex
	seq     uint64 // the last save asked for; main thread only
	written uint64 // the last save on disk; guarded by mu
}

type payload struct {
	seq  uint64
	data []byte
}

func newStore(path, lang string) *store {
	s := &store{path: path, lang: lang, ch: make(chan payload, 1)}
	go func() {
		for p := range s.ch {
			s.write(p)
		}
	}()
	return s
}

// load reads the file: the default data when there is none yet. A file
// that does not parse is kept beside it, and the default data returned
// with the error.
func (s *store) load() (*Data, error) {
	b, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return defaultData(s.lang), nil
	}
	if err != nil {
		return defaultData(s.lang), err
	}
	var d Data
	if err := json.Unmarshal(b, &d); err != nil {
		backup := s.path + ".broken"
		_ = os.Rename(s.path, backup)
		return defaultData(s.lang), fmt.Errorf("%s", tr(s.lang, "data.broken", filepath.Base(backup)))
	}
	d.normalize()
	return &d, nil
}

// save writes d soon, replacing a save still waiting.
func (s *store) save(d *Data) {
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		log.Println("save:", err)
		return
	}
	s.seq++
	p := payload{s.seq, b}
	for {
		select {
		case s.ch <- p:
			return
		default:
			select {
			case <-s.ch: // drop the older save
			default:
			}
		}
	}
}

// flush writes d now, as the app quits.
func (s *store) flush(d *Data) {
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		log.Println("save:", err)
		return
	}
	s.seq++
	s.write(payload{s.seq, b})
}

func (s *store) write(p payload) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if p.seq <= s.written {
		return
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		log.Println("save:", err)
		return
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, p.data, 0o644); err != nil {
		log.Println("save:", err)
		return
	}
	if err := os.Rename(tmp, s.path); err != nil {
		log.Println("save:", err)
		return
	}
	s.written = p.seq
}
