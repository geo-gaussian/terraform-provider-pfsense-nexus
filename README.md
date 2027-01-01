# 🌐 Terraform Provider for pfSense Nexus

[![Continuous Integration Coverage](https://img.shields.io/endpoint?url=https%3A%2F%2Fgeo-gaussian.github.io%2Fterraform-provider-pfsense-nexus%2Funit.json)](https://app.codecov.io/gh/geo-gaussian/terraform-provider-pfsense-nexus)
[![Quality Assurance Coverage](https://img.shields.io/endpoint?url=https%3A%2F%2Fgeo-gaussian.github.io%2Fterraform-provider-pfsense-nexus%2Facceptance.json)](#-coverage)
[![Implementation Coverage](https://img.shields.io/endpoint?url=https%3A%2F%2Fgeo-gaussian.github.io%2Fterraform-provider-pfsense-nexus%2Fapi.json)](#-coverage)
[![Licence: BSD 3-Clause](https://img.shields.io/badge/License-BSD--3--Clause-blue)](LICENSE)

This experimental provider manages firewall aliases, NAT and filter rules,
schedules, traffic shapers, limiters, packet-flow exporters, virtual IPs,
WireGuard settings, tunnels and peers, HAProxy DNS resolvers, and mDNS
settings. It also reads selected firewall, network, service, VPN, and system
configuration or status from a local pfSense firewall through the Nexus
controller. WireGuard key generation is available as an ephemeral resource.
It uses Netgate's OpenAPI specification and HashiCorp's Terraform Plugin
Framework.

**Status:** Disposable pfSense Plus 26.07.2 AWS trials passed for alias,
schedule, disabled limiter and ALTQ root, disabled NAT and PFlow exporter,
`other`-mode virtual IP, HAProxy resolver, mDNS and WireGuard lifecycles, and
WireGuard ephemeral key generation. Selected data-source and discovery tests
also passed, with known failing cases excluded. Filter-rule writes remain
mock-tested only. Active traffic shaping, NAT and flow export, ALTQ child queues,
a VPN handshake and filter reload completion were not tested. Do not use these
resources on a production firewall. Verify API behaviour, compatibility and
recovery in an isolated environment first.

See the [acceptance inventory by domain](DEVELOPMENT.md#acceptance-coverage)
for operation statuses, assertion scope and blocked cases. Reference-page
badges link to the same evidence; they are not latest-run CI indicators.

See [ARCHITECTURE.md](ARCHITECTURE.md) for the component and request lifecycle
overview.

## 🔥 Managed firewall resources

The provider manages firewall aliases, filter rules, schedules, NPT NAT,
one-to-one NAT, port-forward NAT, ALTQ root queues, limiters, PFlow exporters,
and virtual IPs. See the [resource documentation](docs/resources/) for
individual resource schemas and import instructions.

Outbound NAT and global PFlow options remain read-only: the API does not
provide the complete delete or reset lifecycle needed to manage them safely.
Firewall resource mutations initiate a filter reload but do not confirm its
completion.

API-assigned values omitted from an update plan, such as schedule labels, are
retained in update requests. A computed ID omitted from configuration does not force
replacement when the API supports in-place updates.

The provider routes firewall and WireGuard operations through
`/api/device/pfsense/localhost/api`. This assumes the controller's local firewall
is registered as `localhost`; alias listing worked on one appliance, but other
installations have not been verified. WireGuard mutations use the documented
API operations without an additional apply call because the included
specification defines no WireGuard-specific apply endpoint. Requests
are serialised per configured client, not across separate provider
configurations or Terraform processes. If a write or reload fails, check the
firewall configuration and initiate the appropriate reload manually before
retrying: Terraform refresh may observe changed configuration without retrying
the failed reload. A failed create with an uncertain API response may require
importing the existing resource.

## 🌐 DNS services

The provider manages [mDNS settings](docs/resources/mdns.md) and
[HAProxy DNS resolvers](docs/resources/haproxy_resolver.md), including import
and list-resource discovery. Destroying the mDNS singleton disables the service
and retains its other settings. HAProxy resolver changes apply the complete
HAProxy configuration, including changes staged outside Terraform. If an
HAProxy apply fails after a write, inspect the configuration and apply it
manually before retrying; a refresh alone does not retry the apply.
Nexus changes a resolver's ID when its configuration changes; the provider
retains the returned ID and allows the resource identity to change on update.

Read-only data sources cover the DNS Resolver and Forwarder, CoreDNS, Dynamic
DNS, mDNS, DNS lookup, and HAProxy DNS resolver settings or status. See the
[data-source catalogue](docs/data-sources/) for individual endpoints and
sensitive outputs. Resolver and Forwarder settings and overrides, CoreDNS, and
Dynamic DNS configurations do **not** have managed resources yet. The included
API specification also leaves some write or identifier details undocumented;
data-source support does not imply a complete managed lifecycle.

## 📋 Requirements

- Go 1.26 or newer to build
- Terraform 1.8 or newer
- Terraform 1.10 or newer to use the WireGuard ephemeral key-pair resource
- Terraform 1.14 or newer for list-resource discovery and configuration generation
- Node.js 22.18+ on the 22.x line, or 23.6+, and pnpm for
  repository lint checks
- jq for the Pages deployment guard and its offline tests
- A Nexus controller with a local firewall registered as described above

## 📥 Install from the Terraform Registry

Declare `geo-gaussian/pfsense-nexus` in `required_providers`, as shown below,
and run `terraform init` without a development override. Commit
`.terraform.lock.hcl` for reproducible provider selection; do not commit state,
saved plans, or files containing credentials.

## 🛠️ Build and configure for development

```sh
mkdir -p bin
go build -o bin/terraform-provider-pfsense-nexus .
```

In a development-only Terraform CLI configuration, set the override to the
**directory** containing that binary:

```hcl
provider_installation {
  dev_overrides {
    "geo-gaussian/pfsense-nexus" = "/absolute/path/to/bin"
  }
  direct {}
}
```

Set `TF_CLI_CONFIG_FILE` to that configuration file. Terraform development
overrides do not require `terraform init`.

```hcl
terraform {
  required_providers {
    pfsense = {
      source = "geo-gaussian/pfsense-nexus"
    }
  }
}

variable "nexus_url" { type = string }
variable "nexus_username" { type = string }
variable "nexus_password" {
  type      = string
  sensitive = true
}

provider "pfsense" {
  url      = var.nexus_url
  username = var.nexus_username
  password = var.nexus_password
}

resource "pfsense_firewall_alias" "example" {
  name     = "example"
  type     = "host"
  targets  = [{ name = "host.example.test" }]
}
```

The local provider name `pfsense` maps to the `geo-gaussian/pfsense-nexus`
source. Pass credentials through a secure mechanism, such as Terraform's environment
variables, rather than committing them. TLS certificates are verified by
default; `insecure = true` disables verification and is for isolated testing
only. Terraform state can contain sensitive configuration; protect it.

## 🔍 Read-only data sources

Read-only data sources expose selected firewall, network, service, VPN, and
system configuration or status. The alias source returns a typed list; most
other sources return JSON, which can be inspected with `jsondecode()`. Some
outputs are sensitive, and the WireGuard status source omits key material.

The catalogue also includes DHCP lease and service status reads, system summary
and health information, gateway and interface status, and monitoring metadata.
Sensitive outputs are marked in their individual data source documentation.
For example, read aliases, configured interfaces, and firewall NAT rules:

```hcl
terraform {
  required_providers {
    pfsense = {
      source = "geo-gaussian/pfsense-nexus"
    }
  }
}

variable "nexus_url" { type = string }
variable "nexus_username" { type = string }
variable "nexus_password" {
  type      = string
  sensitive = true
}

provider "pfsense" {
  url      = var.nexus_url
  username = var.nexus_username
  password = var.nexus_password
}

data "pfsense_firewall_aliases" "current" {}

data "pfsense_interfaces" "current" {}

data "pfsense_firewall_nat_port_forward" "current" {}

output "firewall_aliases" {
  value = data.pfsense_firewall_aliases.current.aliases
}

output "interfaces" {
  value = jsondecode(data.pfsense_interfaces.current.json)
}

output "port_forward_rules" {
  value = jsondecode(data.pfsense_firewall_nat_port_forward.current.json)
}
```

With the development override configured, run `terraform plan`. Data sources
perform API reads and do not write configuration or reload the firewall.
Authentication may create a session or audit record. Protect Terraform state
and saved plans, especially when using sensitive data sources.

The output contains the name, type, description (`descr`), and `truncated` flag
for user-defined aliases, not system aliases or alias contents. Fields omitted
by the API are null. If the API omits the alias list, the output is null and a
warning is shown; an empty list means the API returned an empty list. Saved
plans and state can contain alias metadata and other sensitive information.

## 📥 Importing aliases

Import an existing alias by name:

```sh
terraform import pfsense_firewall_alias.example example
```

The former `pfsense_nexus_firewall_alias` resource type is no longer supported.
If you have state from the earlier experimental version, back it up, remove
the old resource addresses from state (not from the firewall), and import the
existing aliases under the new resource type. Review the plan before applying.

## 🔎 Generate a configuration snapshot

Terraform 1.14 or newer can query the provider's list resources and generate
configuration for the managed resource types without importing them into
state. The [discovery example](examples/discovery/) includes one query per
managed resource type. It uses `pfsense-nexus` as the local provider name to
match the provider references generated by Terraform.

Configure the provider and supply its variables securely. Use a provider build
containing list-resource support; for a local development build, follow the
development override instructions above. Without an override, run
`terraform init` to install the provider. Then, from the example directory:

```sh
umask 077
mkdir -p snapshots
terraform query -generate-config-out=snapshots/config-01.tf
```

Choose a new output filename for each query. The output contains resource and
import blocks, but the query does not import, apply, create state, write
firewall configuration, or request a reload. Authentication can create a
session or audit record. Firewall rule discovery queries each interface
reported by the API; read-only rules are omitted with a warning. System
aliases and read-only data sources are not managed resources. Remove query
blocks for endpoints unavailable on your appliance and investigate any query
errors: an incomplete or failed response is not an empty configuration.

Each list block in the example has a limit of 10,000 results; Terraform's
default is 100. Compare results with the appliance and raise the limits if
necessary. Generation reads each discovered resource, so large inventories can
require many API requests. Resource labels and ordering may change between
snapshots; rule ordering and separators are not captured as managed resources.
This is not a full pfSense backup. Terraform emits sensitive attributes as
`null # sensitive` rather than their values, and the API may mask or omit
other fields. Generated configuration may need manual corrections. The output
can still contain identifying or sensitive configuration, so protect it and
do not commit secrets. Generated import identities include the controller
endpoint and are specific to that endpoint. Live discovery reported unresolved
API failures; see [DEVELOPMENT.md](DEVELOPMENT.md) for details.

## 📄 API specification and generation

[docs/nexus.openapi.yaml](docs/nexus.openapi.yaml) corresponds to
Netgate's [pfapi_openapi.yml](https://github.com/Netgate/pfsense-api/blob/b4acd7ca21dbca739a530403a1f62a7440f7726f/pfapi_openapi.yml)
at commit `b4acd7ca21dbca739a530403a1f62a7440f7726f`, with whitespace
changes. The upstream project is distributed under the Apache 2.0 licence; see
the included [licence](docs/NETGATE-LICENSE).

Run `make generate` to regenerate the mapped firewall resource schemas and the
Go HTTP client using pinned generator versions. The generated `*_gen.go` files
are not hand-edited. The selected read-only Terraform data sources are custom
implementations; `make generate` does not generate their schemas or behaviour.
Terraform CRUD, data-source behaviour, session management, request
serialisation, and reload handling remain custom code.

## 💻 Development

See [DEVELOPMENT.md](DEVELOPMENT.md) for implementation and testing playbooks
and [AGENTS.md](AGENTS.md) for mandatory project rules.

```sh
pnpm install --ignore-scripts
pnpm run setup-hooks
pnpm run lint
pnpm run test
```

The lint and format commands require [uv](https://docs.astral.sh/uv/);
they run a pinned YAPF version through `uvx`. Node runs the TypeScript
tooling directly; lint also checks its types without emitting build files.
The lint checks include code-size limits and a targeted inline-program
safeguard, described in [DEVELOPMENT.md](DEVELOPMENT.md). Spec Kit-managed
scripts under `.specify/scripts/` are exempt from the no-inline-program rule.

The tests check formatting and use mock HTTP servers; when the Terraform CLI is
available they also exercise create, update, import, refresh, and destroy
through the actual provider protocol. They do not replace live acceptance tests.
The live acceptance job runs after successful lint and tests on `main` pushes
or on demand for a selected repository branch. It prepares HAProxy and disabled
UPnP before testing. The IPsec widget, firewall rule discovery and unsupported
firmware remain excluded, and acceptance is not a required pull request check. See
[DEVELOPMENT.md](DEVELOPMENT.md) for setup and safety requirements.
The installed Git hook checks staged lines and sizes, then runs lint and tests
on the working tree. CI builds first, then runs lint and tests in parallel and
produces coverage reports; the default-branch ruleset requires both jobs.

## 📊 Coverage

Run `pnpm run coverage` to run Go race tests, enforce 100% statement coverage
for owned handwritten behavioural Go code, and produce the following files under
`coverage-report/`:

- `unit.out`: Go statement coverage for project Go code, excluding files
  marked as generated and the coverage reporting tool itself. The coverage
  command fails unless these included statements reach 100% coverage. Inspect
  the profile with `go tool cover -func=coverage-report/unit.out` or
  `go tool cover -html=coverage-report/unit.out`.
- `api-report.md`: every HTTP method and path in the bundled OpenAPI
  specification, with implementation and mock-test evidence where supported.
  The percentage is implemented operations divided by all documented
  operations, not the percentage of API fields or behaviours implemented.
- `badges/`: Shields endpoint JSON for unit and API coverage, plus an
  unavailable acceptance badge until a successful live run supplies one.

The badges label these measurements **Continuous Integration** (unit statement
coverage), **Quality Assurance** (live acceptance statement coverage) and
**Implementation** (documented API operations supported by the provider).

Unit coverage includes in-process mock tests. The Terraform protocol tests use
mock HTTP servers and spawn a separate, uninstrumented provider process; they
are neither live acceptance tests nor a measurement of that process's
coverage. Manually observed API operations are identified separately in the
API report and do not imply live acceptance coverage. The live job instruments
provider subprocesses, collects their counters with `GOCOVERDIR`, and publishes
a separate filtered statement profile. The acceptance badge measures covered
statements in the provider binary's non-generated project code, not API
operations or the percentage of features tested. Excluded tests contribute no
live coverage. The profile does not reuse unit coverage.
Unit tests simulate some dependency failures that current implementations
cannot produce. Full statement coverage does not guarantee every branch is
tested or replace live acceptance testing.

CI uploads the filtered profile to Codecov with the `unit` flag and publishes
the reports as a workflow artifact. Connect the repository to Codecov and add
its upload token as the GitHub Actions secret `CODECOV_TOKEN`; protected
branches normally require it. Fork and Dependabot workflows may not receive
repository secrets, so uploads can be unavailable. Upload errors do not block
CI; inspect the upload step and Codecov to confirm delivery. Do not share the
token in issues, logs, or configuration files.

To publish the badges, enable GitHub Pages in repository settings and select
**GitHub Actions** as the source. After lint and tests pass on a push to `main`,
the workflow waits for acceptance, uploads badge data, and deploys it to Pages
in a separate serialised job if the commit is still current. If acceptance
fails, its badge shows unavailable rather than a partial result.
Manual branch runs upload a coverage artefact but do not publish badges. Until
the first successful deployment, badges may show an error. Shields and Pages
caches can delay updates. The badge colours are green at 95% or above,
yellow-green at 80%, yellow at 70%, orange at 50%, and red below 50%;
unavailable is grey.
Percentages are truncated to two decimal places for display; colour thresholds
use the unrounded percentage.

When adding provider support, update the explicit operation evidence in
`tools/coverage/evidence.go` with the matching method, path, provider call, and
mock-test file. Keep operation IDs in alphabetical order; a test checks this.
The report checks mappings against the specification and
checks that the provider call exists; maintainers must verify that the
referenced tests actually exercise each operation. Generated client methods
alone do not count as support.

The acceptance job uses a disposable pfSense appliance and test-only
credentials. It does not run as part of reusable release validation. Do not
expose test credentials or an appliance to untrusted pull request code.

The repository prefers tabs displayed at two columns for project-owned code
and JSON. YAML, Terraform, and Markdown use two-space indentation; Go follows
`gofmt` and Makefile recipes use tabs. Lint uses YAPF for Python and Prettier
for Node scripts, TypeScript, JSON, and shell, including Spec Kit's managed
files. Spaces
are allowed for alignment and content where needed. Markdown and YAML are not
automatically formatted; the whitespace check catches some issues but does not
enforce all indentation. Project-owned shell scripts use POSIX shell and
`#!/bin/sh`; Spec Kit-managed scripts are temporarily exempt. The size checker
parses project-owned shell scripts as POSIX, but does not check shebangs or
guarantee portability.

Run `pnpm run format` to reformat those files after generating or updating
Spec Kit. Review the changes before committing. Formatting and skill changes to
managed files count as local edits: Spec Kit upgrades may preserve them or
require manual reconciliation. Do not update its recorded hashes to hide
changes.

## 📦 Preparing a release

The quality assurance CI workflow runs build, lint, and tests on pushes to
`main`, version-tag pushes, and pull requests targeting `main`. Preparing a
signed **draft** GitHub release is a separate manual workflow; pushing a tag
does not create a release. The release workflow reruns all three checks on the
selected `main` commit before creating its tag and the draft. It does not
publish the draft automatically. Before releasing:

1. Register the GPG signing public key in the Terraform Registry. Configure
   the GitHub Actions secrets `GPG_PRIVATE_KEY` and `GPG_PASSPHRASE`; never commit
   or share the private key or passphrase.
2. Verify the release documentation and experimental warnings, and ensure the
   intended commit has passed checks. The workflow builds Linux, macOS, Windows,
   and FreeBSD packages for AMD64 and ARM64.
3. Run **Prepare release** from the `main` branch in GitHub Actions, providing
   a new version tag beginning with `v`, such as `v1.2.3`. The workflow checks
   `main` when selecting the commit and again immediately before creating the
   tag. If it has changed, start a new run. The workflow never overwrites an
   existing tag. The check and tag push are not atomic, so avoid merging while
   preparing a release. If a later step fails after creating the tag, re-run
   the failed jobs in the same workflow run to reuse it; a new run will reject
   it. If a draft already contains uploaded assets, remove conflicting draft
   assets before retrying. Review the draft release and its signed checksums
   before publishing it. Do not replace assets of an already published release.
4. Register the repository in the Terraform Registry, or let its webhook ingest
   later published releases. After ingestion, test `terraform init` in a fresh
   directory without development overrides.

The workflow embeds the tag version in the provider binary. Local builds report
`dev`. Signing and publishing require repository and Registry permissions; the
workflow alone does not configure those permissions or register the provider.
The updated automatic-tagging release flow has local regression tests but has
not yet been verified by dispatching it on GitHub Actions. See
[DEVELOPMENT.md](DEVELOPMENT.md#-testing-release-automation) for those tests.
