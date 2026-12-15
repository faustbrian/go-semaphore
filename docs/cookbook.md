# Cookbook: bounded fan-out

[Documentation map](index.md) · [Repository README](../README.md)
[Next: FAQ](faq.md)

Most bounded `Map` and `Each` loops inside one request do not need this
package. `errgroup.SetLimit` from `golang.org/x/sync/errgroup` caps how many
goroutines one group runs at a time, cancels the rest on the first error, and
needs no shared state. Reach for go-semaphore when the limit must be shared,
weighted, queued with a bound, or observed.

## Bounded Map with errgroup

Write each result into its own index, so no lock is needed and the output
keeps the input order.

```go
func Map[T, R any](ctx context.Context, limit int, items []T,
	transform func(context.Context, T) (R, error)) ([]R, error) {
	group, ctx := errgroup.WithContext(ctx)
	group.SetLimit(limit)
	results := make([]R, len(items))
	for index, item := range items {
		group.Go(func() error {
			result, err := transform(ctx, item)
			if err != nil {
				return err
			}
			results[index] = result
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return nil, err
	}
	return results, nil
}
```

`Each` is the same loop without the results slice. Points to keep in mind:

- `Go` blocks the calling goroutine while the group is at its limit, and it
  does not watch the context. After the first error, the loop still calls
  `Go` for the remaining items; return early from the callback with
  `ctx.Err()` if starting them is expensive.
- The first non-nil error cancels the group's context and is the one `Wait`
  returns. Callbacks must honor `ctx` for that cancellation to stop work.
- A panic in a callback is not returned by `Wait`; it crashes the program as
  in any goroutine. Recover inside the callback if a panic must become an
  error.
- Call `SetLimit` before the first `Go`. Changing the limit while goroutines
  are active panics.
- `TryGo` starts the goroutine only if a slot is free and reports whether it
  did, for callers that would rather skip or shed work than block.

## When to use go-semaphore instead

| Need | errgroup.SetLimit | go-semaphore |
| --- | --- | --- |
| Limit one loop in one request | Yes | Works, but more setup |
| One limit shared by many requests or goroutines | No, the limit is per group | Yes, share one `*Semaphore` |
| Operations of different cost | No, every goroutine counts as one | Yes, weighted `Acquire` |
| Waiting that honors context cancellation | No, `Go` blocks without a context | Yes, `Acquire(ctx, weight)` |
| A bounded queue that rejects overflow | No | Yes, `MaxWaiters` and `QueueFullError` |
| FIFO fairness for large requests | No ordering guarantee | Yes, a large head is never bypassed |
| Stop admission and drain on shutdown | No | Yes, `Close` and `Wait` |
| Inspect current load | No | Yes, `Snapshot` and `DrainEvents` |

The two compose. Keep errgroup for the fan-out and its error handling, and run
each callback through a process-wide semaphore that protects a shared
dependency:

```go
group, ctx := errgroup.WithContext(ctx)
group.SetLimit(8) // this request's own fan-out
for _, order := range orders {
	group.Go(func() error {
		// database is a *semaphore.Semaphore shared by every request.
		return database.Run(ctx, 1, func(ctx context.Context) error {
			return store(ctx, order)
		})
	})
}
return group.Wait()
```

Here the per-request limit bounds goroutines, while the shared semaphore
bounds concurrent work against the dependency across all requests. A waiter
whose context is canceled leaves the semaphore queue without consuming
capacity; see [Design and semantics](design.md).
