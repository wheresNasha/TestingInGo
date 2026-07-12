// Example 6: BDD-style specs with Ginkgo + Gomega.
// Tests use orders.NewService(suiteConfig) in BeforeEach — service never touches viper.
// This is a good pattern for production code.
//
// Run:  go test ./pkg/orders/ -v
// Or:   ginkgo -v ./pkg/orders/
package orders_test

import (
	"github.com/cohesity/go-test-patterns/pkg/orders"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/viper"
	// ginkgo.Describe(...) and gomega.Expect(...) everywhere would be noisy.
	// Dot imports are officially recommended in Ginkgo docs for test files only.
	// So we use . imports for Ginkgo and Gomega in this file.
)

// we use 2 different Describe blocks to test the Service and Config functions.
// The Separation of Concerns is followed here splitting service_orders.go from config.go
// Mixing them would force shared BeforeEach that doesn't fit both.

// var _ = Describe(...) — auto-registers at package init (before TestOrders runs).
// Ginkgo calls the Describe callback once to build the tree; It bodies are stored
// but do not execute until RunSpecs. Use _ because the return value is unused.
// BeforeSuite (in orders_suite_test.go) runs after registration, before any It.
// Each It runs at test time: BeforeEach → It body → AfterEach.

// testsService.Total(): tests the Total function of the Service struct
var _ = Describe("Order Service", func() { //feature
	// var _ = FDescribe("Order Service", func() { // focused run only this feature : skip others
	var svc *orders.Service

	// runs before each It block
	BeforeEach(func() {
		// Fresh service per spec — no shared mutable state between examples.
		svc = orders.NewService(suiteConfig)
	})

	// runs after each It block
	AfterEach(func() {
		// Hook for cleanup: DB connections, temp files, test containers, etc.
		svc = nil
	})

	Describe("Total", func() { // method
		Context("when subtotal is below free-shipping threshold", func() { // scenario 1
			It("adds tax and standard shipping", func() { // specific behavior = 1 test case
				total, err := svc.Total(50)
				Expect(err).NotTo(HaveOccurred())
				// 50 + 4 tax (8%) + 10 shipping = 64
				Expect(total).To(BeNumerically("~", 64, 0.01))
			})
		})

		Context("when subtotal qualifies for free shipping", func() { // scenario 2
			It("waives shipping", func() { // specific behavior = 1 test case
				total, err := svc.Total(150)
				Expect(err).NotTo(HaveOccurred())
				// 150 + 12 tax = 162
				Expect(total).To(BeNumerically("~", 162, 0.01))
			})

			When("subtotal is exactly at the threshold", func() { // scenario 3
				It("still qualifies for free shipping", func() { // specific behavior = 1 test case
					total, err := svc.Total(100)
					Expect(err).NotTo(HaveOccurred())
					Expect(total).To(BeNumerically("~", 108, 0.01))
				})
			})
		})

		Context("with invalid input", func() { // scenario 4
			It("returns an error for negative subtotal", func() { // specific behavior = 1 test case
				_, err := svc.Total(-1)
				Expect(err).To(HaveOccurred())
				Expect(err.Error()).To(ContainSubstring("non-negative"))
			})
		})
	})
})

// testsConfig.LoadConfig(): tests the LoadConfig function of the Config struct
// No Service needed — passes a fresh viper.New() with no file.
// This is a good pattern for production code.

// var _ = Describe("Config loading", func() {
var _ = Describe("Config loading", func() { // Pending test
	It("loads defaults from viper when no file is present", func() { // specific behavior = 1 test case
		cfg, err := orders.LoadConfig(viper.New())
		Expect(err).NotTo(HaveOccurred())
		Expect(cfg.TaxRate).To(Equal(0.08))        // default tax rate
		Expect(cfg.FreeShipAbove).To(Equal(100.0)) // default free shipping threshold
	})
})
