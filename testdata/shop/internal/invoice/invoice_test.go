package invoice_test

import (
	"testing"

	"example.org/shop/internal/invoice"
)

func TestTotal(t *testing.T) {
	if got := invoice.Total(); got != 12 {
		t.Fatalf("Total() = %v, want %v", got, 12)
	}
}
