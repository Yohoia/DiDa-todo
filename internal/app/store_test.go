package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func writeLegacy(t *testing.T, path string, d *Data) []byte {
	t.Helper()
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestSQLiteMigratesAndPreservesExistingTasks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dida.json")
	d := defaultData(langZh)
	d.Settings.FloatX, d.Settings.FloatY = 1420, 550
	d.Settings.DimAway, d.Settings.Shortcut, d.Settings.Accent = false, "", "purple"
	slices.Reverse(d.Groups)
	slices.Reverse(d.Tasks)
	last := d.Tasks[len(d.Tasks)-1]
	slices.Reverse(last.Subtasks)
	last.Subtasks[0].Done = true
	due := time.Date(2026, 11, 21, 0, 0, 0, 0, time.FixedZone("UTC+8", 8*60*60))
	reminder := due.Add(9*time.Hour + 30*time.Minute)
	last.DueDate, last.RemindAt = &due, &reminder
	last.Collapsed = true
	original := writeLegacy(t, path, d)

	st := newStore(path, langEn)
	got, err := st.load()
	if err != nil {
		t.Fatal(err)
	}
	saved, err := json.Marshal(got)
	if err != nil || !bytes.Equal(saved, original) {
		t.Fatalf("migration changed data: %v\n%s\n%s", err, original, saved)
	}
	for _, p := range []string{path, path + ".backup"} {
		data, err := os.ReadFile(p)
		if err != nil || !bytes.Equal(data, original) {
			t.Fatalf("%s was not preserved: %v", p, err)
		}
	}

	// Exercise inserts, foreign key updates, cascaded deletion and settings.
	got.Tasks[0].GroupID = got.Groups[1].ID
	got.Tasks[0].Title = "改名"
	got.Tasks = slices.DeleteFunc(got.Tasks, func(task *Task) bool { return task.GroupID == got.Groups[0].ID })
	got.Groups = got.Groups[1:]
	got.Groups = append(got.Groups, &Group{ID: "new", Name: "New group"})
	got.Tasks = append(got.Tasks, &Task{ID: "new-task", GroupID: "new", Title: "new task", Status: StatusTodo})
	got.Settings.FloatX = 0
	st.save(got)
	got.Settings.FloatY = 0
	st.flush(got)

	reopened := newStore(path, langEn)
	final, err := reopened.load()
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.flush(final)
	want, _ := json.Marshal(got)
	actual, _ := json.Marshal(final)
	if !bytes.Equal(want, actual) {
		t.Fatalf("SQLite changes not preserved:\n%s\n%s", want, actual)
	}
}

func TestFailedMigrationCanBeRetried(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dida.json")
	d := defaultData(langEn)
	group := d.Tasks[0].GroupID
	d.Tasks[0].GroupID = "missing"
	original := writeLegacy(t, path, d)
	if _, err := newStore(path, langEn).load(); err == nil {
		t.Fatal("foreign key failure was ignored")
	}

	d.Tasks[0].GroupID = group
	writeLegacy(t, path, d)
	st := newStore(path, langEn)
	got, err := st.load()
	if err != nil {
		t.Fatal(err)
	}
	defer st.flush(got)
	if len(got.Tasks) != len(d.Tasks) {
		t.Fatal("retry did not import tasks")
	}
	data, err := os.ReadFile(path + ".backup")
	if err != nil || !bytes.Equal(data, original) {
		t.Fatalf("original backup changed: %v", err)
	}
}
