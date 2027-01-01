package money_test

import (
	"testing"

	"example.org/shop/internal/money"
)

func TestRound(t *testing.T) {
	if got := money.Round(120); got != 12 {
		t.Fatalf("Round(120) = %v, want %v", got, 12)
	}
}
