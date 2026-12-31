# 🏛️ pfSense Nexus Provider Constitution

## 🧱 Core Principles

### 🛡️ I. Safety First

Provider behaviour MUST match the Nexus API contract in `docs/nexus.openapi.yaml`. Review request paths, methods, payloads, response handling and endpoint side effects before implementation so Terraform state and appliance behaviour remain aligned. Every managed resource MUST implement its applicable lifecycle methods and import behaviour. Reads MUST handle out-of-band deletion without an error diagnostic, writes MUST verify success, and operations that stage changes MUST trigger their required apply or reload operation after create, update and delete.

Any field holding keys, passwords, PSKs or tokens (`private_key`, `privatekey`, `private_key_clamped`, `preshared_key`, `presharedkey`, `password`, `tls_key`) MUST be marked `Sensitive: true`. When a read masks or omits a secret, it MUST retain the prior state value. Secrets and credentials MUST NOT appear in logs, fixtures, examples or generated documentation.

### 🧩 II. Testable Seams

All pfSense HTTP requests MUST use the configured `NexusClient.DoRequest` path. Generated API clients and custom Terraform lifecycle logic MUST remain distinct: regeneration MUST preserve custom resource and data-source code and registration. Keep HTTP, conversion and lifecycle boundaries injectable and testable with mock servers and provider-protocol tests; no test path may silently bypass production error handling. Pass command arguments separately and avoid embedding programs in commands, workflows or source fixtures.

### ✅ III. Evidence Over Assertion (NON-NEGOTIABLE)

Every change to provider behaviour MUST include focused tests for the changed behaviour, including success, validation, API failure, malformed-response, state-preservation and out-of-band deletion paths. Tests MUST assert state, outputs and diagnostics rather than merely execute lines.

Contributors MUST run `pnpm run coverage` and compare the unit statement-coverage ratio with the base revision using the same tooling and coverage rules. A change MUST NOT lower coverage unless its pull request explains the cause, impact and risk mitigation and receives explicit reviewer approval. Compare ratios when statement totals differ. Mock-server evidence MUST NOT be presented as live appliance compatibility, and untested or blocked cases MUST be reported honestly.

### 📐 IV. Deterministic and Reversible Design

Code generation from the OpenAPI contract MUST be reproducible and MUST preserve custom resource and data-source logic. Lifecycle operations MUST be explicit and reversible where the API permits: staged endpoint changes trigger their apply or reload operation, masked secrets retain prior state, and out-of-band deletion clears managed state cleanly. Use the repository's pinned generators and tooling; do not make unrelated generated-file or dependency changes.

### ⚙️ V. Technology and Platform Constraints

The provider is a Go module with pnpm-managed repository tooling. The `.npmrc` disables installation scripts; do not override that protection and run project scripts explicitly with `pnpm run`. Project-owned shell scripts MUST use POSIX shell syntax and `#!/bin/sh`. The repository enforces line-length and file/function-size budgets through its lint commands; individual warnings MUST be reported and three or more warnings across lint commands MUST block commits and merges. Any exception MUST identify the exact file or function, explain the rationale and receive project review.

### ♻️ VI. DRY (Don't Repeat Yourself)

Schema, API client generation, lifecycle helpers, validation and test fixtures MUST each have one canonical home. Do not duplicate HTTP paths, conversion rules, lifecycle patterns or validation logic across resources; reuse generated clients, shared helpers and the configured request seam. Follow `AGENTS.md` for repository-specific implementation patterns and avoid unrelated generated-file changes.

### 🧭 VII. KISS (Keep It Simple and Straightforward)

Prefer direct, explicit Go code and native Terraform lifecycle behaviour over unnecessary abstraction or new dependencies. Keep hand-written production files at or below 500 physical lines and functions at or below 80 lines; test files at or below 600 lines and functions at or below 150 lines. Warnings begin above 350 lines per production file, 40 lines per production function, 500 lines per test file and 100 lines per test function. Complexity and exceptions MUST be justified in review.

### 🌱 VIII. YAGNI (You Aren't Gonna Need It)

Implement only provider resources and data sources required by the reviewed OpenAPI contract, acceptance scope and specifications. Do not add speculative endpoints, options, resources or compatibility layers without an identified requirement and test plan. Future capabilities belong in issues, specifications or the compatibility inventory until implemented and verified.

### 📋 IX. Contract-Faithful Provider and Honest Documentation

Project documentation MUST use British English and describe tested behaviour accurately. Documented examples MUST contain no credentials or sensitive values. Within each domain, keep resources, data sources and list resources in separate compact tables; describe ephemeral operations separately where applicable. Acceptance status MUST describe the evidence actually obtained: distinguish live verification, limited verification, blocked cases, untested operations and tested replacement behaviour. A successful empty discovery query or valid-JSON read MUST NOT imply populated-result or full semantic verification. Record configuration limitations, prerequisites, test references and the tested appliance version.

Reviewing and updating affected acceptance inventory rows and operation badges is encouraged when provider capabilities or test evidence change; it is not an additional blocking gate beyond the existing documentation-accuracy, security, testing and coverage obligations.

## ⚖️ Governance and Amendment Rules

This constitution governs how work is done in this repository; the BRD and reviewed specifications govern required behaviour. `AGENTS.md`, `DEVELOPMENT.md` and `CONTRIBUTING.md` provide day-to-day guidance and MUST remain consistent with this document. Generic Spec Kit, ticket, pull-request, style and quality-check procedures live in those documents and the `sdd-template` conventions rather than being duplicated here.

Merge authority rests with the maintainer. Agents and automation MUST open a pull request and stop there: passing checks make a pull request ready for review, not complete. Agents MUST NOT merge, squash, rebase or otherwise land a pull request, and MUST NOT push to the default branch unless the maintainer explicitly authorises it.

Amendments MUST be proposed by pull request against `.specify/memory/constitution.md`, reviewed and ratified by the maintainer. Version numbers follow semantic versioning: MAJOR for a removed or redefined principle, MINOR for a new principle or materially expanded obligations, and PATCH for clarifications that change no obligation. Every pull request MUST state compliance with these principles and justify any deviation; unresolved violations block merge.

**Version**: 3.0.0 | **Ratified**: 2026-11-26 | **Last Amended**: 2026-12-31
