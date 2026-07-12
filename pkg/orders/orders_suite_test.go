package orders_test

// This file initializes the Ginkgo test suite.
// Bridges go test <-> Ginkgo. Without this file, Ginkgo specs won't run.
//
// Execution flow (go test ./pkg/orders/ -v):
//
//  1. go test ./pkg/orders/ -v : Go builds a test binary from *_test.go files for /pkg/orders package
//  2. Entry point — generated main() calls testing.M.Run() : testing.M is the type of the testing package.
//  3. Init time — var _ = Describe(...), var _ = BeforeSuite(func() { ... }), etc. registered specs into Ginkgo's tree.
//     Ginkgo calls each Describe callback once to build the tree —
// 	  - hooks and It blocks are registered, but It bodies do not run.
//     Describe registers at init, not after BeforeSuite. Now the Ginkgo tree is built.
//  4. TestOrders(t) — the only func TestXxx Go finds in this package.
//  5. RunSpecs(t, "Orders Suite") — hands control to Ginkgo. -> had the tree built in step 3, now it runs the specs.
//  6. BeforeSuite runs once — NewViperConfig() → LoadConfig() → suiteConfig.
//  7. Ginkgo runs each It — BeforeEach → spec body → AfterEach.
//  8. Results — ••••• + SUCCESS! 5 Passed → back to TestOrders → PASS.

// Summary : go test → generated main() -> Init time build Ginkgo tree with Describe blocks ->
// -> TestOrders() → RunSpecs() -> BeforeSuite -> It×5 -> PASS back to TestOrders() -> PASS

import (
	"testing"

	"github.com/cohesity/go-test-patterns/pkg/orders"
	. "github.com/onsi/ginkgo/v2" // . is a dot import so you can call functions directly without the package name
	. "github.com/onsi/gomega"    // . dot imports the package into the current namespace
	"github.com/spf13/viper"
)

// suiteState is shared across Ginkgo examples — reset in BeforeEach in tests.
var (
	viperConfig *viper.Viper
	suiteConfig orders.Config
)

func TestOrders(t *testing.T) { // the entry point for Ginkgo
	// ginkgo.RegisterFailHandler(Fail) // if no dot import
	RegisterFailHandler(Fail)   // tell Gomega to use Ginkgo for failure reporting.
	RunSpecs(t, "Orders Suite") // run all Describe blocks in this package
}

// Loads config once (sync.Once) for tests + app bootstrap.
// Mirrors production bootstrap: wire viper in BeforeSuite, then LoadConfig.
var _ = BeforeSuite(func() {
	viperConfig = orders.NewViperConfig()
	var err error
	suiteConfig, err = orders.LoadConfig(viperConfig) // load the config from the viper instance & validates ranges
	Expect(err).NotTo(HaveOccurred())
	Expect(suiteConfig.TaxRate).To(BeNumerically(">", 0))
})
