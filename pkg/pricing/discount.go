package pricing

import (
	"errors"
	"fmt"
	"sync"
)

var (
	// ErrNegativePrice is returned when price is less than zero.
	ErrNegativePrice = errors.New("price must be non-negative")
	// ErrInvalidPercent is returned when percent is outside [0, 100].
	ErrInvalidPercent = errors.New("percent must be between 0 and 100")
)

// ApplyDiscount returns price after applying a percentage discount.
// percent must be in [0, 100]. Used across all testing examples in this repo.
func ApplyDiscount(price, percent float64) (float64, error) {
	if price < 0 {
		return 0, fmt.Errorf("price must be non-negative, got %v: %w", price, ErrNegativePrice)
	}
	if percent < 0 || percent > 100 {
		return 0, fmt.Errorf("percent must be between 0 and 100, got %v: %w", percent, ErrInvalidPercent)
	}
	return price * (1 - percent/100), nil
	// price = 100, percent = 10
	// 10% of 100 is = 10 /100 * 100 = 10
	// discount of price = discount/100 * price = 10 /100 * 100 = 10
	// price - discount = 100 - 10 = 90
	// return 90

	// whole formula is price - (discountpercentage/100 * price) = price * (1 - discountpercentage/100)
}

// DiscountCache stores computed discounts. Not thread-safe by design — used to
// demonstrate race detector failures in advanced tests.
type DiscountCache struct {
	mu    sync.Mutex
	store map[string]float64
}

func NewDiscountCache() *DiscountCache {
	var dc *DiscountCache
	dc = &DiscountCache{store: make(map[string]float64)}
	return dc
}

func (c *DiscountCache) Set(key string, value float64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store[key] = value
}

func (c *DiscountCache) Get(key string) (float64, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.store[key]
	return v, ok
}

// UnsafeSet intentionally skips locking — only for race-detector demos.
func (c *DiscountCache) UnsafeSet(key string, value float64) {
	c.store[key] = value
}
