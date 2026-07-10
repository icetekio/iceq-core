package errors

import (
	"fmt"
	"time"
)

type ConcurrencyLimitError struct {
	message string
}

func (e *ConcurrencyLimitError) Error() string {
	return e.message
}

func (e *ConcurrencyLimitError) Wait() {
	time.Sleep(1 * time.Second)
}

func NewConcurrencyLimit(limit int) *ConcurrencyLimitError {
	return &ConcurrencyLimitError{
		message: fmt.Sprintf("Concurrency limit reached, limit: %d", limit),
	}
}
