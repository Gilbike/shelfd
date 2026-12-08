package collection

import (
	"strings"
	"time"
	"uuid"

	"github.com/Gilbike/shelfd/internal/core/errs"
)

type Collection struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	UserId    int64     `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (c *Collection) Validate() error {
	errors := errs.NewValidationError()

	name := strings.TrimSpace(c.Name)

	// TODO: test out limits to see if its enought
	if len(name) < 5 {
		errors.AddWithParams("name", errs.CodeMinLen, map[string]any{"min": 5})
	}

	if len(name) > 20 {
		errors.AddWithParams("name", errs.CodeMaxLen, map[string]any{"max": 20})
	}

	return errors.ToError()
}
