package base_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"job4j.ru/go-lang-base/internal/base"
)

func Test_Validate(t *testing.T) {
	t.Parallel()

	t.Run("struct as nil pointer", func(t *testing.T) {
		t.Parallel()

		var req *base.ValidateRequest
		rsl := base.Validate(req)

		assert.Equal(t, 1, len(rsl))
	})

	t.Run("all fields is present", func(t *testing.T) {
		t.Parallel()

		req := &base.ValidateRequest{
			UserID:      "1",
			Title:       "title",
			Description: "description",
		}
		rsl := base.Validate(req)

		assert.Equal(t, 0, len(rsl))
	})

	t.Run("all fields is empty", func(t *testing.T) {
		t.Parallel()

		req := &base.ValidateRequest{}
		rsl := base.Validate(req)

		assert.Equal(t, 3, len(rsl))
	})

	t.Run("just one field is present", func(t *testing.T) {
		t.Parallel()

		req := &base.ValidateRequest{
			Title: "title",
		}
		rsl := base.Validate(req)

		assert.Equal(t, 2, len(rsl))
	})
}
