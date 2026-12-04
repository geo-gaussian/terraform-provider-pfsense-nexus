# 🏗️ Architecture

## 🎯 Scope and status

This experimental Terraform provider manages a local pfSense firewall and
reads selected configuration through the Nexus controller API. Its provider
source is `geo-gaussian/pfsense-nexus`; the local Terraform provider name is
`pfsense`. It currently offers:

- `pfsense_firewall_alias`: create, read, update, delete, and import an alias.
- Managed firewall filter rules, schedules, NAT rules, ALTQ queues, limiters,
  PFlow exporters, and virtual IPs, with import support.
- `pfsense_firewall_aliases`: read user-defined alias metadata without changing
  aliases or reloading the firewall.
- `pfsense_wireguard_settings`: manage the global WireGuard settings singleton.
- `pfsense_wireguard_tunnel` and `pfsense_wireguard_peer`: manage WireGuard
  tunnels and peers, including import.
- `pfsense_mdns` and `pfsense_haproxy_resolver`: manage mDNS settings and
  HAProxy DNS resolvers, including import.
- `pfsense_wireguard_key_pair`: generate a transient WireGuard key pair using
  Terraform's ephemeral resource support (Terraform 1.10 or later).
- List-resource discovery for the managed resource types (Terraform 1.14 or
  later), including configuration and import-block generation.
- Read-only JSON data sources for firewall NAT rules, firewall interfaces and
  rules, schedules, traffic shapers, ALTQ queues and limiters, interface
  assignments and discovery, bridge/tunnel/VLAN interface types, static routes,
  gateways, selected service configuration and status, VPN
  configuration and status, and system health and discovery.

Disposable pfSense Plus 26.07.2 AWS trials passed for alias, schedule, disabled
limiter and ALTQ root, disabled NAT and PFlow exporter, `other`-mode virtual IP,
HAProxy resolver, mDNS and WireGuard lifecycles, and ephemeral WireGuard key
generation. Selected data-source and discovery tests passed with known failing
cases excluded. Filter-rule writes remain mock-tested only. Active traffic
shaping, NAT and flow export, ALTQ child queues, a VPN handshake and filter
reload completion were not tested. Compatibility with other appliance versions
remains unverified. Do not use write resources on a production firewall until
they have been validated in an isolated environment.

## 🧩 Components

```mermaid
flowchart LR
  TF[Terraform CLI] --> Framework[Terraform Plugin Framework]
  Framework --> Provider[Provider configuration]
  Framework --> Resource[Managed firewall, WireGuard and DNS resources]
  Framework --> Discovery[List-resource discovery]
  Framework --> Ephemeral[WireGuard key-pair ephemeral resource]
  Framework --> Data[Read-only data sources]
  Provider --> API[Generated API client]
  Resource --> API
  Discovery --> Resource
  Ephemeral --> API
  Data --> API
  API --> Client[Nexus session and HTTP client]
  Client --> Nexus[Nexus controller]
  Nexus --> Firewall[Local pfSense firewall]
```

| Component | Responsibility |
| --- | --- |
| [main.go](main.go) | Starts the provider server and exposes its version. |
| [internal/provider/provider.go](internal/provider/provider.go) | Defines configuration, registers resources, discovery, and data sources, and supplies their API client. |
| [Alias resource](internal/provider/resource_firewall_alias/firewall_alias_resource.go) | Maps Terraform state and plans to API requests, handles import and missing aliases, and initiates firewall reloads. |
| [Firewall resources](internal/provider/firewall_resources) | Implements shared lifecycle, state handling, import, and reloads for other managed firewall resources. |
| [Aliases data source](internal/provider/data_firewall_aliases/firewall_aliases_data_source.go) | Reads alias metadata and reports missing or invalid responses. |
| [WireGuard resources](internal/provider/resource_wireguard/wireguard_resources.go) | Implements custom lifecycle and import behaviour for WireGuard settings, tunnels, and peers. |
| [mDNS resource](internal/provider/resource_mdns/mdns.go) | Manages the mDNS singleton and disables it on deletion. |
| [HAProxy resolver resource](internal/provider/resource_haproxy_resolver/resolver.go) | Manages HAProxy DNS resolvers and applies the HAProxy configuration after writes. |
| [WireGuard ephemeral resource](internal/provider/ephemeral_wireguard/key_pair.go) | Generates a transient key pair through the Nexus API. |
| [List resources](internal/provider/list_resources.go) | Discovers managed resources and exposes their identities and configuration to Terraform. |
| [Read-only data sources](internal/provider/data_readonly) | Reads selected firewall, network, service, VPN, and system configuration or status; returns the API payload as JSON, with sensitive outputs marked or projected safely. |
| [internal/api/client_gen.go](internal/api/client_gen.go) | Generated API types, request builders, and response parsers. |
| [internal/client/client.go](internal/client/client.go) | Validates the controller URL, manages authentication, and serialises HTTP requests. |

Terraform communicates with the provider using the Plugin Framework. The
Registry manifest declares protocol version 6. The provider creates an API
client for `/api/device/pfsense/localhost/api`, assuming the local firewall is
registered as `localhost`. That routing assumption has not been verified across
other installations.

## 🔐 Authentication and request flow

The provider requires an HTTPS origin, username, and password. TLS verification
is enabled by default; `insecure` disables certificate verification and is for
isolated tests only. The password is marked sensitive, but Terraform state and
saved plans can still contain sensitive information and must be protected.

Authentication is lazy: the first API operation logs in through
`/api/login`, and later operations refresh the session through
`/api/login/refresh` when renewal is due. The client maintains a cookie jar and
sends the access token as a bearer token. A plan for a new resource does not
necessarily contact the controller.

All HTTP calls, including login and refresh, pass through `NexusClient.DoRequest`.
Locks serialise session handling and individual HTTP requests for a configured
client. They do not make a whole CRUD operation atomic, coordinate separate
provider configurations or Terraform processes, or prevent external changes.

## 🔄 Alias lifecycle

The alias name is the Terraform identity and import identifier; changing it
requires replacement. The resource uses `PUT /aliases` to create,
`GET /aliases/{id}` to read, `POST /aliases/{id}` to update, and
`DELETE /aliases/{id}` to delete.

After a successful write, the provider initiates a filter reload with
`POST /system/filterreload/reload` and reads the alias to verify its state, or
its absence after deletion. It does **not** wait for reload completion or
prove that the rules are active.
If a write or reload fails, inspect the firewall and reload manually before
retrying; state refresh may observe the change without retrying the reload.
An uncertain create response may require importing the existing alias.

A read removes the resource from Terraform state when the API confirms the
alias is absent. If the API returns HTTP 400, the provider checks the alias
list before treating it as absent. It rejects truncated alias details rather
than saving incomplete resource state. The alias data source returns metadata
only; an omitted alias list produces a warning and null, rather than an empty
list.

## 🔐 WireGuard lifecycle

The settings resource manages a singleton and has no API delete operation;
destroying it relinquishes Terraform management without resetting firewall
settings. Tunnel and peer resources support create, read, update, delete, and
import. Secret values are marked sensitive and retained from prior state when
the API omits them or returns an empty value during reads. Key generation is
exposed as an ephemeral resource so generated values are not persisted by
that resource.

The included OpenAPI specification has no WireGuard-specific apply or reload
operation, so WireGuard mutations use the documented operations without an
additional apply call. WireGuard settings, tunnel and peer lifecycles passed on
a disposable appliance; a VPN handshake was not tested.

## 🌐 DNS service lifecycle

The mDNS singleton reads the current configuration before writing; deletion
disables the service and verifies the result while retaining other settings.
HAProxy resolvers are identified by their API-assigned IDs. Creates, updates
and deletes apply the complete HAProxy configuration, then verify the resolver
or its absence. An apply failure can leave staged changes behind; inspect and
apply them manually before retrying. Neither lifecycle is atomic across
concurrent clients or Terraform processes.

Resolver and Forwarder settings and overrides, CoreDNS, and Dynamic DNS
configurations do not have managed resources. Selected configuration and
status reads are available as data sources; they do not imply a managed
lifecycle.

## 🔍 Read-only data sources

The alias data source exposes a typed list of alias metadata. Most other
read-only data sources expose selected API payloads as computed JSON strings
for callers to inspect with Terraform's `jsondecode()`. They include firewall,
network, service, VPN, and system configuration or status. A DNS lookup and
mDNS browse are also available; mutating diagnostic actions and downloads are
not exposed. Outputs that may contain arbitrary or identifying configuration
are marked sensitive. The WireGuard status source omits private keys,
preshared keys, and configuration objects.

## ⚙️ Generation and development

[docs/nexus.openapi.yaml](docs/nexus.openapi.yaml) is the included Netgate API
specification. `make generate` uses [generator_config.yaml](generator_config.yaml)
to generate schemas for the mapped firewall resources and
[oapi-codegen.yaml](oapi-codegen.yaml) to generate the Go API client methods
selected for resources and data sources.
The generated `*_gen.go` files are not hand-edited; CRUD, authentication,
reload handling, and Terraform data-source behaviour are custom code. WireGuard
mutations use the documented operations without an additional apply call,
because the current specification defines no WireGuard-specific reload
operation. Review generated changes alongside custom integration when updating
the specification.

Tests use mock HTTP servers; when Terraform is available, tests also exercise
the provider protocol. The installed pre-commit hook checks staged line and
size limits, then runs lint and tests on the working tree. CI builds first,
then runs lint and tests in parallel; the default-branch ruleset requires both
jobs. On `main` pushes and opted-in manual branch runs, acceptance follows
successful lint and tests using a disposable appliance. Known failing cases are
temporarily excluded. See [DEVELOPMENT.md](DEVELOPMENT.md) for acceptance
details, size limits and checker scope.

```mermaid
flowchart LR
  Build[Build] --> Lint[Lint]
  Build --> Test[Tests and coverage]
  Lint --> Acceptance[Acceptance job]
  Test --> Acceptance
  Lint --> Coverage[Prepare badge artefact]
  Test --> Coverage
  Acceptance --> Coverage
  Coverage --> Pages[Pages deployment job]
  Pages --> Current{Main commit still current?}
  Current -->|Yes| Deploy[Deploy coverage badges]
  Current -->|No| Skip[Skip deployment]
```

The acceptance job runs for `main` pushes or opted-in manual runs, after both
lint and tests succeed. Badge preparation runs only for pushes to `main` after
both succeed and acceptance finishes; a separate serialised job deploys the
artefact after checking that the commit is still current. If acceptance fails,
its badge is unavailable; unit and API badges can still be published. Pull
requests, tag pushes and reusable release validation run neither badge job.

## 📦 Release flow

The manual release workflow checks and selects the dispatch-time `main` commit
and reruns build, lint, and tests on it. After validation, it checks that `main`
has not changed, creates the requested annotated tag without overwriting an
existing tag, and verifies that the tag identifies the validated commit. The
check and tag push are not atomic. A retry in the same workflow run can reuse
its own tag. GoReleaser builds platform packages, signs the checksums, and
creates a draft GitHub release. A maintainer reviews and publishes the draft.
The provider must be registered separately in the Terraform Registry; its
webhook ingests subsequent published releases. Release signing keys and
passphrases are kept in GitHub Actions secrets, not in the repository. The
updated release flow has not yet been verified on GitHub Actions.

See the [README](README.md) for development, operational recovery, and release
instructions, and [Registry documentation](docs/index.md) for provider usage.
