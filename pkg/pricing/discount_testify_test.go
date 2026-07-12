// Example 4: Same tests with testify assertions.
//
// Run: go test ./pkg/pricing/ -run TestApplyDiscountTestify -v
package pricing

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplyDiscountTestify(t *testing.T) {
	tests := []struct {
		name    string
		price   float64
		percent float64
		want    float64
		wantErr error
	}{
		{name: "no discount", price: 100, percent: 0, want: 100},
		{name: "ten percent", price: 100, percent: 10, want: 90},
		// {name: "invalid percent", price: 100, percent: 150, wantErr: ErrNegativePrice}, // to show require fatal
		{name: "invalid percent", price: 100, percent: 150, wantErr: ErrInvalidPercent},

		// negative price still runs even if invalid percent is failed
		{name: "negative price", price: -10, percent: 10, wantErr: ErrNegativePrice},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ApplyDiscount(tt.price, tt.percent)

			if tt.wantErr != nil {
				// require : stops the subtest immediately on failure — like t.Fatal
				// require.ErrorIs is t.FailNow for that subtest only. It does not kill the whole test.
				require.ErrorIs(t, err, tt.wantErr)
				return // next lines for the failed subtest are not executed
				// require doesn't stop sibling subtests from running.
			}

			require.NoError(t, err) // same for happy path
			// assert continues and collects failures — useful for multiple checks

			// assert.Equal(t, 90, got)           // ints, strings, structs
			assert.InDelta(t, tt.want, got, 0.001) // float compare
		})
	}
}
