package app

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Yohoia/DiDa-todo/internal/db"
)

// The UI owns Data. The writer receives independent snapshots, and commits
// only the latest pending save. A final flush drains and closes the store.
type store struct {
	path, lang string
	db         *db.DB
	ch         chan *db.Snapshot
	wg         sync.WaitGroup
	last       *db.Snapshot // writer only, until shutdown
}

func newStore(legacyPath, lang string) *store { return &store{path: legacyPath, lang: lang} }

func (s *store) load() (*Data, error) {
	conn, err := db.Open(filepath.Join(filepath.Dir(s.path), "dida.db"))
	if err != nil {
		return nil, err
	}
	success := false
	defer func() {
		if !success {
			conn.Close()
		}
	}()
	last, err := conn.Load()
	if err != nil {
		return nil, err
	}
	var data *Data
	if last == nil {
		data, err = s.initialData()
		if err != nil {
			return nil, err
		}
		last, err = snapshot(data)
		if err != nil {
			return nil, err
		}
		if err := conn.Save(nil, last); err != nil {
			return nil, fmt.Errorf("initialize task data: %w", err)
		}
	} else {
		data, err = restore(last)
		if err != nil {
			return nil, err
		}
	}
	data.normalize()
	s.db, s.last, s.ch = conn, last, make(chan *db.Snapshot, 1)
	s.wg.Go(func() {
		for next := range s.ch {
			if err := s.commit(next); err != nil {
				log.Println("save:", err)
			}
		}
	})
	success = true
	return data, nil
}

func (s *store) initialData() (*Data, error) {
	b, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return defaultData(s.lang), nil
	}
	if err != nil {
		return nil, err
	}
	if err := backupJSON(s.path+".backup", b); err != nil {
		return nil, fmt.Errorf("back up legacy tasks: %w", err)
	}
	var data *Data
	if err := json.Unmarshal(b, &data); err != nil {
		return nil, fmt.Errorf("read legacy tasks: %w", err)
	}
	if data == nil {
		return nil, errors.New("legacy task file contains no data")
	}
	return data, nil
}

// Write the backup completely before publishing it. Preserve a previous
// backup across retries, even if the original file has since been repaired.
func backupJSON(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".dida-backup-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	n, err := f.Write(data)
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	err = os.Link(f.Name(), path)
	if errors.Is(err, fs.ErrExist) {
		info, statErr := os.Lstat(path)
		if statErr != nil {
			return statErr
		}
		if info.Mode().IsRegular() {
			return nil
		}
		return fmt.Errorf("backup path is not a file: %s", path)
	}
	return err
}

func (s *store) save(data *Data) {
	next, err := snapshot(data)
	if err != nil {
		log.Println("save:", err)
		return
	}
	select {
	case s.ch <- next:
	default:
		select {
		case <-s.ch:
		default:
		}
		s.ch <- next
	}
}

func (s *store) flush(data *Data) {
	close(s.ch)
	s.wg.Wait()
	next, err := snapshot(data)
	if err == nil {
		err = s.commit(next)
	}
	if err != nil {
		log.Println("save:", err)
	}
	if err := s.db.Close(); err != nil {
		log.Println("close task database:", err)
	}
}

func (s *store) commit(next *db.Snapshot) error {
	if err := s.db.Save(s.last, next); err != nil {
		return err
	}
	s.last = next
	return nil
}

func snapshot(data *Data) (*db.Snapshot, error) {
	next := &db.Snapshot{Version: data.Version, Settings: map[string]string{}}
	if data.Settings != nil {
		raw, err := json.Marshal(data.Settings)
		if err != nil {
			return nil, err
		}
		var settings map[string]json.RawMessage
		if err := json.Unmarshal(raw, &settings); err != nil {
			return nil, err
		}
		for k, v := range settings {
			next.Settings[k] = string(v)
		}
	}
	for i, g := range data.Groups {
		if g == nil {
			return nil, errors.New("empty group")
		}
		next.Groups = append(next.Groups, db.Group{ID: g.ID, Name: g.Name, Collapsed: g.Collapsed, Position: i})
	}
	for i, t := range data.Tasks {
		if t == nil {
			return nil, errors.New("empty task")
		}
		var toggled sql.NullString
		if !t.ToggledAt.IsZero() {
			toggled = encodeTime(&t.ToggledAt)
		}
		next.Tasks = append(next.Tasks, db.Task{ID: t.ID, Title: t.Title, GroupID: t.GroupID, Status: string(t.Status),
			CreatedAt: t.CreatedAt.Format(time.RFC3339Nano), ToggledAt: toggled, DueDate: encodeTime(t.DueDate),
			RemindAt: encodeTime(t.RemindAt), Done: t.Done, Collapsed: t.Collapsed, Position: i})
		for j, sub := range t.Subtasks {
			if sub == nil {
				return nil, errors.New("empty subtask")
			}
			next.Subtasks = append(next.Subtasks, db.Subtask{ID: sub.ID, TaskID: t.ID, Title: sub.Title, Done: sub.Done, Position: j})
		}
	}
	return next, nil
}

func encodeTime(t *time.Time) sql.NullString {
	if t == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: t.Format(time.RFC3339Nano), Valid: true}
}

func decodeTime(s sql.NullString) (*time.Time, error) {
	if !s.Valid {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339Nano, s.String)
	return &t, err
}

func restore(s *db.Snapshot) (*Data, error) {
	d := &Data{Version: s.Version}
	if len(s.Settings) != 0 {
		settings := make(map[string]json.RawMessage, len(s.Settings))
		for k, v := range s.Settings {
			settings[k] = json.RawMessage(v)
		}
		raw, err := json.Marshal(settings)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &d.Settings); err != nil {
			return nil, err
		}
	}
	for _, g := range s.Groups {
		d.Groups = append(d.Groups, &Group{ID: g.ID, Name: g.Name, Collapsed: g.Collapsed})
	}
	tasks := make(map[string]*Task, len(s.Tasks))
	for _, row := range s.Tasks {
		created, err := time.Parse(time.RFC3339Nano, row.CreatedAt)
		if err != nil {
			return nil, err
		}
		toggled, err := decodeTime(row.ToggledAt)
		if err != nil {
			return nil, err
		}
		due, err := decodeTime(row.DueDate)
		if err != nil {
			return nil, err
		}
		remind, err := decodeTime(row.RemindAt)
		if err != nil {
			return nil, err
		}
		t := &Task{ID: row.ID, Title: row.Title, GroupID: row.GroupID, Status: Status(row.Status),
			CreatedAt: created, Done: row.Done, Collapsed: row.Collapsed, DueDate: due, RemindAt: remind}
		if toggled != nil {
			t.ToggledAt = *toggled
		}
		tasks[t.ID] = t
		d.Tasks = append(d.Tasks, t)
	}
	for _, sub := range s.Subtasks {
		t := tasks[sub.TaskID]
		if t == nil {
			return nil, fmt.Errorf("subtask %s has no parent", sub.ID)
		}
		t.Subtasks = append(t.Subtasks, &Subtask{ID: sub.ID, Title: sub.Title, Done: sub.Done})
	}
	return d, nil
}
