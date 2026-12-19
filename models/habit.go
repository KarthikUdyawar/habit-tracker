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

type HabitWithStats struct {
	Habit
	CurrentStreak int
	BestStreak    int
	TotalDone     int
	DoneToday     bool
}
