package domain

import "time"

type Snapshot struct {
	ID        int64
	CreatedAt time.Time
	GCStats
}
