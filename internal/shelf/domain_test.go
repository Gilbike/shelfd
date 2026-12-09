package shelf

import (
	"errors"
	"testing"

	"github.com/Gilbike/shelfd/internal/core/errs"
)

func TestShelfNameValidation(t *testing.T) {
	mock := UserBook{
		UserId:    1,
		BookId:    2,
		ShelfName: "invalid_name",
	}

	err := mock.IsShelfNameValid()

	if !errors.Is(err, errs.ErrInvalidInput) {
		t.Errorf(`ShelfName = %+v, expected invalid input error`, mock.ShelfName)
	}
}
