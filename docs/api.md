# API reference

[Documentation map](index.md) · [Repository README](../README.md)
[Next: Operations and security](operations.md)

The canonical API reference is generated from exported Go documentation:

```sh
go doc -all github.com/faustbrian/go-semaphore/v2
```

The primary entry points are:

- `New(Config)`: validated construction;
- `Acquire(context.Context, int64)`: FIFO context-aware admission;
- `AcquireWhenReady(context.Context, int64)`: wait for room in an enabled FIFO;
- `TryAcquire(int64)`: immediate fair admission attempt;
- `Permit.Release`: concurrent exactly-once release;
- `Execute` and `Semaphore.Run`: release-preserving execution;
- `Close` and `Wait`: admission shutdown and acquired-weight drain;
- `Snapshot`: immutable local state;
- `EventBuffer` and `DrainEvents`: bounded pull-based transition observation
  without caller callbacks.

Every error category supports `errors.Is`; structured details support
`errors.As`. See package documentation for error precedence and cancellation
linearization.
