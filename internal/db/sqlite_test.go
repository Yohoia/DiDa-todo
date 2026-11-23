package db

import (
	"database/sql"
	"path/filepath"
	"reflect"
	"testing"
)

func TestUpgradeRemovesAccountCacheAndPreservesLocalData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dida.db")
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	want := &Snapshot{
		Version: 1,
		Groups:  []Group{{ID: "work", Name: "工作", Collapsed: true}},
		Tasks: []Task{{
			ID: "task", Title: "保留我的待办", GroupID: "work", Status: "todo",
			DueDate: sql.NullString{String: "2026-11-24", Valid: true},
		}},
		Subtasks: []Subtask{{ID: "sub", TaskID: "task", Title: "已完成的子任务", Done: true}},
		Settings: map[string]string{"language": "zh", "accent": "purple", "pinned": "true"},
	}
	if err := d.Save(nil, want); err != nil {
		t.Fatal(err)
	}
	// Simulate the account cache left by an older installation.
	if _, err := d.conn.Exec(`CREATE TABLE user_cache (
		id INTEGER PRIMARY KEY, email TEXT, is_premium INTEGER,
		trial_end_at TEXT, paid_at TEXT, last_sync_at TEXT, server_time TEXT, mac TEXT
	); INSERT INTO user_cache VALUES (1, 'old@example.com', 0, '', NULL, '', '', '')`); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}

	// Reopening twice also checks that the cleanup is safe on later launches.
	for range 2 {
		d, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		got, err := d.Load()
		if err != nil {
			d.Close()
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("local data changed during upgrade:\ngot  %#v\nwant %#v", got, want)
		}
		var count int
		if err := d.conn.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name='user_cache'").Scan(&count); err != nil {
			t.Error(err)
		} else if count != 0 {
			t.Error("old account cache remains")
		}
		if err := d.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
