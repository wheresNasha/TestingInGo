// Example 1: Table-driven tests in main — no testing framework.
//
// Run: go run ./examples/01_plain_table
//
// This mirrors how many teams start: a slice of anonymous structs, a range
// loop, and manual want/got comparison. It works for quick scripts but lacks
// subtest isolation, structured failure output, and CI integration.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/cohesity/go-test-patterns/pkg/pricing"
)

func main() {
	tests := []struct {
		name    string
		price   float64
		percent float64
		want    float64
		wantErr error
	}{
		{name: "no discount", price: 100, percent: 0, want: 100},
		{name: "ten percent off", price: 100, percent: 10, want: 90},
		{name: "full discount", price: 50, percent: 100, want: 0},
		{name: "invalid percent", price: 100, percent: 150, wantErr: pricing.ErrInvalidPercent},
		{name: "negative price", price: -10, percent: 10, wantErr: pricing.ErrNegativePrice},
	}

	failed := 0
	for _, tt := range tests {
		got, err := pricing.ApplyDiscount(tt.price, tt.percent)

		if tt.wantErr != nil {
			if err == nil {
				fmt.Printf("FAIL %s: got err=nil, want %v\n", tt.name, tt.wantErr)
				failed++
			} else if !errors.Is(err, tt.wantErr) {
				fmt.Printf("FAIL %s: got %v, want %v\n", tt.name, err, tt.wantErr)
				failed++
			} else {
				fmt.Printf("PASS %s\n", tt.name)
			}
			continue
		}

		if err != nil {
			fmt.Printf("FAIL %s: unexpected error: %v\n", tt.name, err)
			failed++
			continue
		}

		if got != tt.want {
			fmt.Printf("FAIL %s: got %.2f, want %.2f\n", tt.name, got, tt.want)
			failed++
			continue
		}

		fmt.Printf("PASS %s\n", tt.name)
	}

	if failed > 0 {
		fmt.Printf("\n%d test(s) failed\n", failed)
		os.Exit(1)
	}
	fmt.Println("\nall tests passed")
}
