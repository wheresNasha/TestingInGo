// Example 3: Standard library testing with subtests.
//
// Run all:  go test ./pkg/pricing/...
// Run one:  go test ./pkg/pricing/ -run TestApplyDiscount/ten_percent
// Verbose:  go test ./pkg/pricing/ -v
package pricing

import (
	"errors"
	"os"
	"testing"
)

func TestApplyDiscount(t *testing.T) {
	tests := []struct {
		name    string
		price   float64
		percent float64
		want    float64
		wantErr error
		skip    bool // shows how to skip a test
	}{
		{name: "no discount", price: 100, percent: 0, want: 100},
		{name: "ten percent", price: 100, percent: 10, want: 90},
		{name: "full discount", price: 50, percent: 100, want: 0},
		{name: "invalid percent", price: 100, percent: 150, wantErr: ErrInvalidPercent},
		{name: "negative price", price: -10, percent: 10, wantErr: ErrNegativePrice},
		{name: "skipped example", price: 100, percent: 5, want: 95, skip: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skip {
				t.Skip("demonstrating t.Skip — remove skip flag to run")
				// how to skip one row in a table without skipping the whole test.
			}

			got, err := ApplyDiscount(tt.price, tt.percent)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected %v, got nil", tt.wantErr)
				}
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("got error %v, want %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.want {
				t.Fatalf("got %.2f, want %.2f", got, tt.want)
			}
		})
	}
}

// TestDividePanicStopsSiblings mirrors examples/02_plain_panic: divide-by-zero
// panics inside production code (Divide), not in the test harness.
//
// The third subtest exists in the test (like "another case never runs" in main)
// but never executes — panic still aborts the parent test after the failing subtest.
// t.Run only adds a clear FAIL label before the stack trace; it does not resume siblings.
//
// Compare with TestApplyDiscount above — assertion failures (t.Fatalf) let siblings finish.
//
// In production there is no "fatal flag" in the table and no DEMO_FATAL env var.
// When got != want (or errors.Is fails), the test body calls t.Fatalf — that is
// normal assertion failure. Other subtests in the same table still run; only panic
// stops them. Select subtests with -run, e.g.:
//
//	go test ./pkg/pricing/ -run 'TestApplyDiscount/invalid_percent' -v
//
// Run panic demo: DEMO_PANIC=1 go test ./pkg/pricing/ -run '^TestDividePanicStopsSiblings$' -v

// Note: This is our guard in the test file — not built into Go. os.Getenv + t.Skip is a
// common pattern for opt-in dangerous demos.
// Production tests don't need this; they avoid panics entirely.
func TestDividePanicStopsSiblings(t *testing.T) {
	if os.Getenv("DEMO_PANIC") != "1" {
		t.Skip("set DEMO_PANIC=1 to demo logic-level panic in subtests")
		// skips all test , returns immediately without running any code.
	}
	t.Run("normal division", func(t *testing.T) {
		if got := Divide(10, 2); got != 5 {
			t.Fatalf("got %d, want 5", got)
		}
	})

	t.Run("divide by zero panics", func(t *testing.T) {
		_ = Divide(10, 0) // panic originates in Divide — same as examples/02_plain_panic
	})

	t.Run("another case never runs", func(t *testing.T) {
		if got := Divide(8, 4); got != 2 {
			t.Fatalf("got %d, want 2", got)
		}
	})
}
