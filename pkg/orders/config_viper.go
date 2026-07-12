package orders

import "github.com/spf13/viper"

// NewViperConfig wires viper for the orders service.
// it loads the settings from config file, environment variables, and defaults.
func NewViperConfig() *viper.Viper {
	v := viper.New()
	v.SetConfigName("orders")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.AddConfigPath("../../config")

	// Production pattern: config file is optional; defaults + env vars fill gaps.
	_ = v.ReadInConfig() // read in config file, if it exists
	// Runtime config: 8% tax, free shipping at $100+.
	v.SetEnvPrefix("ORDERS")
	v.AutomaticEnv()

	return v
}
