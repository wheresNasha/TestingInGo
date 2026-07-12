// Example 5: Coverage, race detector, and parallel subtests.
//
// Coverage:  go test ./pkg/pricing/ -cover -coverprofile=coverage.out
//
//	go tool cover -html=coverage.out
//
// Race:       go test ./pkg/pricing/ -race -run TestDiscountCache -v
// Parallel:   go test ./pkg/pricing/ -run TestApplyDiscountParallel -v
package pricing

import (
	"fmt"
	"os"
	"sync"
	"testing"
)

func TestApplyDiscountParallel(t *testing.T) {
	tests := []struct {
		name    string
		price   float64
		percent float64
		want    float64
	}{
		{name: "parallel case a", price: 200, percent: 25, want: 150},
		{name: "parallel case b", price: 80, percent: 50, want: 40},
		{name: "parallel case c", price: 1000, percent: 10, want: 900},
	}

	for _, tt := range tests {
		tt := tt // capture loop variable for the closure
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel() // safe here: tt is captured, ApplyDiscount is pure
			// parallel test runs in parallel, so we need to capture the loop variable for the closure.
			// without capture, the loop variable will be overwritten by the next iteration.
			got, err := ApplyDiscount(tt.price, tt.percent)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %.2f, want %.2f", got, tt.want)
			}
		})
	}
}

// TestDiscountCacheSafe passes under -race because we use the mutex.
// we dont have multiple test cases here, so we dont need t.Run() for this test.
// Nothing to split into subtests.
func TestDiscountCacheSafe(t *testing.T) {
	cache := NewDiscountCache()
	var wg sync.WaitGroup

	for i := range 50 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("item-%d", i%5)
			cache.Set(key, float64(i))
			cache.Get(key)
		}(i)
	}

	wg.Wait()
}

// TestDiscountCacheRace fails under -race — demonstrates why -race belongs in CI.
// Without -race this test fatals on concurrent map writes, so it is opt-in:
//
//	DEMO_RACE=1 go test ./pkg/pricing/ -race -run TestDiscountCacheRace -v
func TestDiscountCacheRace(t *testing.T) {
	if os.Getenv("DEMO_RACE") != "1" {
		t.Skip("set DEMO_RACE=1 and run with -race to demo race detection")
	}

	cache := NewDiscountCache()
	var wg sync.WaitGroup

	for i := range 50 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("item-%d", i%5)
			cache.UnsafeSet(key, float64(i)) // data race by design
		}(i)
	}

	wg.Wait()
}
