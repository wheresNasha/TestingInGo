package orders

import (
	"fmt"

	"github.com/spf13/viper"
)

// Config holds order-service settings loaded via viper in BeforeSuite.
type Config struct {
	TaxRate       float64
	FreeShipAbove float64
}

// LoadConfig loads the config from the viper instance & validates ranges
func LoadConfig(v *viper.Viper) (Config, error) {
	v.SetDefault("tax_rate", 0.08)
	v.SetDefault("free_ship_above", 100.0)

	cfg := Config{
		TaxRate:       v.GetFloat64("tax_rate"),
		FreeShipAbove: v.GetFloat64("free_ship_above"),
	}

	if cfg.TaxRate < 0 || cfg.TaxRate > 1 {
		return Config{}, fmt.Errorf("tax_rate must be between 0 and 1, got %.2f", cfg.TaxRate)
	}
	if cfg.FreeShipAbove < 0 {
		return Config{}, fmt.Errorf("free_ship_above must be non-negative")
	}

	return cfg, nil
}
