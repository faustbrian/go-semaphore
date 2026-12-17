# Semaphore comparison benchmarks

This non-releasable module isolates comparison dependencies from the public
`github.com/faustbrian/go-semaphore/v2` module, so consumers do not inherit
`golang.org/x/sync` or `github.com/v8fg/kit4go` in their module graph.

- `benchmark_test.go` is the full benchmark matrix: the owned semaphore beside
  x/sync, kit4go, a buffered channel and a `sync.Cond` counter. The baselines
  have different fairness, ownership and lifecycle contracts; see
  [docs/performance.md](../../docs/performance.md) before comparing figures.
- `reference_test.go` records where x/sync behaves differently, for zero
  weights and oversized acquires.

`scripts/check.sh`, which CI runs, builds this module through a temporary
`go.work`, so the semaphore cases use the code in the checkout. Run it from
the repository root, where `go.work` does the same:

```sh
go test ./benchmarks/comparison/...
go test -run '^$' -bench . -benchmem ./benchmarks/comparison/...
```
