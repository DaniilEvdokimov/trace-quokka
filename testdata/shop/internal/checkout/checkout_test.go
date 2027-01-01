package checkout_test

import (
	"testing"

	"example.org/shop/internal/checkout"
)

func TestCharge(t *testing.T) {
	if got := checkout.Charge(); got != 12 {
		t.Fatalf("Charge() = %v, want %v", got, 12)
	}
}
