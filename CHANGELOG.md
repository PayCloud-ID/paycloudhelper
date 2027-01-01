# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

## [v1.18.3] - 2027-01-01

Services that have not taken `v1.18.2` yet go straight to this release. The steps listed under
`v1.18.2` for the OpenTelemetry and gRPC update still apply.

### Fixed

- **`phjson`: the first calls of a process are now safe at the same moment** (PA-1237). `GetConfig`
  created the shared settings at the first call without a lock, so two first calls could read a
  half-written value and, at worst, fail with a nil pointer. The settings are now created when the
  package loads. The JSON output and the public API are unchanged. Call `NewConfig` and
  `ConfigureForAuditTrail` only while the service starts. Do not set `ConfigDefault` to nil: it is no
  longer created again at the next call (no PayCloud service does this).

## [v1.18.2] - 2027-01-01

### Security

- **OpenTelemetry Go `1.47.0` → `1.48.0`** (all `go.opentelemetry.io/otel` modules), for
  GHSA-g3pw-h497-xqr9 (credentials could reach application logs through exporter diagnostics),
  GHSA-49pp-h3pg-v763 and GHSA-fjhj-hvgg-j937 (OTLP exporters). No public API change.

### Changed

- The new OTLP exporters require **gRPC `1.83.2` → `1.85.0`**, which services that take this
  release inherit. One new server rule matters: a unary handler now runs only after the client
  half-closes, and a second request message fails the call. (Refusing a request with neither
  `:authority` nor `Host` is not new: gRPC `1.83.2` already does it.)
- Other gRPC changes that come with it:
  - `Stop()` now ends a server while `GracefulStop()` is still waiting for handlers.
  - The default limit on queued control frames is 10,000 (was 100), and client connections are
    closed if reads stay throttled for 10 s.
  - The minimum Go version is 1.26.
  - A truncated message returns `io.ErrUnexpectedEOF`, and broken HTTP/2 frames are handled more
    strictly.
  - Invalid metadata from per-RPC credentials, balancers or resolvers fails the call.
  - The `grpc.lb.pick_first.*` metrics are replaced by `grpc.subchannel.*`.
- **Before a service takes this release:**
  1. With Go 1.26 or later: `go mod tidy`, build, all tests, `govulncheck`.
  2. On develop, make one real call from each of its callers (NestJS, Rust, Go).
  3. Restart it under load: calls finish and the process exits in time.
  4. Traces still arrive, and the last spans arrive after a restart.
  5. In platform-manager, check file upload (the one streaming gRPC method the review found).

## [v1.18.1] - 2026-12-23

### Fixed

- **RabbitMQ `Push` matches publisher confirmations to its own publish.** `Push` used to read the
  next confirmation from one shared channel (buffer 1) without checking delivery tags, so concurrent
  `Push` calls, or an earlier `UnsafePush`/`PushWithTTL` on the same channel, could hand a `Push`
  another message's ack or nack (a false success, a needless retry, or a confirmation timeout). Each
  `Push` now publishes with `PublishWithDeferredConfirmWithContext` and waits on that message's own
  deferred confirmation. The shared `NotifyPublish` listener is removed. Public API, retry count
  (`PushMaxRetries`) and total timeout (`PushTimeout`) are unchanged; a channel closed while waiting
  now counts as a nack and is retried, as before.
- Removing that listener, which nothing read after an `UnsafePush`, also removes a possible stall of
  up to 5s in the AMQP frame reader on later confirmations.

### Docs

- README: new **When govulncheck fails CI** runbook (blocking since `v1.18.0`: raise the module floor,
  or temporarily restore `|| true` with the advisory ID and a tracking note). AGENTS.md points to it.
- Corrected stale facts: CI is manual-only (`workflow_dispatch`), latest tag is `v1.18.0`, README
  header version/date, and the consumer count (14 Go services).

## [v1.18.0] - 2026-12-23

### Changed

- **Minimum Go is now 1.26.0** (`toolchain go1.26.12`); consumers requiring `v1.18.0+` must
  declare `go >= 1.26.0` (all current services already do). CI on Go 1.26.12 and golangci-lint v2.
- Fixed all existing golangci-lint v2 findings (errcheck, staticcheck, unused) and removed
  `issues.new-from-rev`, so CI now lints the whole repository. No public API change.
- Test fix: tests now wait for audit publish goroutines before restoring globals.

### Security

- Raised dependency floors for Dependabot and `govulncheck` findings:
  `amqp091-go` 1.14.0, `echo/v4` 4.16.6, `grpc` 1.83.2, `otel*` 1.47.0,
  `golang.org/x/crypto` 0.60.0, `golang.org/x/net` 0.64.0, `golang.org/x/text` 0.44.0,
  `grpc-gateway/v2` 2.30.0. `go mod tidy` also raised `golang.org/x/time`, `golang.org/x/sys`,
  `protobuf`, `proto/otlp` and other indirect modules, and added `otel/log` 1.47.0 (indirect).
- CI `govulncheck` is now blocking.

## [v1.17.0] - 2026-12-13

### Added

- **TransactionTrace (PA-839):** `StartTime` (`startTime`, RFC3339Nano span start) and
  `TokenId` (`tokenId`, the merchant JWT `jti`, never the token). Both are `omitempty`,
  so records without them keep the old wire shape.
- **`TransactionTrace.FinishSpan(end, elapsed)`:** stamps `EventTime` (end) and `StartTime`
  (end minus elapsed) and, for non-milestones, sets `DurationMs` to elapsed rounded up to
  whole ms with a 1 ms floor, so a measured sub-ms hop is no longer dropped by `omitempty`.
  Call it only on hops that measure a duration.

## [v1.16.0] - 2026-11-16

### Added

- **phlogmask:** new subpackage for key-based masking of log and audit-trail
  copies (FT-236). It starts from the FT services' `internal/logmask` (FT-235):
  `Resolve`, `SetEnabled`, `Enabled`, `JSON`, `URL`, `Headers`, `Value` and `Err`.
  It adds `Payload` for audit-trail and trace payloads. `Err` masks the URL of a
  wrapped `*url.Error` in place and keeps the wrapper text, where the FT copies
  returned only the rebuilt `url.Error`. The package reads no environment, and
  with masking off every function returns its input unchanged.

## [v1.15.0] - 2026-10-27

### Added

- **TransactionTrace:** FT keys (`transferId`, `referenceNumber`,
  `partnerReferenceNo`, `detailId`, `detailPartnerReferenceNo`, `vendorReferenceNo`,
  `merchantId`), `domain`, and the `create`, `payment`, `disbursement` legs.
  FT defaults to schema v2; PA remains v1. `transferId` and `partnerReferenceNo`
  allow publishing without a PA key. These additions are Go-only (FT-219 D5);
  the Rust `pc-audit` crate remains PA-only until its first FT producer.

### Fixed

- **RabbitMQ cleanup:** skip absent channels and connections when stopping or
  resetting an auto-connection. Cleanup after incomplete initialization and
  repeated stops no longer dereference nil resources.

## [v1.14.1] - 2026-10-23

### Fixed

- **`phlogger`**: `LogE` and `LogF` are no longer subject to sampling.
  Two bugs shipped together in `v1.14.0` when `InitializeApp` began applying
  env-aware `SamplerConfig` after `APP_ENV` is known:
  1. A sampled `LogE` would silently drop the log line **and** skip
     `fireHooks("error", …)`, causing Sentry and log-forwarding backends to miss
     per-transaction error detail (e.g. `ref_no`) during bursts.
  2. A sampled `LogF` would return from the function **without calling `os.Exit`**,
     allowing the process to continue executing after a condition the caller declared
     unrecoverable — a critical safety violation for payment services.
  `LogD`, `LogI`, and `LogW` remain sampled. `LogERated` / `LogWRated` (explicitly
  opted-in rate-limited variants) are also unchanged — callers that use them have
  consciously traded completeness for volume control.
  A `fatalHandler` variable seam was added to `emitF` so tests can replace
  `Log.Fatalf` with a no-op and assert that every `LogF` call reaches the
  exit path without actually terminating the test process.

## [v1.14.0] - 2026-10-23

### Added

- **`phtrace`**: export headers for the OTLP trace and metric exporters, so a service can send
  the collector's ingestion key (for example `authorization`). Loaded from
  `OTEL_EXPORTER_OTLP_HEADERS` (`key=value,…`, values percent-encoded as in the OpenTelemetry
  spec) or set with `WithHeader`. A malformed value makes `Init` return an error and start no
  exporter; errors name the entry and the problem, never the value. Load the key from a secret.
- **`phtrace`**: `Config.CACertFile` / `WithCACertFile` / `OTEL_EXPORTER_OTLP_CERTIFICATE`, a PEM
  CA bundle trusted for the collector certificate when `Insecure` is false (system roots when empty).

### Fixed

- **`phtrace`**: TLS was impossible. Any positive `DialTimeout` (the default is 5 s) added
  `grpc.WithTransportCredentials(insecure.NewCredentials())` to the trace exporter, so
  `OTEL_EXPORTER_OTLP_INSECURE=false` still dialled in plaintext and could not reach a TLS
  collector. Transport credentials are now decided in one place: plaintext only when `Insecure` is
  set, TLS 1.2+ otherwise, for both traces and metrics. `DialTimeout` only bounds the dial context.
  Proven with an in-process TLS collector that requires the ingestion key (success, missing key,
  untrusted certificate).

- **`logger`**: the global log sampler was never active in services. The package `init()` runs
  `InitializeLogger()` (which builds the sampler from `APP_ENV`) before `InitializeApp()` (which is
  what sets the app env), so the sampler was always built with an empty env and came out disabled.
  `InitializeApp()` now rebuilds it once (`sync.Once`) right after the env is set. Public API is
  unchanged; an explicit `InitializeSampler(...)` by the service afterwards still wins.
  **Behaviour change on adoption:** with `APP_ENV` = production / staging / develop, identical
  format-string log lines are now sampled (production 5 then every 50th, staging 10 then every 10th,
  develop 20 then every 20th, per second), with a `[+N suppressed]` suffix. Check alerts and
  dashboards that count every occurrence of a hot log line before bumping.

## [v1.13.0] - 2026-10-09

### Added

- **TransactionTrace:** best-effort `LogTransactionTrace` on the dedicated
  transaction-audit publisher, PA search keys, hop/milestone/poll kinds,
  callback-attempt fields, and stable JSON names shared with Rust `pc-audit`.

## [v1.12.2] - 2026-09-03

### Fixed

- **`redis`**: complete the `v1.12.1` fix. That release guarded the globals written by
  `InitRedisOptions`, but **missed `redisLockKey`**, which `InitializeRedisWithRetry` writes one
  frame higher — outside `InitRedisOptions` and therefore outside the new mutex — while
  `StoreRedisWithLock` reads it during lock acquisition. Reproduced as a write/write race under
  `go test -race` by concurrent `InitializeRedisWithRetry` callers. Now written and read through
  `setRedisLockKey`/`getRedisLockKey` under the same `redisOptionsMu`.
  **Anyone on `v1.12.1` should move to `v1.12.2`** — `v1.12.1` closes the larger hole but not this one.
  Added `TestInitializeRedisWithRetry_concurrent` as the regression guard; `v1.12.1` shipped because
  its suite never exercised `InitializeRedisWithRetry` concurrently.

## [v1.12.1] - 2026-09-03

### Fixed

- **`redis`**: guard the package-level Redis configuration globals against concurrent
  initialisation. `InitRedisOptions` wrote `redisOptions`, the four `*Mem` vars and the
  exported `DefaultRedisTimeout` with no synchronisation, while `GetRedisPoolClient` and
  `GetRedisOptions` read them from other goroutines — a genuine data race under
  `go test -race`, present in **every** released tag up to and including `v1.12.0`. The
  sibling `redisPoolClient` was hardened in `v1.10.2`; the configuration set beside it was
  missed. A new `redisOptionsMu` now covers them.

### Changed

- **`redis`**: `InitRedisOptions` no longer mutates the exported `DefaultRedisTimeout`. It is
  read from many goroutines and cannot be written safely. The derived value (`ReadTimeout` +
  baseline) now lives in an internal `effectiveRedisTimeout`. **Observable behaviour is
  unchanged** — Redis operations still use baseline + `ReadTimeout` — and `DefaultRedisTimeout`
  remains exported and readable as the immutable baseline. Only callers that *wrote* to it, or
  read it back expecting the accumulated value, are affected; no repo in the fleet does either.

## [v1.12.0] - 2026-08-10

### Added

- **`pcauth`**: canonical UUID-salted bcrypt password hashing via
  `GenerateHashAndSalt`, plus `VerifyAndMaybeRehash` for transparent upgrades of
  hashes below the configured cost. The default cost is 10; `BCRYPT_COST` is
  constrained to bcrypt's minimum cost through 14.

## [v1.11.1] - 2026-08-03

### Changed

- **`audittrail`**: demote the per-event echo to debug and rate-limit the publish-success
  line. High-volume callers (bulk imports, batch jobs) were emitting one log line per audit
  event. Consumers should expect **fewer** audit log lines after upgrading — this is the fix,
  not a regression. Back-ported to the go-1.24 support line as `v1.9.2-beta.2`.

### Documentation

- Consumer migration docs corrected: the go-redis v9 break shipped in **`v1.10.0`**, not a
  `v2.0.0` (that tag does not exist and never will).

---

## [v1.11.0] - 2026-07-20

### Added

- **`phdb`**: shared `database/sql` pool configurator (`DefaultPoolConfig`, `LoadPoolConfig`,
  `Validate`, `Apply`, `OpenAndApply`) with family prefixes (`DB`, `DB_ACC`, `DB_RPL`),
  forbidden unbounded `MaxOpenConns`, and up to +10% `ConnMaxLifetime` jitter. See
  paycloud-docs `plans/2026-07-07-pool-config-helper-and-sizing-plan.md` Part A.
- **CI**: `go test -race ./...` in `.github/workflows/ci.yml` to catch concurrency regressions.
- **Tests**: placeholder tests for `sdk/shared/errors`, `sdk/shared/observability`, and
  `sdk/shared/transport` (packages reserved for future shared SDK helpers).
- **`ConfigureAuditJSONMarshal`**: optional hook to replace JSON encoding for audit trail
  message bodies (`pushMessageAudit`, `AuditPublisher` workers). Default remains
  `encoding/json` with `SetEscapeHTML(false)` (same as historical `jsonMarshalNoEsc`).
- **`phjson.ConfigureForAuditTrail`**: freezes sonic with `EscapeHTML: false` for parity
  when opting into `phjson.Marshal` for audit payloads.

### Changed

- **AMQP reconnect / re-init**: reuse one `time.Timer` with `Reset` in hot loops instead of
  allocating via `time.After` each iteration (reduces timer churn under backoff).
- **`rMqAutoConnect`**: protect `conn`, `ch`, `notifCloseCh`, and URI with a mutex;
  `stop()` waits on a `WaitGroup` for the reconnect goroutine; `startConnection` and
  channel setup return errors instead of panicking or fatalling.
- **AMQP test hooks**: package-level reconnect/reinit/resend delay overrides for tests use
  `sync/atomic` stores so `t.Cleanup` and reconnect goroutines do not race under `-race`.
- **CI reproducibility**: pin **`ubuntu-24.04`** and Go **`1.25.9`** (matches `go.mod` toolchain)
  in GitHub Actions workflows.

### Fixed

- **`phaudittrailv0`**: RabbitMQ channel open failure returns an error instead of
  `log.Panicln`.
- **`phtrace`**: document that `MustPhaseHistogram` is for startup-only registration;
  prefer `NewPhaseHistogram` when setup should be recoverable.

### Security

- **`rmq-autoconnect`**: log connection attempts with **redacted** credentials
  (`amqp://***:***@host:port/vhost`) instead of the full AMQP URI.
- **`RevokeToken`**: remove panic vectors in JWT handling — log non-RSA algorithms with
  `alg` + `%T` instead of an invalid type assertion; validate `Expired` claim presence,
  type, and `time.Parse` errors before enforcing expiry (tests for HS256 token, missing /
  mistyped / malformed `Expired`).

### Removed

- **`bitbucket-pipelines.yml`**: CI is **GitHub Actions only** (`.github/workflows/ci.yml`).

---

## [v1.10.0](https://github.com/PayCloud-ID/paycloudhelper/compare/v1.9.0..v1.10.0) - 2026-04-24

### Changed (Breaking)

- **Redis client**: migrated from `github.com/go-redis/redis/v8` to
`github.com/redis/go-redis/v9` (`v9.18.0`). Exported types in the root
package (`redis.Options`, `*redis.Client`, etc.) now use the v9 module path;
services must update imports and recompile.
- **RedSync**: bumped to `github.com/go-redsync/redsync/v4@v4.16.0` and use the
`goredis/v9` pool adapter with the v9 client.

### Security

- `go.mod` sets `toolchain go1.25.9` so builds use a patched Go 1.25 toolchain.
- Retains current `golang.org/x/net` / `golang.org/x/crypto` versions from the
v1.9.0 dependency baseline (already at or above fixes for known HTTP/2 issues).

### Added

- **Makefile / CI helpers**: `test-go`, `test-coverage`, `test-coverage-check`,
`coverage-inventory` (`scripts/coverage-inventory.sh`), and optional
`test-coverage-integration` (merged `-coverpkg` without `-short`). Default
`COVERAGE_PKGS` excludes `phaudittrailv0` from the merged profile; override
with `COVERAGE_PKGS=./...` when needed. Default gate remains
`COVERAGE_MIN=50` with `COVERAGE_GOAL=90`.
- **AMQP testability**: package-level `amqpDialHook` and same-package test hooks
on `AmqpClient` (`publishForTest`, `consumeForTest`, `channelCloseForTest`,
`connCloseForTest`) so `-short` tests can cover dial errors, publish/confirm,
consume, and close branches without a real broker.
- **Redis in tests**: `miniredis` + `resetRedisClientStateForTesting` for Echo
middleware (`VerifCsrf`, `VerifIdemKey`) integration-style table coverage.
- **wirepb gRPC**: bufconn tests for `Download` / presigned / view URL RPCs,
client-streaming `Upload`, unary server/client interceptors, and unimplemented
upload error path.
- **phaudittrailv0**: `TestPushMessage_nilQueue` for the nil-queue early exit.
- **Tests**: expanded merged coverage (~50% → ~59% statements with default
`COVERAGE_PKGS`) with root `logger`/`sentry`/`health`/`findEnvPath` exercises,
`SentryLoggingFromEnv`, wire protobuf + gRPC `Health` bufconn round-trip, and
`ReceiveLog` capture path in `phsentry`.
- **Coverage follow-up**: further AMQP accessor/matrix tests (`qosForTest`),
`RevokeToken` / `parsePublicKey` tests, miniredis CSRF/idempotency redis-error
paths, `CheckHealth` + Redis metrics with live miniredis, s3minio HTTP client
branch tests, wirepb client `ChainUnaryInterceptor`, default `COVERAGE_PKGS`
excludes `sdk/shared/*`, merged coverage ~63% with `COVERAGE_MIN` raised to 55.
- **Tests**: AMQP `queuePassiveForTest` hook + `checkIfQueueExists` coverage;
`RabbitMQConnection` env wiring (`rmq_test.go`); `RevokeToken` JWT paths with
RSA keypair, miniredis, and `revokeToken` Redis payloads; s3minio gRPC client
nil-response and health/ready edge cases; `phtrace` `buildPrefix` with nil
context; AMQP `Cc` close hooks; `phsentry` `SendToSentry*` with in-memory
transport; `phtrace` `FromEnv` option setters, `LogContextCtx` methods, and
`MustPhaseHistogram`; miniredis coverage for `InitializeRedis`, `GetRedisClient`,
delete/store-with-lock and redsync lock helpers; `phtrace.Init` disabled path;
`redis` lock contention handling for `ErrTaken`; concurrent `InitRedSyncOnce` /
mutex map tests; s3minio HTTP success and error branches; `VerifCsrf` missing
header; `phtrace.Propagator` / `Resource`; `ValidateConfiguration` with Redis
options.

### Changed

- Default merged coverage gate: `COVERAGE_MIN` raised to **65** in the Makefile
and Bitbucket pipeline (merged statements ~71% with default `COVERAGE_PKGS`
after redis locks, `phtrace.Init`, HTTP bridge tests, CSRF validation, and
config validation with live Redis options).

## [v1.9.1] - 2026-04-29

### Changed

- Migrated module identity from `bitbucket.org/paycloudid/paycloudhelper` to
  `github.com/PayCloud-ID/paycloudhelper` across all package imports.
- Updated repository documentation and agent guidance to use GitHub module and
  import examples consistently.

### Fixed

- Resolved mixed-module import breakage risk by removing remaining Bitbucket
  import paths from runtime and test code.

## [v1.9.0](https://github.com/PayCloud-ID/paycloudhelper/compare/v1.8.1..v1.9.0) - 2026-04-22

### Added

- **New `phtrace` subpackage**: OpenTelemetry tracing and metrics helpers for
  PayCloud services supporting Grafana Tempo/Loki/Prometheus backend via OTLP
  gRPC.
  - `phtrace.Config` + `FromEnv(opts ...Option)`: env-driven configuration with
    functional options (`WithServiceName`, `WithServiceVersion`, `WithEndpoint`,
    `WithInsecure`, `WithSamplingRatio`, `WithEnvironment`, `WithEnabled`,
    `WithResourceAttribute`). Env vars: `OTEL_ENABLED`, `OTEL_SERVICE_NAME`,
    `OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_EXPORTER_OTLP_INSECURE`,
    `OTEL_TRACES_SAMPLER_ARG`, `OTEL_DIAL_TIMEOUT`, `OTEL_BATCH_TIMEOUT`,
    `OTEL_METRIC_EXPORT_INTERVAL`, `OTEL_RESOURCE_ATTRIBUTES`.
  - `phtrace.Init(ctx, cfg) (Shutdown, error)`: one-shot initialization with
    `sync.Once`, OTLP gRPC trace + metric exporters, parent-based trace
    sampling, W3C TraceContext + Baggage propagation, `otel.SetErrorHandler`
    wiring. Returns `Shutdown` closure safe to call multiple times.
  - `phtrace.IsEnabled()`, `phtrace.Tracer(name)`, `phtrace.Meter(name)`,
    `phtrace.Propagator()`, `phtrace.Resource()`: zero-cost helpers that
    return no-op providers when OTel is disabled (so consumer code stays the
    same in dev and prod).
  - `phtrace.AMQPCarrier` + `InjectAMQP(ctx, headers)` / `ExtractAMQP(ctx, headers)`:
    W3C `traceparent` propagation over `amqp091-go` headers for cross-service
    RabbitMQ tracing.
  - `phtrace.PhaseHistogram` + `NewPhaseHistogram(meter, name, buckets)` /
    `MustPhaseHistogram(...)` + `Record` / `Observe`: preconfigured
    millisecond-unit histogram with explicit bucket boundaries tuned for
    QR-MPM phase timing (`qrmpm_phase_duration_ms`). Cached per
    (meterName, histName).
  - **Context-aware log helpers** (`log.go`): `LogDCtx`, `LogICtx`, `LogWCtx`,
    `LogECtx` automatically prepend `[trace_id=... span_id=...]` from the
    ctx's active span. `phtrace.WithFields(ctx, ...)` returns a
    `LogContextCtx` for operation-scoped logging with trace enrichment;
    `LogE`/`LogECtx` additionally call `span.RecordError` on the active span.
  - **Canonical log field keys** for Loki query consistency:
    `FieldTraceID`, `FieldSpanID`, `FieldTicketID`, `FieldReffNo`,
    `FieldMerchantID`, `FieldOrderID`, `FieldTrxID`, `FieldTrxNo`,
    `FieldService`, `FieldRoute`, `FieldVendor`.
- **Tests**: `phtrace/{config,rmqprop,log,metrics}_test.go` cover env parsing,
  defaults, carrier round-trip with the standard TraceContext propagator,
  prefix building with/without spans, and histogram caching / nil-safe
  behavior. All tests pass under `go test -race ./phtrace/...`.

### Dependencies

- Added OpenTelemetry SDK (indirect `go.opentelemetry.io/otel@v1.43.0`):
  `otel`, `otel/trace`, `otel/metric`, `otel/propagation`, `otel/sdk`,
  `otel/sdk/metric`, `otel/exporters/otlp/otlptrace{,grpc}`,
  `otel/exporters/otlp/otlpmetric{,grpc}`, `otel/semconv/v1.26.0`.
- Bumped `google.golang.org/grpc` from v1.76.0 to v1.80.0 transitively.

### Compatibility

- New subpackage only. No existing symbols touched; services that do not
  import `github.com/PayCloud-ID/paycloudhelper/phtrace` are unaffected.
- Backward compatible (MINOR): SemVer MINOR bump to v1.9.0.

## [v1.8.2] - 2026-04-23

### Added

- **Script documentation policy** (`.agents/rules/script-documentation.md`): Added a repository rule requiring a standard header in every shell script (`Purpose`, `Usage`, `Options`, `What It Reads`, `What It Affects / Does`, `Exit Behavior`).

### Changed

- **Script path portability** (`scripts/check-no-direct-s3minio-http.sh`, `scripts/proto/update-s3minio-proto.sh`): Replaced machine-specific absolute paths with relative defaults for local and CI usage.
- **`scripts/generate-makefile.sh`**: Formalized CLI options (`--service-path`, `--dry-run`, `-h/--help`) and added optional post-generation sanity checks (`make -n help`, `bash -n run.sh`).
- **`scripts/run_tests.sh`**: Tightened option handling (`-race`, `-cover`, `-coverprofile`, `-short`, `-v/--verbose`) and now prints `go tool cover -func` summary when `-coverprofile` is used.
- **`scripts/proto/update-s3minio-proto.sh`**: Added `S3MINIO_MANAGER_PROTO` override and changed missing-source behavior to a non-failing skip.
- **`scripts/proto/check-stub-drift.sh`**: Hardened CI drift checks by refreshing proto artifacts and failing when drift is detected.

### Added (Internal)

- **Agent instruction alignment** (`AGENTS.md`, `.github/copilot-instructions.md`): Added explicit references to the script-header documentation rule.

### Changed (Internal)

- **Script doc-header rollout** (`scripts/check-no-direct-s3minio-http.sh`, `scripts/generate-makefile.sh`, `scripts/run_tests.sh`, `scripts/proto/new-service-scaffold.sh`, `scripts/proto/update-s3minio-proto.sh`, `scripts/proto/gen-s3minio-client.sh`, `scripts/proto/check-stub-drift.sh`): Applied the standardized shell-script header format to touched scripts.
- **Planning docs refresh** (`docs/plans/*`): Updated internal execution/planning documents to match script-policy and proto-workflow updates.

## [v1.8.1](https://github.com/PayCloud-ID/paycloudhelper/compare/v1.8.0-beta.2..v1.8.1) - 2026-04-19

### Added

- **`AuditTrailTrx` transaction audit trail** (`audittrail_trx_entities.go`, `audittrail_trx.go`):
  Dedicated transaction lifecycle audit with structured `AuditTrailTrx` type, 15 lifecycle
  state constants (`AuditTrxState*`), 4 status constants (`AuditTrxStatus*`), command constant
  `CmdAuditTrailTrx`, and extensible `Metadata` field.
- **`SetUpAuditTrailTrxPublisher()`**: Creates separate AMQP client + `AuditPublisher` worker pool
  for transaction audit. Supports enable/disable via first parameter and reuses existing
  functional options.
- **`LogAuditTrailTrx(data AuditTrailTrx)`**: One-call audit publishing. Auto-sets `Service`
  from `AppName` and `EventTime` from `time.Now()`. Requires at least one of `ReffNo`/`OrderNo`.
- **`IsAuditTrailTrxEnabled()` / `GetAuditTrailTrxPublisher()`**: Status checks and lifecycle access.
- **Unit tests** (`audittrail_trx_test.go`): Entity constants, publisher setup, enable/disable,
  correlation validation, auto-defaults, metadata passthrough, concurrent safety, unique IDs.

## [v1.8.0-beta.2](https://github.com/PayCloud-ID/paycloudhelper/compare/v1.7.1-beta.1..v1.8.0-beta.2) - 2026-04-14

### Added

- **Sentry structured logging integration**: Added `ConfigureSentryLogging(enable bool)` as a simple opt-in API to forward all `phlogger` levels (`debug`, `info`, `warn`, `error`, `fatal`) to Sentry via log hooks. Recommended runtime gate is `SENTRY_LOGGING` (`false` by default in consumer services).
- `**SentryLoggingFromEnv()` helper**: New convenience function to load SENTRY_LOGGING environment variable and configure structured logging in one call: `pch.ConfigureSentryLogging(pch.SentryLoggingFromEnv())`.
- `**phsentry/log_hook.go`**: Added `RegisterSentryLogHook()` with `sync.Once` to ensure one-time hook wiring and avoid duplicate forwarding registrations.
- **Sentry SDK structured logs enablement**: `InitSentryOptions` now sets `sentry.ClientOptions.EnableLogs = true` (SDK v0.33.0+ compatible) so log ingestion is available when forwarding is enabled.
- **Documentation refresh**: Added Sentry structured logging usage and environment guidance in `README.md` and `AGENTS.md`, including default-off behavior, `SENTRY_LOGGING` workflow, and relationship with legacy granular `ConfigureLogForwarding` options.
- **Documentation**: README Sentry section (including `SENTRY_DEBUG` / `SentryOptions.Debug` vs `SendSentryDebug`), configuration table note, and godoc on `SentryOptions`, `InitSentry`, `InitSentryOptions`, and debug capture helpers.
- **Service-scoped SDK foundation** (`sdk/services/s3minio/`, `sdk/shared/`): Added Phase 1 service SDK layout for S3MinIO with helper/grpc/http/pb/proto/facade packages and shared runtime placeholder packages for transport, observability, and error normalization.
- **Proto governance baseline** (`buf.yaml`, `buf.gen.yaml`, `Makefile`): Added Buf configuration and Makefile targets for S3MinIO proto lint/breaking workflows plus service-scaffold command surface.
- **SDK scaffold pattern** (`scripts/proto/new-service-scaffold.sh`, `docs/sdk/scaffold-pattern.md`): Added generator-backed scaffold pattern for onboarding future service SDKs under `sdk/services/<service>`.
- `**AuditPublisher` worker pool** (`audittrail_publisher.go`): Production-grade audit publishing with bounded concurrency (default 10 workers), buffered channel (default 1000), circuit breaker (10 failures → 30s cooldown), and configurable message TTL. Functional options: `WithWorkerCount`, `WithBufferSize`, `WithMaxRetries`, `WithPublishTimeout`, `WithMessageTTL`, `WithCircuitBreakerThreshold`, `WithCircuitBreakerCooldown`.
- `**SetUpAuditTrailPublisher()`** (`audittrail_v2.go`): New setup function that creates AMQP client + worker pool. Existing `SetUpRabbitMq` unchanged — services migrate at their own pace.
- `**LogAudittrailDataV2()` / `LogAudittrailProcessV2()`** (`audittrail_v2.go`): Worker-pool-based V2 audit functions. Fall back to legacy V1 goroutine-per-call behavior when publisher is nil.
- `**GetAuditPublisher()`**: Returns the package-level `AuditPublisher` for lifecycle management.
- **Unit tests**
  - Root package: `LockError` (`Error`, `Unwrap`), Redis options (`InitRedisOptions`, `GetTrxRedisBackoff`, `GetTrxRedisLockTimeout`, `GetRedisPoolClient` when not initialized), mutex map (`StoreMutex`, `GetMutex`, `RemoveMutex`), init/app env (`SetAppName`, `SetAppEnv`, `GetAppName`, `GetAppEnv`, `InitializeApp`), validator constants and header validation (idem key, CSRF), `LoggerErrorHub`.
  - `phhelper`: globenv (Get/Set app name and env), helpers (`JsonMinify`, `JsonMarshalNoEsc`, `JSONEncode`, `ToJson`, `ToJsonIndent`).
  - `phjson`: config, `Marshal`, `Unmarshal`, `MarshalIndent`, invalid JSON handling.
  - **Audit trail V1** (`audittrail_test.go`): nil client, empty params, nil data, zero status code, keys handling, JSON structures, rate-limited logging, not-ready early exit, concurrent ID uniqueness.
  - **AMQP client** (`amqp_audit_test.go`): push not-ready, max retries, IsReady state, thread safety, WaitForReady timeout/success, PushWithTTL not-ready.
  - **Audit publisher** (`audittrail_publisher_test.go`): defaults, options, worker pool processing, backpressure, circuit breaker trip/reset, stop/drain idempotency, nil/not-ready client.
  - **Audit trail V2** (`audittrail_v2_test.go`): V1 fallback, empty params early exit, nil data, zero status code, submit to publisher, SetUpAuditTrailPublisher globals, GetAuditPublisher.
- **Scripts**
  - `scripts/run_tests.sh` — run all tests from repo root with options: `-v`, `-race`, `-cover`, `-coverprofile`, `-short`, `-h`.
  - `scripts/generate-makefile.sh` — auto-detect library vs binary service and emit `Makefile` + `run.sh` (optional `proto`, `cicd`/`docker-build`, `db-validate` when applicable).
- **Build**
  - Root `Makefile` — `help`, `deps`, `build`, `vet`, `test`, `test-race`, `test-cover`, `fmt`, `clean`.
  - Root `run.sh` — for this library repo, runs `go test -race ./...` (`--debug` sets `GODEBUG`).
- **CI**
  - Bitbucket Pipelines (`bitbucket-pipelines.yml`): on every push to `develop` and `main` (and default branches), run `buf lint`, `make ci.check.direct-http`, `make ci.check.stub-drift`, `go build ./...`, `go vet ./...`, `go test ./...`. Pipeline fails if any step fails.
- `**helper.ProbeObserveFunc` / `ObserveProbe()`** (`sdk/services/s3minio/helper/observe.go`): Optional hook for gRPC health/readiness latency and HTTP status codes without importing `pchelper` from the transport layer; `grpc` adapter calls it after probes.
- **Documentation**
  - README: **Testing** section (run script, options, coverage, code quality); **Verifying the library** (build/vet/test checklist); **CI** (how CI runs and how to require passing checks for merges).
  - `docs/sdk/s3minio-probe-observe-wiring.md`: Example wiring of `helper.ProbeObserveFunc` from a consumer `main` (after logger init).

### Changed

- **Sentry section naming/clarity**: README now distinguishes `Sentry Error Tracking` from `Sentry Structured Logging`, with explicit guidance that `SENTRY_DEBUG` affects SDK diagnostics only (not log forwarding) and `SENTRY_LOGGING` controls structured log forwarding.
- **S3MinIO SDK runtime ownership**: `sdk/services/s3minio/{helper,grpc,http,pb}` now contains direct implementations and tests; runtime no longer depends on legacy package forwarding.
- **Proto tooling paths**: S3MinIO proto update/generation/drift scripts now target only `sdk/services/s3minio/`* paths.
- **S3MinIO proto snapshot** (`sdk/services/s3minio/proto/s3minio.proto`): Re-synced with `paycloud-be-s3minio-manager/proto/s3minio.proto` (comments, field docs, service documentation; no wire changes).
- **S3MinIO proto scripts** (`scripts/proto/update-s3minio-proto.sh`, `gen-s3minio-client.sh`, `check-stub-drift.sh`): `S3MINIO_MANAGER_PROTO` overrides the default manager path; update skips when the source file is missing (e.g. CI without a checkout); `gen-s3minio-client.sh` validates the hand-maintained `pb/client.go` surface via `go test` instead of invoking `protoc` with an incompatible `go_package` output layout; drift detection compares the proto checksum before and after refresh instead of diffing `pb/client.go`.
- `**buf.yaml`**: Lint rules scoped to the `sdk/services/s3minio/proto` module with `STANDARD` minus layout/RPC-naming rules that conflict with the internal parity proto (same wire contract as production).
- `**phhelper` app globals**: `GetAppName` / `SetAppName` / `GetAppEnv` / `SetAppEnv` now use an `RWMutex` so background AMQP workers and tests do not race.
- `**auditTrailMqClient`**: Stored in `atomic.Pointer[AmqpClient]`; `pushMessageAudit` loads the pointer once per publish (safe with async V1 audit goroutines).
- `**ValidateConfiguration`**: `APP_NAME` warning uses `os.Getenv("APP_NAME")`; `APP_ENV` prefers env then falls back to `GetAppEnv()`.

### Removed

- Legacy S3MinIO compatibility packages: `phs3minio/`, `phs3miniogrpc/`, `phs3miniohttp/`, `phs3miniopb/`.

### Fixed

- **S3MinIO gRPC marshaling compatibility** (`sdk/services/s3minio/pb/client.go`): Replaced direct `grpc.Invoke` calls that sent compatibility structs (non-protobuf messages) with an internal bridge to generated wire protobuf stubs (`sdk/services/s3minio/pb/wirepb/`*). This fixes runtime errors like `grpc: error while marshaling: proto: failed to marshal, message is *pb.DownloadRequest, want proto.Message` in consumers resolving profile images via `GetMinIOPresignedUrl`.
- `**go test -race ./...` (root package)**: Audittrail tests vs. async `pushMessageAudit`, atomic AMQP client pointer, and mutex-protected app name/env removed data races; `TestValidateConfiguration` uses `t.Setenv` per subtest instead of `os.Clearenv()`.
- **Audit trail — `Push()` infinite retry (RISK-001)**: `AmqpClient.Push()` now retries at most `PushMaxRetries` (default 3) times with a total timeout of `PushTimeout` (default 15s). Previously it retried forever with 5s delays, causing goroutine leaks under RabbitMQ degradation.
- **Audit trail — ContentType (RISK-006)**: `UnsafePush` now publishes with `ContentType: "application/json"` instead of `"text/plain"`. Non-breaking — consumers don't filter on content type.
- **Audit trail — Id collision (RISK-008)**: Audit message IDs now use an atomic counter (`nextAuditID()`) instead of truncated `time.Now().UnixNano()`, eliminating collisions under high throughput.
- **Audit trail — wasted CPU when not ready (RISK-005)**: `pushMessageAudit` now checks `IsReady()` before JSON marshal. Rate-limited logging (once per 30s) prevents log flooding under sustained RabbitMQ failure.

### Added (Internal)

- `AmqpClient.IsReady() bool` — thread-safe check of connection readiness.
- `AmqpClient.WaitForReady(timeout time.Duration) bool` — blocks until client is ready or timeout expires.
- `AmqpClient.PushWithTTL(data []byte, ttl string) error` — push with configurable message TTL (empty string = no expiration).
- `PushMaxRetries` and `PushTimeout` package-level vars for Push() retry configuration.
- `nextAuditID()` — atomic counter for collision-free audit message IDs.

### Security

- None.

---

## [1.7.1-beta.1](https://github.com/PayCloud-ID/paycloudhelper/src/v1.7.1-beta.1) and earlier

History before this changelog was introduced. See git tags and release notes for older versions.

Retracted versions (do not use): v1.6.3, v1.6.0, v1.5.2 — see `go.mod` retract block.

[v1.18.3]: https://github.com/PayCloud-ID/paycloudhelper/compare/v1.18.2...v1.18.3
[v1.18.2]: https://github.com/PayCloud-ID/paycloudhelper/compare/v1.18.1...v1.18.2
[v1.18.1]: https://github.com/PayCloud-ID/paycloudhelper/compare/v1.18.0...v1.18.1
[v1.18.0]: https://github.com/PayCloud-ID/paycloudhelper/compare/v1.17.0...v1.18.0
[v1.17.0]: https://github.com/PayCloud-ID/paycloudhelper/compare/v1.16.0...v1.17.0
[v1.16.0]: https://github.com/PayCloud-ID/paycloudhelper/compare/v1.15.0...v1.16.0
[v1.15.0]: https://github.com/PayCloud-ID/paycloudhelper/compare/v1.14.1...v1.15.0
[v1.12.0]: https://github.com/PayCloud-ID/paycloudhelper/compare/v1.11.1..v1.12.0
[v1.8.2]: https://github.com/PayCloud-ID/paycloudhelper/compare/v1.8.1..v1.8.2
[v1.8.1]: https://github.com/PayCloud-ID/paycloudhelper/compare/v1.8.0-beta.2..v1.8.1
[v1.8.0-beta.2]: https://github.com/PayCloud-ID/paycloudhelper/compare/v1.7.1-beta.1..v1.8.0-beta.2
[1.7.1-beta.1]: https://github.com/PayCloud-ID/paycloudhelper/tree/v1.7.1-beta.1
