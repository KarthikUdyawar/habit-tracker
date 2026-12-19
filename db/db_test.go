package db

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"path/filepath"
	"strings"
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

func TestUnarchiveRestoresHabit(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "habits.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	h, err := store.CreateHabit("Read", "", "#4CAF50")
	if err != nil {
		t.Fatalf("CreateHabit: %v", err)
	}
	if err := store.ArchiveHabit(h.ID); err != nil {
		t.Fatalf("ArchiveHabit: %v", err)
	}
	if err := store.UnarchiveHabit(h.ID); err != nil {
		t.Fatalf("UnarchiveHabit: %v", err)
	}

	items, err := store.ListWithStats()
	if err != nil {
		t.Fatalf("ListWithStats: %v", err)
	}
	if len(items) != 1 || items[0].Archived {
		t.Errorf("after unarchive: got %+v, want one non-archived habit", items)
	}
}

func TestUnarchiveMissingHabitReturnsError(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "habits.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	if err := store.UnarchiveHabit(999); err == nil {
		t.Error("UnarchiveHabit on missing id: got nil error, want error")
	}
}

func TestGetTodayLogReturnsSavedDetails(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "habits.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	h, err := store.CreateHabit("Run", "", "#4CAF50")
	if err != nil {
		t.Fatalf("CreateHabit: %v", err)
	}

	// No log yet: zero values, no error.
	value, note, err := store.GetTodayLog(h.ID)
	if err != nil {
		t.Fatalf("GetTodayLog without log: %v", err)
	}
	if value != 0 || note != "" {
		t.Errorf("no log: got value=%v note=%q, want zero values", value, note)
	}

	if _, err := store.ToggleToday(h.ID); err != nil {
		t.Fatalf("ToggleToday: %v", err)
	}
	today := time.Now().Format("2006-01-02")
	if err := store.SetLogDetails(h.ID, today, 3.5, "easy pace"); err != nil {
		t.Fatalf("SetLogDetails: %v", err)
	}

	value, note, err = store.GetTodayLog(h.ID)
	if err != nil {
		t.Fatalf("GetTodayLog: %v", err)
	}
	if value != 3.5 || note != "easy pace" {
		t.Errorf("got value=%v note=%q, want 3.5 and %q", value, note, "easy pace")
	}
}

func TestListWithStatsExcludesArchivedAndArchivedListHasThem(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "habits.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	active, err := store.CreateHabit("Read", "", "#4CAF50")
	if err != nil {
		t.Fatalf("CreateHabit active: %v", err)
	}
	gone, err := store.CreateHabit("Run", "", "#2196F3")
	if err != nil {
		t.Fatalf("CreateHabit archived: %v", err)
	}
	if err := store.ArchiveHabit(gone.ID); err != nil {
		t.Fatalf("ArchiveHabit: %v", err)
	}

	live, err := store.ListWithStats()
	if err != nil {
		t.Fatalf("ListWithStats: %v", err)
	}
	if len(live) != 1 || live[0].ID != active.ID {
		t.Errorf("ListWithStats: got %d habits, want only the active one", len(live))
	}

	archived, err := store.ListArchivedWithStats()
	if err != nil {
		t.Fatalf("ListArchivedWithStats: %v", err)
	}
	if len(archived) != 1 || archived[0].ID != gone.ID || !archived[0].Archived {
		t.Errorf("ListArchivedWithStats: got %d habits, want only the archived one", len(archived))
	}
}

func TestExportCSVIncludesHabitsWithoutLogs(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "habits.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	withLog, err := store.CreateHabit("Read", "daily book", "#4CAF50")
	if err != nil {
		t.Fatalf("CreateHabit: %v", err)
	}
	noLog, err := store.CreateHabit("Run", "", "#2196F3")
	if err != nil {
		t.Fatalf("CreateHabit: %v", err)
	}
	if _, err := store.ToggleToday(withLog.ID); err != nil {
		t.Fatalf("ToggleToday: %v", err)
	}
	today := time.Now().Format("2006-01-02")
	if err := store.SetLogDetails(withLog.ID, today, 30, "chapter 3"); err != nil {
		t.Fatalf("SetLogDetails: %v", err)
	}

	var buf bytes.Buffer
	if err := store.ExportCSV(&buf); err != nil {
		t.Fatalf("ExportCSV: %v", err)
	}

	records, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatalf("output is not valid CSV: %v", err)
	}

	wantHeader := []string{"habit_id", "habit_name", "habit_description", "habit_color", "habit_archived", "date", "completed", "value", "note"}
	if strings.Join(records[0], ",") != strings.Join(wantHeader, ",") {
		t.Fatalf("header = %v, want %v", records[0], wantHeader)
	}

	var sawNoLog, sawLog bool
	for _, row := range records[1:] {
		switch row[0] {
		case fmt.Sprint(noLog.ID):
			sawNoLog = true
			if row[5] != "" {
				t.Errorf("habit without logs: date = %q, want empty", row[5])
			}
		case fmt.Sprint(withLog.ID):
			sawLog = true
			if row[5] != today || row[7] != "30" || row[8] != "chapter 3" {
				t.Errorf("logged row = %v, want date=%s value=30 note=chapter 3", row, today)
			}
		}
	}
	if !sawNoLog {
		t.Error("habit with no logs missing from export")
	}
	if !sawLog {
		t.Error("logged habit missing from export")
	}
}

func TestCompletionRateLast30Days(t *testing.T) {
	store, err := Open(filepath.Join(t.TempDir(), "habits.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()

	h, err := store.CreateHabit("Read", "", "#4CAF50")
	if err != nil {
		t.Fatalf("CreateHabit: %v", err)
	}

	// Today (done via toggle), yesterday (done), 3 days ago (not done),
	// 40 days ago (done, but outside the 30-day window).
	if _, err := store.ToggleToday(h.ID); err != nil {
		t.Fatalf("ToggleToday: %v", err)
	}
	insert := func(daysAgo, completed int) {
		date := time.Now().AddDate(0, 0, -daysAgo).Format("2006-01-02")
		if _, err := store.db.Exec(
			`INSERT INTO habit_logs (habit_id, date, completed, created_at) VALUES (?, ?, ?, ?)`,
			h.ID, date, completed, time.Now().UTC().Format(time.RFC3339),
		); err != nil {
			t.Fatalf("insert log: %v", err)
		}
	}
	insert(1, 1)
	insert(3, 0)
	insert(40, 1)

	got, err := store.CompletionRate(h.ID, 30)
	if err != nil {
		t.Fatalf("CompletionRate: %v", err)
	}
	want := 2.0 / 30.0
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("CompletionRate(30) = %v, want %v (2 of 30 days)", got, want)
	}
}
