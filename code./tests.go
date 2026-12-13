package domain_test

import (
	"errors"
	"flagship/domain"
	"testing"
	"time"
)

func TestNewLoyaltyAccount(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name          string
		id            string
		userID        string
		initialPoints int64
		now           time.Time
		wantErr       error
	}{
		{
			name:          "valid",
			id:            "acc-1",
			userID:        "user-1",
			initialPoints: 100,
			now:           now,
			wantErr:       nil,
		},
		{
			name:          "empty id",
			id:            "",
			userID:        "user-1",
			initialPoints: 100,
			now:           now,
			wantErr:       domain.ErrInvalid,
		},
		{
			name:          "negative points",
			id:            "acc-1",
			userID:        "user-1",
			initialPoints: -1,
			now:           now,
			wantErr:       domain.ErrInvalid,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			acc, err := domain.NewLoyaltyAccount(tc.id, tc.userID, tc.initialPoints, tc.now)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got err = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr == nil && acc.Points() != tc.initialPoints {
				t.Errorf("got points = %d, want %d", acc.Points(), tc.initialPoints)
			}
		})
	}
}

func TestLoyaltyAccount_Transitions(t *testing.T) {
	t0 := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	t1 := t0.Add(time.Minute)

	acc, err := domain.NewLoyaltyAccount("acc-1", "user-1", 100, t0)
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	if err := acc.Accrue(50, t1); err != nil || acc.Points() != 150 {
		t.Fatalf("accrue failed: points=%d, err=%v", acc.Points(), err)
	}
	if err := acc.Spend(30, t1); err != nil || acc.Points() != 120 {
		t.Fatalf("spend failed: points=%d, err=%v", acc.Points(), err)
	}
	if err := acc.Freeze(t1); err != nil {
		t.Fatalf("freeze failed: %v", err)
	}
	if err := acc.Accrue(50, t1); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("got err = %v, want ErrConflict", err)
	}
}
