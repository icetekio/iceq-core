package header

import "github.com/google/uuid"

// NewTaskRunUUID generates new UUID
func NewTaskRunUUID() string {
	return uuid.NewString()
}
