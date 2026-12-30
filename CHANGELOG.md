# Changelog

## Unreleased

## 2.1.0 - 2026-12-30

### Added

- Use `AcquireWhenReady` to wait for room in a full FIFO instead of
  dropping work that a scheduler already dispatched. Callers outside the
  FIFO have no reserved place and do not count against `MaxWaiters`.
  Callers must limit their own work and handle cancellation. `Acquire`
  still rejects a full queue. Zero still disables waiting.

### Changed

- Run CI with this repository's own `scripts/check.sh` and standard tools
  pinned in `tools/go.mod`: `go vet`, race-enabled tests, glippy, govulncheck,
  gosec, gitleaks and apidiff, plus the stress and leak selections, the
  documentation check and a fuzz smoke. The repository no longer depends on
  go-library-tools; `.golib.yaml`, `modules.json`, `packages.json`, the
  Makefiles, the cspell setup, the API text baselines and the `.verification`
  evidence are removed.

## 2.0.3 - 2026-12-15

### Changed

- Move the x/sync and kit4go benchmark references and the x/sync behavior
  comparison into the non-releasable `benchmarks/comparison` module. The
  semaphore module no longer requires `golang.org/x/sync` or
  `github.com/v8fg/kit4go`, so consumers no longer get them in their module
  graph. No import path or API changes.

### Documentation

- Add a cookbook page on bounded `Map` and `Each` with
  `errgroup.SetLimit`, and on when a shared, weighted, queued or observable
  go-semaphore limit fits better.
- Clarify FIFO cancellation precedence, permit non-copyability, shutdown versus
  drain, observation ownership, configuration defaults and typed error contracts.

## 2.0.2 - 2026-10-22

### Changed

- Publish the current source and documentation with a fresh immutable tag.
- Build with Go 1.27.3 to address GO-2026-6809 in `crypto/x509`.
  Consumers should use Go 1.27.3 or newer.

## 2.0.1 - 2026-10-02

### Changed

- Update the benchmark-only kit4go reference to v0.9.1 with accurate current
  labels and license attribution. Its semaphore implementation is unchanged;
  retain the original v0.9.0 attribution in dated measurements.
- Update x/sync reference tests and benchmarks to v0.23.0, including current
  labels and license attribution; retain the dated v0.22.0 measurements.
- The reference now panics when constructed with negative capacity and
  requires Go 1.26. Comparison fixtures use positive capacities; the owned
  module retains its Go 1.27 support floor.

## 2.0.0 - 2026-09-27

### Changed

- Replace synchronous observation callbacks with bounded caller-pulled events,
  preventing telemetry from withholding admitted permits or delaying release.
- Recheck cancellation after the accounting lock is acquired and keep caller
  context methods outside that lock.
- Move the root module and imports to `/v2`; retain the immutable v1 API
  baseline. Replace `Config.Observer` with `Config.EventBuffer`, drain events
  explicitly, and handle reported event loss when migrating.

This entry dates source preparation; publication requires the public tag and
module artifacts.


### Changed

- Adopt the checksum-verified `go-library-tools` v1.4.0 CLI and immutable W14
  reusable workflow, including repository-local specification discovery and
  validation, without changing the semaphore API or runtime behavior.

- Adopt the `go-library-tools` v1.3.0 schema-v2 cohesion contract and local
  `make cohesion` gate without changing semaphore API or runtime behavior.
- Pin reusable CI to the v1.3.0 workflow and enforce cohesion metadata in the
  repository's required CI contract.

- Replace copied repository tooling with the pinned `go-library-tools` v1.0.14
  contract while retaining package-owned policy and verification evidence.

### Documentation

- Clarify root and nested-module release tag formats, keep documentation
  validation portable when ripgrep is unavailable, and fail when its
  unfinished-marker scan cannot run.

- Add canonical v1 installation, stable Go support, lifecycle and ownership,
  project support, and security-reporting guidance.

- Link ecosystem and Resilience family guidance to the immutable v1.4.0
  documentation release.

- Publish the module's family, capabilities, ownership, lifecycle, supported
  environments, package selection, and delivery status, and link the README to
  the immutable v1.3.0 ecosystem index and family guidance.

- Replace archived monorepo links and completed execution artifacts with a
  standalone, human-oriented documentation structure.

## 1.0.0 - 2026-08-25

### Changed

- Exclude intentional nested modules from root local-proxy archives so local,
  bootstrap, CI, and public module checksums describe the same source
  boundary.

- Track the pinned documentation-tool lockfile so clean CI checkouts install
  the exact validated cspell dependency.

- Reconcile standalone dependency checksums against deterministic current
  module archives so CI, local verification, and release consumers resolve
  identical content.

- Harden standalone documentation validation with deterministic spelling and
  link checks, package-specific documentation gates, and repository-local
  contributor guidance.

### Changed

- Publish the module from its standalone `github.com/faustbrian/go-semaphore` identity while preserving its documented API and behavior.

### Documentation

- Link the package README to package-owned documentation.

### Added

- Process-local positive weighted capacity with strict FIFO admission and
  explicitly bounded waiting.
- Context-aware acquisition, fair immediate attempts, typed saturation and
  lifecycle errors, and deterministic cancellation removal.
- Stable owned permits with concurrent duplicate-release protection.
- Idempotent close, queued-waiter rejection, and context-bounded drain.
- Immutable snapshots and bounded observer events outside synchronization.
- Result-, error-, and panic-preserving execution helpers.
- Kubernetes scope, migration, operations, security, API, FAQ, and performance
  guidance.
- Race, fuzz, conservation, lifecycle, benchmark, coverage, mutation, API,
  documentation, and clean-consumer gate definitions.
- Generated concurrent reference histories, deterministic cancellation and
  shutdown races, queue-node and permit-retention checks, and source-owned
  goroutine/timer/finalizer guards.
- Equivalent benchmark dimensions for strict FIFO handoff, cancellation queue
  depth, mixed weights, observer overhead, x/sync v0.22.0, and the actively
  released kit4go v0.9.0 semaphore, with semantic differences disclosed.
