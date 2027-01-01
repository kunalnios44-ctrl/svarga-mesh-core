# ADR-0012: CI Verification, Resource Measurement and Build Integrity

- Status: Accepted
- Date: 2026-12-12

## Context

Formatting, tests, race detection, static analysis and compilation cover different failure classes. A workflow definition describes intended checks; only a completed run tied to a specific commit demonstrates their result. Resource measurements are meaningful only when the command and measurement boundary are stated.

The current GitHub Actions workflow uses Go 1.23.x and separates functional, static, reliability and container jobs.

## Decision

Use GitHub Actions as the reviewable verification record for the exact commit under evaluation.

- Run `go test -count=1 ./...` and `go test -race -count=1 ./...`.
- Run `go mod tidy` and fail if module metadata changes unexpectedly.
- Check tracked Go files with `gofmt` and run `go vet ./...`.
- Run `go build ./...`.
- Measure the test command with `/usr/bin/time -v`; label the result as process-level test-suite resource usage, not per-package or production workload usage.
- Gate container publication on successful prerequisite jobs and a push to main or a version tag.
- Report the workflow URL, commit SHA, status and conclusion. Never infer a pass from a badge, workflow file or older run.

## Consequences

Checks are repeatable and attributable to a commit. Local results remain useful but may differ by host capabilities. Resource reports are comparable only when environment, command and scope are retained. Container publication is a separate CI side effect and must not be described as a deployment.

## Alternatives considered

- Relying only on local tests was rejected because environments vary.
- Treating compilation as a substitute for tests and static analysis was rejected because they detect different defects.
- Publishing unqualified RAM estimates or claiming a workflow passed without a matching run was rejected as misleading.

## Evidence and revisit

Workflow: `.github/workflows/ci.yml`; Go module: `go.mod`. Revisit when the supported Go version, required checks, runner environment or measurement methodology changes.
