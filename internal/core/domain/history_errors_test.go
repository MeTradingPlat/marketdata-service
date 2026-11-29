package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestPartialBatchError(t *testing.T) {
	err := &PartialBatchError{Incomplete: map[string]bool{"AAPL": true, "MSFT": true}}

	if !errors.Is(err, ErrPartialHistory) {
		t.Fatal("expected errors.Is(err, ErrPartialHistory) to be true")
	}

	var target *PartialBatchError
	if !errors.As(err, &target) {
		t.Fatal("expected errors.As to extract *PartialBatchError")
	}
	if len(target.Incomplete) != 2 || !target.Incomplete["AAPL"] || !target.Incomplete["MSFT"] {
		t.Fatalf("Incomplete = %v, want AAPL and MSFT", target.Incomplete)
	}
	if !strings.Contains(err.Error(), "2") {
		t.Fatalf("Error() = %q, expected count 2", err.Error())
	}
	if !errors.Is(err.Unwrap(), ErrPartialHistory) {
		t.Fatal("Unwrap() should return ErrPartialHistory")
	}

	var nilErr *PartialBatchError
	if nilErr.Error() == "" {
		t.Fatal("nil PartialBatchError.Error() should not be empty")
	}
}
