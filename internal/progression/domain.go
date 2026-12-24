package progression

import (
	"slices"
	"time"

	"github.com/Gilbike/shelfd/internal/core/errs"
)

var validProgressionTrackers = []string{"pages", "chapters"}

type UserBookProgression struct {
	UserId     int64     `json:"user_id"`
	BookId     int64     `json:"book_id"`
	TrackedBy  string    `json:"tracked_by"`
	Current    int       `json:"current"`
	TrackCount int       `json:"track_count"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// TODO: improve error message
func (ubp *UserBookProgression) IsTrackingMethodValid() error {
	if slices.Contains(validProgressionTrackers, ubp.TrackedBy) {
		return nil
	}
	return errs.ErrInvalidInput
}
