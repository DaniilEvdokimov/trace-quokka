package notify_test

import (
	"testing"

	"example.org/shop/internal/notify"
)

func TestSubject(t *testing.T) {
	if got := notify.Subject(); got != "Receipt" {
		t.Fatalf("Subject() = %v, want %v", got, "Receipt")
	}
}
