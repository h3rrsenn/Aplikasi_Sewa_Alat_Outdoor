package rental

import (
	"testing"
	"time"
)

func d(s string) time.Time { t, _ := time.Parse("2006-01-02", s); return t }

func TestDaysIsInclusive(t *testing.T) {
	if got := Days(d("2026-12-01"), d("2026-12-01")); got != 1 {
		t.Errorf("same day = %d, want 1", got)
	}
	if got := Days(d("2026-12-01"), d("2026-12-04")); got != 4 {
		t.Errorf("4-day span = %d, want 4", got)
	}
}

func TestTotal(t *testing.T) {
	items := []Item{{GearID: 1, Quantity: 2, UnitPrice: 50000}, {GearID: 2, Quantity: 1, UnitPrice: 25000}}
	if got := Total(d("2026-12-01"), d("2026-12-03"), items); got != 125000*3 {
		t.Errorf("total = %d, want %d", got, 125000*3)
	}
}

func TestTransitions(t *testing.T) {
	ok := [][2]string{
		{StatusPending, StatusApproved}, {StatusPending, StatusRejected}, {StatusPending, StatusCancelled},
		{StatusApproved, StatusPickedUp}, {StatusApproved, StatusCancelled}, {StatusPickedUp, StatusReturned},
	}
	for _, c := range ok {
		if !CanTransition(c[0], c[1]) {
			t.Errorf("%s -> %s should be allowed", c[0], c[1])
		}
	}
	bad := [][2]string{
		{StatusPending, StatusPickedUp}, {StatusReturned, StatusPending}, {StatusCancelled, StatusApproved},
		{StatusPickedUp, StatusCancelled}, {StatusRejected, StatusApproved},
	}
	for _, c := range bad {
		if CanTransition(c[0], c[1]) {
			t.Errorf("%s -> %s should be rejected", c[0], c[1])
		}
	}
}

func TestValidStatus(t *testing.T) {
	if !ValidStatus("pending") || ValidStatus("lost") {
		t.Error("ValidStatus wrong")
	}
}
