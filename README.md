# go-test-patterns

Hands-on examples of Go testing patterns — from plain `main()` loops through table-driven `testing`, testify, coverage, race detection, and Ginkgo BDD.

## Folder structure

```
go-test-patterns/
├── config/
│   └── orders.yaml              # Runtime config for orders example (tax, free-ship threshold)
├── examples/
│   ├── 01_plain_table/main.go   # Example 1: table-driven tests without testing package
│   └── 02_plain_panic/main.go   # Example 2: panic stops the loop (no framework recovery)
├── pkg/
│   ├── pricing/                 # Examples 3–5: stdlib, testify, advanced
│   │   ├── discount.go          # ApplyDiscount + sentinel errors + DiscountCache
│   │   ├── divide.go            # Divide() — panics on zero (panic demos)
│   │   ├── discount_test.go     # Example 3: table-driven subtests (testing.T)
│   │   ├── discount_testify_test.go  # Example 4: testify require/assert
│   │   └── discount_advanced_test.go # Example 5: parallel, coverage, race demos
│   └── orders/                  # Example 6: Ginkgo + Gomega + Viper
│       ├── config.go            # Config struct + LoadConfig (no viper wiring)
│       ├── config_viper.go      # NewViperConfig() — file paths, env prefix
│       ├── service_orders.go    # Service.Total() business logic
│       ├── orders_suite_test.go # Ginkgo entry: TestOrders → RunSpecs, BeforeSuite
│       └── orders_test.go       # Describe / Context / It specs
├── go.mod
└── README.md
```

**Separation of concerns (`pkg/orders`):** config loading, viper wiring, and service logic live in separate files — similar to Cohesity bgops patterns (wire viper in suite `BeforeSuite`, inject `Config` into the service).

---

## Quick start

```bash
go test ./...          # all packages (opt-in demos are skipped by default)
go test ./pkg/pricing/ -v
go test ./pkg/orders/ -v
```

---

## Example 1 — Plain table-driven (`main`, no framework)

Tests run as a `for` loop inside `main`. No `testing` package, no CI integration.

```bash
go run ./examples/01_plain_table
# or
go run ./examples/01_plain_table/main.go
```

Expected (all pass):

```
PASS no discount
PASS ten percent off
PASS full discount
PASS invalid percent
PASS negative price

all tests passed
```

Uses sentinel errors (`ErrInvalidPercent`, `ErrNegativePrice`) with `errors.Is`.

---

## Example 2 — Panic in `main` (crash demo)

Same table idea, but `Divide(10, 0)` panics. The loop dies — later cases never run.

```bash
go run ./examples/02_plain_panic
```

Expected:

```
PASS normal division
panic: divide by zero
...
exit status 2
```

Compare with `pkg/pricing` panic demo (`DEMO_PANIC=1`) — `t.Run` labels the failing subtest before the stack trace, but **sibling subtests still do not run after a panic** (only `t.Fatal` / returned errors let siblings continue).

---

## Examples 3–5 — `pkg/pricing` (stdlib + testify + advanced)

### Run all pricing tests

```bash
go test ./pkg/pricing/ -v
```

Without `-v`, Go only prints the package summary (`ok` / `FAIL`). Use `-v` for per-subtest `PASS` / `FAIL` / `SKIP`.

### Example 3 — Table-driven subtests (`discount_test.go`)

```bash
# All subtests of TestApplyDiscount only (not Testify, Parallel, or panic demo)
go test ./pkg/pricing/ -run '^TestApplyDiscount$' -v

# Single subtest
go test ./pkg/pricing/ -run '^TestApplyDiscount$/ten_percent$' -v
```

**Why `^` and `$`?** `-run` is a regex substring match. `TestApplyDiscount` also matches `TestApplyDiscountParallel`, `TestApplyDiscountTestify`, etc. Anchoring avoids that.

**Skip a subtest from the CLI** (Go 1.20+):

```bash
go test ./pkg/pricing/ -run '^TestApplyDiscount$' -skip '/invalid_percent$' -v
```

| Mechanism | On failure | Verbose output |
|-----------|------------|----------------|
| `t.Skip()` in table (`skip: true`) | Subtest starts, then skips | `=== RUN` + `--- SKIP` |
| `-skip` flag | Subtest never selected | No line at all (silently omitted) |

### Opt-in panic demo

```bash
DEMO_PANIC=1 go test ./pkg/pricing/ -run '^TestDividePanicStopsSiblings$' -v
```

Without `DEMO_PANIC=1`, the test is skipped so normal `go test ./...` stays green.

### Example 4 — Testify (`discount_testify_test.go`)

```bash
go test ./pkg/pricing/ -run '^TestApplyDiscountTestify$' -v
```

| | `assert.*` | `require.*` |
|---|------------|-------------|
| On failure | Marks failed, **keeps going** in same subtest | **Stops subtest** (`t.FailNow`) |
| Like stdlib | `t.Error` | `t.Fatal` |

`require.ErrorIs(t, err, tt.wantErr)` stops **that subtest only** — sibling subtests in the table still run.

Use `assert.InDelta` for floats, not `assert.Equal`.

### Example 5 — Parallel, coverage, race (`discount_advanced_test.go`)

**Parallel subtests** (`t.Parallel()`):

```bash
go test ./pkg/pricing/ -run TestApplyDiscountParallel -v
```

You will see `RUN` → `PAUSE` → `CONT` per subtest — goroutines run concurrently. Useful for slow I/O tests; not needed for fast pure functions like `ApplyDiscount`.

**Coverage:**

```bash
go test ./pkg/pricing/ -cover -coverprofile=coverage.out
go tool cover -html=coverage.out    # opens HTML report in browser
```

Coverage = % of production statements executed during tests. It measures **exercise**, not correctness.

- Green = hit; red = never run (e.g. `UnsafeSet` until race demo runs)
- 100% ≠ bug-free
- Duplicate tests hitting the same lines do not increase %
- Removing the only test for a code path lowers % (e.g. ~87.5% if `negative price` is the sole cover of that branch)

**Race detector:**

```bash
# Recommended — detailed DATA RACE report, clean FAIL
DEMO_RACE=1 go test ./pkg/pricing/ -race -run TestDiscountCacheRace -v

# Without -race — may still crash on concurrent map writes, messy stack trace
DEMO_RACE=1 go test ./pkg/pricing/ -run TestDiscountCacheRace -v
```

`-race` gives exact goroutines, file/line pairs, and where goroutines were created. Use in CI — most races do not panic like concurrent map writes.

Safe cache test (passes with or without `-race`):

```bash
go test ./pkg/pricing/ -race -run TestDiscountCacheSafe -v
```

---

## Example 6 — Ginkgo BDD (`pkg/orders`)

```bash
go test ./pkg/orders/ -v
# or
ginkgo -v ./pkg/orders/
```

### Execution flow

1. `go test` builds a test binary from `*_test.go`
2. Generated `main()` → `testing.M.Run()`
3. `TestOrders(t)` in `orders_suite_test.go` — only `func TestXxx` Go finds
4. `RunSpecs(t, "Orders Suite")` — Ginkgo takes over
5. **Init (already done):** `var _ = Describe(...)` registers the spec tree. Ginkgo calls each `Describe` callback once to build the tree; `It` bodies are stored but **not executed** yet
6. `BeforeSuite` — `NewViperConfig()` → `LoadConfig()` → `suiteConfig`
7. Each `It` — `BeforeEach` → spec body → `AfterEach`
8. `•••••` + `SUCCESS!` → `PASS`

```
go test → TestOrders() → RunSpecs() → BeforeSuite → It×N → PASS
```

`TestOrders` bridges stdlib `go test` and Ginkgo. No `main.go` in this package.

### Ginkgo decorators

| Decorator | Effect |
|-----------|--------|
| `Describe` / `It` | Normal — runs |
| `XDescribe` / `XIt` | **Pending** — listed, body **never runs** |
| `FDescribe` / `FIt` | **Focus** — run only focused specs, skip others |

Run only one `Describe` without re-running others: use `FDescribe` temporarily, or `Describe` +:

```bash
go test ./pkg/orders/ -v -ginkgo.focus="Config loading"
```

Pending specs (`XDescribe`) cannot be executed without removing the `X` — pending means skip by design.

### What is tested (5 specs when all enabled)

- **Order Service / Total** — tax, shipping, free-ship threshold, negative input
- **Config loading** — `LoadConfig` defaults (`tax_rate: 0.08`, `free_ship_above: 100`)

Config file: `config/orders.yaml`. Env override prefix: `ORDERS_` (e.g. `ORDERS_TAX_RATE`).

---

## Pattern summary

| # | Location | Pattern |
|---|----------|---------|
| 1 | `examples/01_plain_table` | Table in `main`, manual PASS/FAIL |
| 2 | `examples/02_plain_panic` | Panic aborts entire program |
| 3 | `pkg/pricing/discount_test.go` | `testing.T` + `t.Run` subtests + sentinel errors |
| 4 | `pkg/pricing/discount_testify_test.go` | testify `require` / `assert` |
| 5 | `pkg/pricing/discount_advanced_test.go` | `t.Parallel`, `-cover`, `-race` |
| 6 | `pkg/orders/` | Ginkgo/Gomega BDD + Viper config |

---

## Dependencies

- [testify](https://github.com/stretchr/testify) — assertions
- [Ginkgo v2](https://onsi.github.io/ginkgo/) + [Gomega](https://onsi.github.io/gomega/) — BDD specs
- [Viper](https://github.com/spf13/viper) — configuration

## Youtube References

- [Go testing using Table Driven test](https://youtu.be/IqY15Py2N9g?si=vG2jRdx__tLTm7Kd)
- [BDD Ginkgo + Gomega Testing ](https://youtu.be/Z2x7YrDWrA0?si=oi80gpV27xkvLSaG)
- [Artcile on Testing in Go](https://medium.com/@rosgluk/go-unit-testing-structure-best-practices-fa73fd4dc2b6)


