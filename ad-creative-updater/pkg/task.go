package pkg

import "time"

type Task struct {
	AdID          string
	OldCreativeID string
	NewCreativeID string
	Status        string
	Attempts      int
	BackupTime    time.Time
}
