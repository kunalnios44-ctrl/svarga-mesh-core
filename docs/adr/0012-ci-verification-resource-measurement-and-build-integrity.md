# ADR-0012: CI Verification, Resource Measurement and Build Integrity

- Status: Accepted
- Date: 2026-12-12

## Context

A Go repository needs repeatable checks before changes are merged. Formatting, static analysis, tests and compilation catch different classes of defects. Race detection adds useful coverage for concurrent code, but toolchain and operating-system constraints can differ between a developer's local environment and CI. The project has also explored reporting resource usage; such measurements are useful only when their scope and method are clear.

## Decision

Use automated CI as the authoritative record for the checks actually configured in the workflow. Keep formatting, vetting, tests and build verification explicit and fail the workflow when a required check fails. Run race-enabled tests in a supported CI environment rather than treating a local platform limitation as evidence that the code is race-free.

Any resource report must identify the command, environment and measurement boundary. A process-level memory figure is not a per-file RAM cost, and a successful build does not establish runtime resource consumption. Do not label estimates as measured values.

## Consequences

Contributors receive repeatable feedback, and CI results can be tied to a commit SHA. Local checks remain useful but may differ where the host platform lacks race-detector support. Resource measurements become interpretable when they include their methodology and environment.

This ADR records verification principles; it does not assert that a particular workflow run passed or that a resource benchmark currently exists.

## Alternatives considered

- Relying only on a developer's local test run was rejected because environments vary.
- Treating compilation as a substitute for tests and static analysis was rejected because it covers a different failure surface.
- Publishing unqualified RAM estimates was rejected because the number would be misleading.

## Evidence and revisit

See the repository's `.github/workflows` configuration and Go package tests. Revisit when CI stages change, supported Go versions change or a reproducible benchmark suite is introduced.
