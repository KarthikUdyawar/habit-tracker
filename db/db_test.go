package db

import (
	"path/filepath"
	"testing"
	"time"
)

func TestOpenCreatesSchemaAndIsIdempotent(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "nested", "habits.db")

	store, err := Open(dbPath)
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	store, err = Open(dbPath)
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	defer store.Close()

	for _, table := range []string{"habits", "habit_logs"} {
		var name string
		err := store.db.QueryRow(
			`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table,
		).Scan(&name)
		if err != nil {
			t.Errorf("table %q missing: %v", table, err)
		}
	}
}

func TestDeleteHabitRemovesItsLogs(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "habits.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	h, err := store.CreateHabit("Read", "", "#4CAF50")
	if err != nil {
		t.Fatalf("CreateHabit: %v", err)
	}
	if _, err := store.ToggleToday(h.ID); err != nil {
		t.Fatalf("ToggleToday: %v", err)
	}

	if err := store.DeleteHabit(h.ID); err != nil {
		t.Fatalf("DeleteHabit: %v", err)
	}

	var logs int
	if err := store.db.QueryRow(
		`SELECT COUNT(*) FROM habit_logs WHERE habit_id = ?`, h.ID,
	).Scan(&logs); err != nil {
		t.Fatalf("count logs: %v", err)
	}
	if logs != 0 {
		t.Errorf("orphaned logs after delete: got %d, want 0", logs)
	}
}

func TestUpdateAndArchiveMissingHabitReturnError(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "habits.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	if err := store.UpdateHabit(999, "x", "", "#4CAF50"); err == nil {
		t.Error("UpdateHabit on missing id: got nil error, want error")
	}
	if err := store.ArchiveHabit(999); err == nil {
		t.Error("ArchiveHabit on missing id: got nil error, want error")
	}
}

func TestCreateHabitRejectsBlankName(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "habits.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	for _, name := range []string{"", "   ", "\t\n"} {
		if _, err := store.CreateHabit(name, "", "#4CAF50"); err == nil {
			t.Errorf("CreateHabit(%q): got nil error, want error", name)
		}
	}
}

func TestUpdateHabitRejectsBlankName(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "habits.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	h, err := store.CreateHabit("Read", "", "#4CAF50")
	if err != nil {
		t.Fatalf("CreateHabit: %v", err)
	}

	for _, name := range []string{"", "   "} {
		if err := store.UpdateHabit(h.ID, name, "", "#4CAF50"); err == nil {
			t.Errorf("UpdateHabit(%q): got nil error, want error", name)
		}
	}
}

func TestUntoggleKeepsLogRowWithCompletedZero(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "habits.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	h, err := store.CreateHabit("Read", "", "#4CAF50")
	if err != nil {
		t.Fatalf("CreateHabit: %v", err)
	}
	if _, err := store.ToggleToday(h.ID); err != nil {
		t.Fatalf("ToggleToday on: %v", err)
	}
	if _, err := store.ToggleToday(h.ID); err != nil {
		t.Fatalf("ToggleToday off: %v", err)
	}

	var completed int
	if err := store.db.QueryRow(
		`SELECT completed FROM habit_logs WHERE habit_id = ?`, h.ID,
	).Scan(&completed); err != nil {
		t.Fatalf("expected log row kept after untoggle: %v", err)
	}
	if completed != 0 {
		t.Errorf("completed after untoggle: got %d, want 0", completed)
	}
}

func TestSetLogDetailsStoresValueAndNote(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "habits.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	h, err := store.CreateHabit("Run", "", "#4CAF50")
	if err != nil {
		t.Fatalf("CreateHabit: %v", err)
	}
	if _, err := store.ToggleToday(h.ID); err != nil {
		t.Fatalf("ToggleToday: %v", err)
	}

	today := time.Now().Format("2006-01-02")
	if err := store.SetLogDetails(h.ID, today, 5.2, "morning run"); err != nil {
		t.Fatalf("SetLogDetails: %v", err)
	}

	var value float64
	var note string
	if err := store.db.QueryRow(
		`SELECT value, note FROM habit_logs WHERE habit_id = ? AND date = ?`, h.ID, today,
	).Scan(&value, &note); err != nil {
		t.Fatalf("read back: %v", err)
	}
	if value != 5.2 || note != "morning run" {
		t.Errorf("got value=%v note=%q, want value=5.2 note=%q", value, note, "morning run")
	}
}
