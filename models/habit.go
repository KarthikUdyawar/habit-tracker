package models

import "time"

type Habit struct {
	ID          int64
	Name        string
	Description string
	Color       string // hex color e.g. "#4CAF50"
	CreatedAt   time.Time
	Archived    bool
}

type HabitLog struct {
	ID        int64
	HabitID   int64
	Date      string // YYYY-MM-DD
	Completed bool
	Value     float64 // optional numeric value
	Note      string
	CreatedAt time.Time
}

type HabitWithStats struct {
	Habit
	CurrentStreak int
	BestStreak    int
	TotalDone     int
	DoneToday     bool
}
