// Example 2: Plain table-driven tests where one case panics.
//
// Run: go run ./examples/02_plain_panic
//
// A panic in one iteration aborts the entire program. Remaining test cases
// never run and you get a stack trace instead of a clear "which case failed"
// report. Compare with pkg/pricing/discount_test.go — t.Run labels the failing
// subtest, but a logic-level panic still stops later subtests from running.
package main

import (
	"fmt"
	"os"

	"github.com/cohesity/go-test-patterns/pkg/pricing"
)

func main() {
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{name: "normal division", a: 10, b: 2, want: 5},
		{name: "divide by zero panics", a: 10, b: 0, want: 0}, // never reached cleanly
		{name: "another case never runs", a: 8, b: 4, want: 2},
	}

	failed := 0
	for _, tt := range tests {
		got := pricing.Divide(tt.a, tt.b)
		if got != tt.want {
			fmt.Printf("FAIL %s: got %d, want %d\n", tt.name, got, tt.want)
			failed++
			continue
		}
		fmt.Printf("PASS %s\n", tt.name)
	}

	if failed > 0 {
		fmt.Printf("\n%d test(s) failed\n", failed)
		os.Exit(1)
	}
	fmt.Println("all tests passed") // unreachable if panic occurs
}
