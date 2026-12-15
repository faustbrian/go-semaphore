# Third-party licenses

The semaphore module uses only the Go standard library and has no module
requirements. The non-releasable `benchmarks/comparison` module uses:

- `golang.org/x/sync` v0.23.0 - BSD-3-Clause License;
- `github.com/v8fg/kit4go` v0.9.1 - MIT License.

The module graph and checksums in `go.mod` and `go.sum` are authoritative for
exact versions and transitive module requirements. Release gates regenerate
the compiled dependency license inventory and software bill of materials.
