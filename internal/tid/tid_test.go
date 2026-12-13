package tid

import (
	"sync"
	"testing"
	"time"
)

// Why: these come from the atproto spec's interop tests (atproto-interop-tests,
// syntax/tid_syntax_valid.txt and tid_syntax_invalid.txt), so passing them means
// other atproto implementations accept our TIDs.
var (
	specValid   = []string{"3jzfcijpj2z2a", "7777777777777", "3zzzzzzzzzzzz", "2222222222222"}
	specInvalid = []string{
		"3jzfcijpj2z21", "0000000000000", // not base32
		"3JZFCIJPJ2Z2A",                         // case-sensitive
		"3jzfcijpj2z2aa", "3jzfcijpj2z2", "222", // too long or short
		"3jzf-cij-pj2z-2a",               // old dashes syntax
		"zzzzzzzzzzzzz", "kjzfcijpj2z2a", // high bit set
	}
)

func TestParse(t *testing.T) {
	if _, err := Parse(""); err == nil {
		t.Error(`Parse("") accepted; want invalid`)
	}
	for _, s := range specValid {
		if _, err := Parse(s); err != nil {
			t.Errorf("Parse(%q): %v; want valid", s, err)
		}
	}
	for _, s := range specInvalid {
		if _, err := Parse(s); err == nil {
			t.Errorf("Parse(%q) accepted; want invalid", s)
		}
	}
}

func TestRead(t *testing.T) {
	tests := []struct {
		tid     TID
		time    time.Time
		clockID int
	}{
		{"3jzfcijpj2z2a", time.Date(2023, 6, 30, 15, 3, 1, 887007000, time.UTC), 6},
		{"2222222222222", time.Unix(0, 0).UTC(), 0},
	}
	for _, tt := range tests {
		if got := tt.tid.Time(); !got.Equal(tt.time) || got.Location() != time.UTC {
			t.Errorf("%s.Time() = %v; want %v", tt.tid, got, tt.time)
		}
		if got := tt.tid.clockID(); got != tt.clockID {
			t.Errorf("%s.clockID() = %d; want %d", tt.tid, got, tt.clockID)
		}
	}
}

func TestNewManyGoroutines(t *testing.T) {
	const workers, perWorker = 10, 1000
	made := make([][]TID, workers)
	var wg sync.WaitGroup
	for w := range workers {
		wg.Go(func() {
			for range perWorker {
				made[w] = append(made[w], New())
			}
		})
	}
	wg.Wait()

	seen := make(map[TID]bool)
	for w, tids := range made {
		for i, id := range tids {
			if _, err := Parse(string(id)); err != nil {
				t.Fatalf("New() made %v", err)
			}
			if seen[id] {
				t.Fatalf("New() repeated %s", id)
			}
			seen[id] = true
			if i > 0 && id <= tids[i-1] {
				t.Fatalf("goroutine %d: %s came after %s; want increasing", w, id, tids[i-1])
			}
		}
	}
}

func TestNewTimeIsNow(t *testing.T) {
	got := New().Time()
	if d := time.Since(got); d < -time.Second || d > time.Second {
		t.Errorf("New().Time() = %v; want within a second of now", got)
	}
}

func TestNewClockStallsOrGoesBack(t *testing.T) {
	now := time.Now().UnixMicro()
	a := next(now)
	b := next(now)
	c := next(now - 1_000_000)
	if !(a < b && b < c) {
		t.Errorf("made %s, %s, %s; want increasing", a, b, c)
	}
	if got := c.Time().Sub(a.Time()); got != 2*time.Microsecond {
		t.Errorf("last TID is %v after the first; want 2µs", got)
	}
}
