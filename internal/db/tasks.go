package db

import (
	"database/sql"
	"errors"
	"fmt"
)

type Group struct {
	ID, Name  string
	Collapsed bool
	Position  int
}

type Task struct {
	ID, Title, GroupID, Status, CreatedAt string
	ToggledAt, DueDate, RemindAt          sql.NullString
	Done, Collapsed                       bool
	Position                              int
}

type Subtask struct {
	ID, TaskID, Title string
	Done              bool
	Position          int
}

type Snapshot struct {
	Version  int
	Groups   []Group
	Tasks    []Task
	Subtasks []Subtask
	Settings map[string]string
}

// Load returns nil until the first successful save or legacy import.
func (d *DB) Load() (s *Snapshot, err error) {
	err = d.transaction(func(tx *sql.Tx) error {
		var version int
		if err := tx.QueryRow("SELECT data_version FROM metadata WHERE id = 1").Scan(&version); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil
			}
			return err
		}
		next := &Snapshot{Version: version, Settings: map[string]string{}}
		var err error
		next.Groups, err = readRows(tx, "SELECT id, name, collapsed, position FROM groups ORDER BY position, id", func(r *sql.Rows, v *Group) error {
			return r.Scan(&v.ID, &v.Name, &v.Collapsed, &v.Position)
		})
		if err != nil {
			return err
		}
		next.Tasks, err = readRows(tx, "SELECT id, title, group_id, status, created_at, toggled_at, due_date, remind_at, done, collapsed, position FROM tasks ORDER BY position, id", func(r *sql.Rows, v *Task) error {
			return r.Scan(&v.ID, &v.Title, &v.GroupID, &v.Status, &v.CreatedAt, &v.ToggledAt, &v.DueDate, &v.RemindAt, &v.Done, &v.Collapsed, &v.Position)
		})
		if err != nil {
			return err
		}
		next.Subtasks, err = readRows(tx, "SELECT id, task_id, title, done, position FROM subtasks ORDER BY task_id, position, id", func(r *sql.Rows, v *Subtask) error {
			return r.Scan(&v.ID, &v.TaskID, &v.Title, &v.Done, &v.Position)
		})
		if err != nil {
			return err
		}
		settings, err := readRows(tx, "SELECT key, value FROM settings", func(r *sql.Rows, v *[2]string) error {
			return r.Scan(&v[0], &v[1])
		})
		if err != nil {
			return err
		}
		for _, v := range settings {
			next.Settings[v[0]] = v[1]
		}
		s = next
		return nil
	})
	return s, err
}

// Save commits one logical change to the task list. The caller passes the
// last committed snapshot, so unchanged rows need no writes.
func (d *DB) Save(before, after *Snapshot) error {
	previous := before
	if previous == nil {
		previous = &Snapshot{}
	}
	return d.transaction(func(tx *sql.Tx) error {
		groups, oldGroups, err := index(after.Groups, previous.Groups, func(g Group) string { return g.ID })
		if err != nil {
			return fmt.Errorf("groups: %w", err)
		}
		tasks, oldTasks, err := index(after.Tasks, previous.Tasks, func(t Task) string { return t.ID })
		if err != nil {
			return fmt.Errorf("tasks: %w", err)
		}
		subs, oldSubs, err := index(after.Subtasks, previous.Subtasks, func(s Subtask) string { return s.ID })
		if err != nil {
			return fmt.Errorf("subtasks: %w", err)
		}

		for id, g := range groups {
			if old, ok := oldGroups[id]; ok && old == g {
				continue
			}
			if _, err := tx.Exec("INSERT INTO groups VALUES (?, ?, ?, ?) ON CONFLICT(id) DO UPDATE SET name=excluded.name, collapsed=excluded.collapsed, position=excluded.position", g.ID, g.Name, g.Collapsed, g.Position); err != nil {
				return err
			}
		}
		for id, t := range tasks {
			if old, ok := oldTasks[id]; ok && old == t {
				continue
			}
			if _, err := tx.Exec(`INSERT INTO tasks (id, title, group_id, status, done, toggled_at, created_at, collapsed, due_date, remind_at, position)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(id) DO UPDATE SET title=excluded.title,
				group_id=excluded.group_id, status=excluded.status, done=excluded.done, toggled_at=excluded.toggled_at,
				created_at=excluded.created_at, collapsed=excluded.collapsed, due_date=excluded.due_date,
				remind_at=excluded.remind_at, position=excluded.position`, t.ID, t.Title, t.GroupID, t.Status, t.Done, t.ToggledAt, t.CreatedAt, t.Collapsed, t.DueDate, t.RemindAt, t.Position); err != nil {
				return err
			}
		}
		for id, s := range subs {
			if old, ok := oldSubs[id]; ok && old == s {
				continue
			}
			if _, err := tx.Exec("INSERT INTO subtasks VALUES (?, ?, ?, ?, ?) ON CONFLICT(id) DO UPDATE SET task_id=excluded.task_id, title=excluded.title, done=excluded.done, position=excluded.position", s.ID, s.TaskID, s.Title, s.Done, s.Position); err != nil {
				return err
			}
		}
		if err := removeMissing(tx, "DELETE FROM subtasks WHERE id = ?", oldSubs, subs); err != nil {
			return err
		}
		if err := removeMissing(tx, "DELETE FROM tasks WHERE id = ?", oldTasks, tasks); err != nil {
			return err
		}
		if err := removeMissing(tx, "DELETE FROM groups WHERE id = ?", oldGroups, groups); err != nil {
			return err
		}
		for k, v := range after.Settings {
			if previous.Settings[k] == v {
				continue
			}
			if _, err := tx.Exec("INSERT INTO settings VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", k, v); err != nil {
				return err
			}
		}
		if err := removeMissing(tx, "DELETE FROM settings WHERE key = ?", previous.Settings, after.Settings); err != nil {
			return err
		}
		if before == nil || previous.Version != after.Version {
			_, err = tx.Exec("INSERT INTO metadata VALUES (1, ?) ON CONFLICT(id) DO UPDATE SET data_version=excluded.data_version", after.Version)
		}
		return err
	})
}

func index[T any](next, previous []T, key func(T) string) (map[string]T, map[string]T, error) {
	old := make(map[string]T, len(previous))
	for _, v := range previous {
		old[key(v)] = v
	}
	rows := make(map[string]T, len(next))
	for _, v := range next {
		id := key(v)
		if _, ok := rows[id]; id == "" || ok {
			return nil, nil, fmt.Errorf("invalid or duplicate ID %q", id)
		}
		rows[id] = v
	}
	return rows, old, nil
}

func removeMissing[T any](tx *sql.Tx, query string, previous, next map[string]T) error {
	for id := range previous {
		if _, exists := next[id]; !exists {
			if _, err := tx.Exec(query, id); err != nil {
				return err
			}
		}
	}
	return nil
}
