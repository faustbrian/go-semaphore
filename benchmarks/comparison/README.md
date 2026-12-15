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

`make check`, `make ci` and the shared CI workflow run every module with
`GOWORK=off`. There this module builds against the semaphore release named in
its `go.mod`, not against the code in the checkout, so it guards the
comparison code and the peers' behavior rather than this change. Run it from
the repository root, where `go.work` makes the semaphore cases use the
checked-out code:

```sh
go test ./benchmarks/comparison/...
go test -run '^$' -bench . -benchmem ./benchmarks/comparison/...
```
