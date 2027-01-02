// Package shelf counts the loans of a shelf.
package shelf

import (
	"example.com/shelf/internal/audit"
	"example.com/shelf/internal/store"
)

// Count counts the loans of a store.
func Count(s *store.Store) int {
	audit.Note("count")
	return len(s.Loans)
}
