package domain

import (
	"errors"
	"fmt"
)

var ErrPartialHistory = errors.New("history burst cut by timeout before settling")

type PartialBatchError struct {
	Incomplete map[string]bool
}

func (e *PartialBatchError) Error() string {
	if e == nil {
		return ErrPartialHistory.Error()
	}
	return fmt.Sprintf("history batch incomplete for %d symbols", len(e.Incomplete))
}

func (e *PartialBatchError) Unwrap() error {
	return ErrPartialHistory
}
