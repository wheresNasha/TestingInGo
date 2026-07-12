// Production code: Order service calculates total order amount including tax and shipping.
// Service, NewService, Total() — no viper import here
package orders

import "fmt"

// Service calculates order totals using runtime config.
type Service struct {
	cfg Config
}

func NewService(cfg Config) *Service {
	return &Service{cfg: cfg}
}

// Total calculates the total order amount including tax and shipping.
// subtotal + tax + shipping (shipping $10, waived if subtotal >= FreeShipAbove)
// examples
// $50 → tax $4 + ship $10 = $64
// $100 → tax $8 + ship $0 = $108 (shipping at the boundary is not charges)
// $150 → tax $12 + ship $0 = $162
func (s *Service) Total(subtotal float64) (float64, error) {
	if subtotal < 0 {
		return 0, fmt.Errorf("subtotal must be non-negative")
	}

	tax := subtotal * s.cfg.TaxRate // 50*0.08 = 4
	shipping := 10.0
	if subtotal >= s.cfg.FreeShipAbove { // 50 >= 100 = false
		shipping = 0
	}

	return subtotal + tax + shipping, nil // 50 + 4 + 10 = 64
}
