package pricing

// Divide returns a / b. It panics when b is zero — used in panic-demo examples
// to show bugs that originate in production code, not in test harness code.
func Divide(a, b int) int {
	if b == 0 {
		panic("divide by zero")
	}
	return a / b
}
