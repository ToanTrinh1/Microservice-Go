package shared

import "time"

// Entity is the base interface for all entities
type Entity interface {
	ID() interface{}
}

// Timestamps provides common timestamp fields
type Timestamps struct {
	createdAt time.Time
	updatedAt time.Time
}

// NewTimestamps creates new timestamps with current time
func NewTimestamps() Timestamps {
	now := time.Now().UTC()
	return Timestamps{
		createdAt: now,
		updatedAt: now,
	}
}

// ReconstituteTimestamps creates timestamps from persisted data (no validation)
func ReconstituteTimestamps(createdAt, updatedAt time.Time) Timestamps {
	return Timestamps{
		createdAt: createdAt,
		updatedAt: updatedAt,
	}
}

func (t Timestamps) CreatedAt() time.Time { return t.createdAt }
func (t Timestamps) UpdatedAt() time.Time { return t.updatedAt }

// Touch updates the UpdatedAt timestamp
func (t *Timestamps) Touch() {
	t.updatedAt = time.Now().UTC()
}
