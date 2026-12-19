package db

import (
	"database/sql"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/KarthikUdyawar/habit-tracker/models"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(dbPath string) (*Store, error) {
	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}

	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(1)

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS habits (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT DEFAULT '',
		color TEXT DEFAULT '#4CAF50',
		created_at TEXT NOT NULL,
		archived INTEGER DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS habit_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		habit_id INTEGER NOT NULL,
		date TEXT NOT NULL,
		completed INTEGER DEFAULT 1,
		value REAL DEFAULT 0,
		note TEXT DEFAULT '',
		created_at TEXT NOT NULL,
		UNIQUE(habit_id, date),
		FOREIGN KEY(habit_id) REFERENCES habits(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_logs_habit_date ON habit_logs(habit_id, date);
	`
	_, err := s.db.Exec(schema)
	return err
}

func (s *Store) CreateHabit(name, description, color string) (*models.Habit, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("habit name is required")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(
		`INSERT INTO habits (name, description, color, created_at) VALUES (?, ?, ?, ?)`,
		name, description, color, now,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &models.Habit{
		ID:          id,
		Name:        name,
		Description: description,
		Color:       color,
		CreatedAt:   time.Now().UTC(),
		Archived:    false,
	}, nil
}

func (s *Store) ListHabits(includeArchived bool) ([]models.Habit, error) {
	query := `SELECT id, name, description, color, created_at, archived FROM habits`
	if !includeArchived {
		query += ` WHERE archived = 0`
	}
	query += ` ORDER BY id ASC`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var habits []models.Habit
	for rows.Next() {
		var h models.Habit
		var created string
		var archived int
		if err := rows.Scan(&h.ID, &h.Name, &h.Description, &h.Color, &created, &archived); err != nil {
			return nil, err
		}
		h.CreatedAt, _ = time.Parse(time.RFC3339, created)
		h.Archived = archived == 1
		habits = append(habits, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return habits, nil
}

func (s *Store) UpdateHabit(id int64, name, description, color string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("habit name is required")
	}
	res, err := s.db.Exec(
		`UPDATE habits SET name = ?, description = ?, color = ? WHERE id = ?`,
		name, description, color, id,
	)
	if err != nil {
		return err
	}
	return requireOneRow(res, id)
}

func (s *Store) ArchiveHabit(id int64) error {
	res, err := s.db.Exec(`UPDATE habits SET archived = 1 WHERE id = ?`, id)
	if err != nil {
		return err
	}
	return requireOneRow(res, id)
}

func (s *Store) UnarchiveHabit(id int64) error {
	res, err := s.db.Exec(`UPDATE habits SET archived = 0 WHERE id = ?`, id)
	if err != nil {
		return err
	}
	return requireOneRow(res, id)
}

func requireOneRow(res sql.Result, id int64) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("habit %d not found", id)
	}
	return nil
}

func (s *Store) DeleteHabit(id int64) error {
	_, err := s.db.Exec(`DELETE FROM habits WHERE id = ?`, id)
	return err
}

func (s *Store) ToggleToday(habitID int64) (bool, error) {
	today := time.Now().Format("2006-01-02")
	now := time.Now().UTC().Format(time.RFC3339)

	var completed int
	err := s.db.QueryRow(
		`INSERT INTO habit_logs (habit_id, date, completed, value, note, created_at)
		 VALUES (?, ?, 1, 0, '', ?)
		 ON CONFLICT(habit_id, date) DO UPDATE SET completed = 1 - habit_logs.completed
		 RETURNING completed`,
		habitID, today, now,
	).Scan(&completed)
	return completed == 1, err
}

// SetLogDetails sets the optional value and note on an existing day's log.
// It errors if the habit has no log for that date, so it never creates rows.
func (s *Store) SetLogDetails(habitID int64, date string, value float64, note string) error {
	res, err := s.db.Exec(
		`UPDATE habit_logs SET value = ?, note = ? WHERE habit_id = ? AND date = ?`,
		value, note, habitID, date,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("no log for habit %d on %s", habitID, date)
	}
	return nil
}

// GetTodayLog returns today's value and note. A habit with no log today
// returns zero values and no error.
func (s *Store) GetTodayLog(habitID int64) (float64, string, error) {
	today := time.Now().Format("2006-01-02")
	var value float64
	var note string
	err := s.db.QueryRow(
		`SELECT value, note FROM habit_logs WHERE habit_id = ? AND date = ?`,
		habitID, today,
	).Scan(&value, &note)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", nil
	}
	if err != nil {
		return 0, "", err
	}
	return value, note, nil
}

// ExportCSV writes every habit and its logs as CSV, one row per log. A habit
// with no logs still gets one row with empty log fields, so no habit is dropped.
func (s *Store) ExportCSV(w io.Writer) error {
	rows, err := s.db.Query(`
		SELECT h.id, h.name, h.description, h.color, h.archived,
		       l.date, l.completed, l.value, l.note
		FROM habits h
		LEFT JOIN habit_logs l ON l.habit_id = h.id
		ORDER BY h.id, l.date`)
	if err != nil {
		return err
	}
	defer rows.Close()

	cw := csv.NewWriter(w)
	if err := cw.Write([]string{
		"habit_id", "habit_name", "habit_description", "habit_color", "habit_archived",
		"date", "completed", "value", "note",
	}); err != nil {
		return err
	}

	for rows.Next() {
		var (
			id                int64
			name, desc, color string
			archived          int
			date, note        sql.NullString
			completed         sql.NullInt64
			value             sql.NullFloat64
		)
		if err := rows.Scan(&id, &name, &desc, &color, &archived, &date, &completed, &value, &note); err != nil {
			return err
		}

		record := []string{
			strconv.FormatInt(id, 10), name, desc, color, strconv.Itoa(archived),
			"", "", "", "",
		}
		if date.Valid {
			record[5] = date.String
			record[6] = strconv.FormatInt(completed.Int64, 10)
			record[7] = strconv.FormatFloat(value.Float64, 'f', -1, 64)
			record[8] = note.String
		}
		if err := cw.Write(record); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}

	cw.Flush()
	return cw.Error()
}

// CompletionRate returns the share of the last `days` calendar days (today
// included) on which the habit was completed, as a value from 0 to 1.
func (s *Store) CompletionRate(habitID int64, days int) (float64, error) {
	if days <= 0 {
		return 0, fmt.Errorf("days must be positive, got %d", days)
	}
	start := time.Now().AddDate(0, 0, -(days - 1)).Format("2006-01-02")
	var done int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM habit_logs WHERE habit_id = ? AND completed = 1 AND date >= ?`,
		habitID, start,
	).Scan(&done)
	if err != nil {
		return 0, err
	}
	return float64(done) / float64(days), nil
}

func (s *Store) IsDoneToday(habitID int64) (bool, error) {
	today := time.Now().Format("2006-01-02")
	var count int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM habit_logs WHERE habit_id = ? AND date = ? AND completed = 1`,
		habitID, today,
	).Scan(&count)
	return count > 0, err
}

func (s *Store) GetStreak(habitID int64) (current, best, total int, err error) {
	rows, err := s.db.Query(
		`SELECT date FROM habit_logs WHERE habit_id = ? AND completed = 1 ORDER BY date DESC`,
		habitID,
	)
	if err != nil {
		return 0, 0, 0, err
	}
	defer rows.Close()

	var dates []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			return 0, 0, 0, err
		}
		dates = append(dates, d)
	}
	total = len(dates)
	if total == 0 {
		return 0, 0, 0, nil
	}

	// Current streak
	today := time.Now()
	expected := today
	for _, d := range dates {
		parsed, _ := time.Parse("2006-01-02", d)
		if parsed.Format("2006-01-02") == expected.Format("2006-01-02") {
			current++
			expected = expected.AddDate(0, 0, -1)
		} else if parsed.Before(expected) {
			// allow yesterday if today not done yet
			if current == 0 && parsed.Format("2006-01-02") == today.AddDate(0, 0, -1).Format("2006-01-02") {
				current++
				expected = parsed.AddDate(0, 0, -1)
			} else {
				break
			}
		} else {
			break
		}
	}

	// Best streak
	best = 1
	streak := 1
	for i := 1; i < len(dates); i++ {
		prev, _ := time.Parse("2006-01-02", dates[i-1])
		curr, _ := time.Parse("2006-01-02", dates[i])
		if prev.Sub(curr).Hours() == 24 {
			streak++
			if streak > best {
				best = streak
			}
		} else {
			streak = 1
		}
	}
	if current > best {
		best = current
	}

	return current, best, total, nil
}

func (s *Store) ListWithStats() ([]models.HabitWithStats, error) {
	return s.statsFor(false)
}

// ListArchivedWithStats returns only archived habits, for the Archive tab.
func (s *Store) ListArchivedWithStats() ([]models.HabitWithStats, error) {
	return s.statsFor(true)
}

func (s *Store) statsFor(archived bool) ([]models.HabitWithStats, error) {
	habits, err := s.ListHabits(true)
	if err != nil {
		return nil, err
	}

	var result []models.HabitWithStats
	for _, h := range habits {
		if h.Archived != archived {
			continue
		}
		cur, best, total, err := s.GetStreak(h.ID)
		if err != nil {
			return nil, err
		}
		done, err := s.IsDoneToday(h.ID)
		if err != nil {
			return nil, err
		}
		result = append(result, models.HabitWithStats{
			Habit:         h,
			CurrentStreak: cur,
			BestStreak:    best,
			TotalDone:     total,
			DoneToday:     done,
		})
	}
	return result, nil
}
