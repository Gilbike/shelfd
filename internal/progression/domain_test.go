package progression

import (
	"errors"
	"testing"

	"github.com/Gilbike/shelfd/internal/core/errs"
)

func TestTrackMethodValidation(t *testing.T) {
	mock := UserBookProgression{
		UserId:    1,
		BookId:    2,
		TrackedBy: "invalid_name",
	}

	err := mock.IsTrackingMethodValid()

	if !errors.Is(err, errs.ErrInvalidInput) {
		t.Errorf(`TrackedBy = %+v, expected invalid input error`, mock.TrackedBy)
	}
}
