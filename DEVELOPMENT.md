# 🧠 Development Playbooks

These project playbooks supplement [AGENTS.md](AGENTS.md); they are not Spec
Kit agent skills. Spec Kit's installed skills live in `.github/skills/`.

## 🧩 Keeping programs in standalone files

Put programs in files written in their own language, including Terraform test
fixtures. Supply changing values through arguments, environment variables, or
the language's configuration variables instead of building source strings.
Use standalone files for interpreter, AWK, sed, and jq programs; the same rule
applies to agent terminal commands and workflow automation. Ordinary commands
and their arguments remain inline. See [AGENTS.md](AGENTS.md) for the approved
Spec Kit script exemption and the approval requirement for any other exception.

`pnpm run lint:inline` checks common interpreter and filter invocations in
shell scripts, package scripts, Makefiles, and workflows; multiline workflow
blocks; and Terraform configuration in Go raw strings. It skips the existing
Spec Kit-managed shell scripts explicitly listed in the checker, documentation,
and generated Go files. Update that list when managed scripts change; do not
add project-owned scripts to it. This is a targeted safeguard,
not a parser for every language or a guarantee that all embedded programs are
detected. Review changes manually, including other string forms and subprocess
argument lists.

## 📏 Keeping code maintainable

Hand-written Go, JavaScript, TypeScript, POSIX shell, and jq source and tests
must not exceed 120 Unicode characters per physical line. Tabs count as one
character; CRLF line endings do not count towards the length. The check covers
`.go`, `.js`, `.jsx`, `.mjs`, `.cjs`, `.ts`, `.tsx`, `.mts`, `.cts`, `.sh`,
and `.jq` files, as well as files under `.githooks/`.

Generated Go and marked JavaScript or TypeScript files, fixture directories,
and Spec Kit-managed scripts are excluded. The hand-written
[`evidence.go`](tools/coverage/evidence.go) is the approved exception: its
operation mappings are retained as a readable, sorted table. Other source files
have no line-length exceptions.

`pnpm run lint:lines` checks the working tree; `pnpm run lint:lines:staged`
checks the Git index. The installed pre-commit hook runs both, and CI runs the
working-tree check. Lines above the limit block commits and merges.
`.editorconfig` provides editor guidance; the checker enforces the rule.
Prettier retains its existing 80-column formatting target.

The constitution and [AGENTS.md](AGENTS.md) define these physical-line limits.
Individual warnings are non-blocking; errors always block commits and merges.
The aggregate warning budget described below also blocks them at three warnings.

| Scope | Warning above | Error above |
| --- | ---: | ---: |
| Production file | 350 | 500 |
| Production function | 40 | 80 |
| Test file | 500 | 600 |
| Test function, including helpers | 100 | 150 |

Comments and blank lines count. Function lengths run from the declaration
through the end of the definition, including nested closures; nested functions
are also checked individually. A value equal to a limit does not exceed it.

`pnpm run lint:size` checks Go, TypeScript, JavaScript, and POSIX shell files
and functions, and jq file sizes. Go `_test.go` files and JavaScript or
TypeScript `.test` and `.spec` files use the test limits. Shell and jq files
use production limits. The shell check parses POSIX syntax; it is not a
complete portability or shebang check.

The checker skips generated Go files and TypeScript or JavaScript files marked
with the supported generated-code header. It also skips Spec Kit-managed
scripts and the repository's fixture directories. Lockfiles and API
specifications are outside its source-file scope. These exclusions apply to
size checks only: other lint and project rules still apply to fixtures.
Any exception for hand-written code must identify the specific file or
function, explain why it is needed, and receive reviewer approval. The checker
does not provide a general suppression mechanism; an exception also requires a
reviewed checker change.

The five-line [`current-commit-sha.jq`](scripts/current-commit-sha.jq) filter
has no functions; jq function sizes are not checked automatically. Review any
added jq functions manually until jq parsing is supported. Spec Kit-managed
scripts are excluded because they are maintained upstream.

### 🚦 Lint warning budget

`pnpm run lint` fails when its lint commands collectively emit three or more
warnings, even if each individual command succeeds. It preserves their output
and still fails on any command error. In GitHub Actions it also emits an error
annotation when the budget is exceeded. The lint job is required for merging.

The budget recognises GitHub `::warning` annotations and warning-labelled text
such as `warning:`, `[warn]`, `file: warning:`, and `npm WARN`, on either output
stream. It also recognises runtime warning types such as `DeprecationWarning`
and line-and-column diagnostics. New lint tools must use a recognised format or
provide an adapter and tests: unlabelled messages cannot reliably be identified
as warnings. Warnings from workflow setup actions outside the lint command are
not included.

`pnpm run lint:staged` applies the same budget to staged line and size checks.
The pre-commit hook runs it and then runs `pnpm run lint` on the working tree;
the two counts are separate, so the same finding is not counted twice. Direct
individual checks, including `pnpm run lint:size`, report findings without
applying the aggregate budget.

In GitHub Actions, size findings appear as warning or error annotations matching
their threshold. Locally, findings are printed as plain text.

```mermaid
flowchart LR
  Staged[Staged line and size checks] -->|Fewer than 3 warnings| Lint[Working-tree lint]
  Lint -->|Fewer than 3 warnings| Test[Working-tree tests]
  Staged -->|Error or 3 or more warnings| Stop[Commit blocked]
  Lint -->|Error or 3 or more warnings| Stop
  Test -->|Error| Stop
  Test -->|Pass| Commit[Commit proceeds]
```

`pnpm run lint:size` checks tracked and non-ignored untracked files in the
working tree. The installed pre-commit hook also runs
`pnpm run lint:staged` against the Git index, so an unstaged edit cannot
conceal an oversized staged file. The hook then runs the full lint and test
commands on the working tree; unstaged changes can therefore also block a
commit. Run `pnpm run setup-hooks` after cloning to install the hook. The CI
lint job runs the working-tree checks, and the default-branch ruleset requires
both lint and tests to pass before merging.

## 🔌 Adding a New Resource via `tfplugingen-openapi`

1. Locate the target operations and methods in `docs/nexus.openapi.yaml`.
2. Add the mapping under `resources:` in `generator_config.yaml`, and include
   the necessary operation IDs in `oapi-codegen.yaml`. Use the existing alias
   mapping as an example; methods and paths vary by endpoint.
3. Run `make generate`, which uses the repository's pinned generator versions.
   The HashiCorp mapping generates schemas for the mapped firewall resources;
   their lifecycle code, read-only data sources, and WireGuard resources use
   custom Terraform Framework code. Review generated changes and preserve
   custom resource lifecycle code and registration.
4. Implement the lifecycle and import methods, register the resource in
   `internal/provider/provider.go`, and test its behaviour with mock servers.
   Trigger the appropriate reload or apply operation when required.
5. Add focused tests for successful behaviour and relevant validation, API
   failures, malformed responses, and state-preservation behaviour. Run
   `pnpm run coverage`, compare coverage with the base revision, and run
   `pnpm run lint`.

## 🔍 Adding a Read-Only Data Source

1. Confirm the OpenAPI operation is a safe read. An HTTP `GET` can still
   generate credentials or trigger an action; exclude those operations. Review
   the full response schema for keys, passwords, tokens, private network data,
   and arbitrary user-provided configuration.
2. Add the operation ID to `oapi-codegen.yaml` and run `make generate` to update
   the generated API client. The Terraform data-source implementation itself
   is custom code, not generated by the HashiCorp data-source generator.
3. Implement the source under `internal/provider/data_readonly` using the
   shared helpers, register it in `internal/provider/provider.go`, and add its
   page under `docs/data-sources/`.
4. Mark the `json` output sensitive when the response can contain private or
   identifying information. If secret fields can be safely omitted from a
   status projection, omit them rather than exposing them in state.
5. Add mock HTTP coverage for successful responses and relevant failure cases.
   Run `pnpm run coverage`, compare coverage with the base revision, and run
   `pnpm run lint`.

## 🔐 WireGuard resources and ephemeral keys

The WireGuard settings, tunnel, and peer resources are custom Terraform
Framework implementations. Tunnel private and peer preshared keys are
sensitive, optional and computed, not Terraform write-only attributes. They can
remain in state and are retained from prior state when GET responses omit them
or return empty values. Protect state and saved plans.
WireGuard key generation is an action exposed as an ephemeral resource, not a
repeatable data source. Use `NexusClient.DoRequest` for every API operation;
the OpenAPI contract currently defines no WireGuard-specific apply endpoint.

## 📥 Implementing `ImportState` for Brownfield HCL Generation

Every resource must implement `resource.ResourceWithImportState`. An import
block and `terraform plan -generate-config-out=...` can help generate
configuration for supported resources; review generated output for secrets:

```go
func (r *exampleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
  resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
```

Replace `"id"` with the actual state attribute used as the import identifier.
For example, the alias resource imports by `name`.

## 🔒 Preventing Secret Wipeouts on `Read()`

When Netgate's API omits secrets (such as WireGuard `privatekey`) from `GET`
responses or returns an empty value, preserve prior state:

```go
if apiResp.PrivateKey != "" {
  state.PrivateKey = types.StringValue(apiResp.PrivateKey)
}
// Otherwise keep state.PrivateKey untouched from req.State.Get(ctx, &state)
```

## 🧪 Offline HTTP Unit Testing with `httptest`

Test JSON serialisation, authentication, and HTTP errors without needing a live
router. See `internal/client/client_test.go` and the existing resource and data
source tests for the current request paths and mock-server patterns.

## 📊 Preventing Coverage Regressions

Run the same coverage command on the base revision and the proposed change:

```sh
pnpm run coverage
```

Compare the reported unit statement-coverage ratios, using the same toolchain
and coverage rules. When the covered or total statement counts differ, compare
the ratios rather than the covered counts alone. The command runs the
race-enabled Go test suite and generates the report, but it does not fail when
coverage decreases.

The proposed change MUST NOT lower coverage without a clear justification in
the pull request and explicit reviewer approval. Explain the reason for the
decrease, its impact, and any mitigating tests or safeguards. Report the
before-and-after coverage values; a successful command exit is not evidence
that coverage did not regress.

Add focused tests for changed behaviour, including applicable success,
validation, API transport and status errors, malformed or missing responses,
secret retention, and out-of-band deletion. Assert outcomes and diagnostics;
do not optimise tests for line execution or remove coverage exclusions to hide
a regression. When a defensive conversion error cannot be triggered with valid
Terraform input, isolate the conversion boundary so its error handling can be
tested without weakening production checks.

## 🧭 Spec Kit Test Requirements

Spec Kit provides a project Constitution and a Constitution Check in the
implementation-plan workflow. The repository Constitution makes focused tests
mandatory for behaviour changes and requires plans to include test tasks, even
though the generic Spec Kit tasks template describes tests as optional. Each
story's independent test and acceptance scenarios should identify the expected
behaviour and relevant failure cases.

The Constitution also encourages acceptance documentation review when provider
capabilities or test evidence change. Consider adding a non-blocking task to
review the affected [domain rows and operation badges](#acceptance-coverage)
alongside test work. Include new provider types, added or changed tests,
exclusions and re-enabled cases. Review the statuses, evidence links,
prerequisites and limitations together; do not treat mock evidence as live
verification. This is a recommendation, not an additional Constitution Check,
CI, commit, merge, or completion gate. Generic Spec Kit templates read the
project Constitution at runtime and need no new enforcement hook.

## 🖥️ Live acceptance tests

The selected tests exercise reads and resource lifecycles through Terraform
against a Nexus appliance. Their harnesses also run against mock servers in the
offline suite. The [domain inventory](#acceptance-coverage) records each type's
operation statuses, assertion scope, test references and limitations; use it
instead of treating a successful suite as full feature verification.

Use only an isolated, disposable appliance with test-only credentials. The alias
test changes firewall configuration and initiates filter reloads; it does not
verify reload completion. Never run these tests against a production firewall. Set
`PFSENSE_ACC_URL`, `PFSENSE_ACC_USERNAME` and `PFSENSE_ACC_PASSWORD` in the
environment without recording their values in shell history or logs. TLS
certificate verification is enabled by default; set `PFSENSE_ACC_INSECURE` to
`true` only for an isolated test appliance with a self-signed certificate.
Then run:

```sh
TF_ACC=1 PFSENSE_ACC_DISPOSABLE=1 go test -count=1 -run '^TestAccFirewallAliasLifecycle$' -v .
```

For WireGuard configuration testing on a **fresh** disposable appliance:

```sh
TF_ACC=1 PFSENSE_ACC_DISPOSABLE=1 go test -count=1 -run '^TestAccWireGuardLifecycle$' -v .
```

The following additional tests exercise the read-only data sources and the
WireGuard ephemeral key-pair resource. They are included in the automated
workflow. The `pfsense_firmware_info` data source is explicitly excluded from
live acceptance because the AWS appliance reports that firmware information is
unavailable for its hardware model. The IPsec widget remains excluded because
Nexus cannot decode its `connected.p1` data.

```sh
TF_ACC=1 PFSENSE_ACC_DISPOSABLE=1 go test -count=1 -run '^TestAcc(DataSources|EphemeralKeyPair)$' -v .
```

Before running the data-source and discovery fixtures, install HAProxy,
configure and start it with a global resolver, and set explicit UPnP interfaces
while leaving UPnP and NAT-PMP disabled. The automated workflow does this through
[the acceptance setup tool](tools/acceptance-setup/). With the acceptance
credentials above and `PFSENSE_ACC_URL` set to an HTTPS loopback tunnel, run:

```sh
PFSENSE_ACC_DISPOSABLE=1 go run ./tools/acceptance-setup
```

The tool refuses an already enabled HAProxy service or existing resolvers.
It installs the HAProxy package if absent, polls installation for up to ten
minutes, and configures a test resolver using `localhost`. On the tested
appliance, changing HAProxy global settings clears its resolver list, so setup
sets global options first, then creates and verifies the resolver. It also
confirms that UPnP and NAT-PMP remain disabled. Use only a fresh disposable
appliance; setup deliberately changes its configuration and is not a recovery
or general-purpose configuration tool.

The WireGuard test refuses an appliance with existing tunnels or peers, changes
the global settings, and creates a tunnel and peer with generated test keys. It
also reads the tunnel's rendered configuration, which may contain a private key
in Terraform state. It does not test a VPN handshake. Terraform cannot reset
the global settings on destroy, and failed or interrupted operations can leave
untracked resources; always dispose of the appliance, including after a
successful test. The rendered configuration check compares the public key
derived from the rendered private key rather than requiring identical
private-key bytes.

The alias test uses a random alias name, refuses to modify an existing alias, and
attempts cleanup even after a failure, including when Terraform state is lost.
An interrupted process, an unavailable API, or a failed import or reload can
still leave changes behind. Inspect the reported alias and appliance
configuration if cleanup fails; dispose of the appliance afterwards.

The mDNS test requires a disposable appliance with mDNS disabled. It enables
the service, changes its reflection setting, imports the singleton and checks
that destroy disables it. This lifecycle passed on a disposable pfSense Plus
26.07.2 AWS instance:

```sh
TF_ACC=1 PFSENSE_ACC_DISPOSABLE=1 go test -count=1 -run '^TestAccMDNSLifecycle$' -v .
```

The firewall schedule test creates, updates, imports and destroys a randomly
named schedule. It requires an isolated disposable appliance. It passed with a
mock server and on a disposable pfSense Plus 26.07.2 AWS instance:

```sh
TF_ACC=1 PFSENSE_ACC_DISPOSABLE=1 go test -count=1 -run '^TestAccFirewallScheduleLifecycle$' -v .
```

The firewall limiter test creates a disabled limiter, updates and imports it,
then verifies its removal. It passed with a mock server and on a disposable
pfSense Plus 26.07.2 AWS instance. It does not exercise active traffic:

```sh
TF_ACC=1 PFSENSE_ACC_DISPOSABLE=1 go test -count=1 -run '^TestAccFirewallLimiterLifecycle$' -v .
```

The isolated lifecycle suite covers HAProxy resolvers, disabled PFlow exporters,
`other`-mode virtual IPs, and disabled NPT, one-to-one and port-forward NAT rules.
It checks state against fixture expectations and appliance identities, verifies
an empty plan, updates or replaces the object as appropriate, imports it, checks
out-of-band deletion, recreates it and verifies destruction. NPT and one-to-one
NAT changes must replace the resource because those APIs have no update
operation; other cases must update in place. HAProxy updates return a changed
ID, which must be retained in state and the mutable resource identity.
API-assigned firewall values omitted from update plans, such as schedule labels,
are retained in requests rather than discarded.

These lifecycles passed with mock servers and on a disposable pfSense Plus
26.07.2 AWS appliance. The HAProxy test needs the setup tool's configured
service and uses a separate randomly named resolver. The NAT fixtures use
documentation address ranges, remain disabled and create no associated filter
rule. PFlow remains disabled and targets loopback; the virtual IP uses `other`
mode rather than adding an interface address or advertising CARP. Active NAT,
flow export, DNS resolution through the test resolver and other virtual-IP
modes were not tested.

```sh
TF_ACC=1 PFSENSE_ACC_DISPOSABLE=1 go test -count=1 -run '^TestAccIsolatedLifecycles$' -v .
```

The ALTQ test refuses any existing root queue, creates a disabled WAN root,
updates its bandwidth, imports it, checks out-of-band deletion, recreates it
and verifies destruction. This passed with a mock server and on the same
disposable appliance. It does not verify active shaping or child queues.
In a direct root-create API probe, the request's child queue was not present
on readback; child-queue mutations therefore remain outside the live suite.
Failed or interrupted tests can leave configuration behind; dispose of the
appliance even after a successful run.

```sh
TF_ACC=1 PFSENSE_ACC_DISPOSABLE=1 go test -count=1 -run '^TestAccFirewallALTQLifecycle$' -v .
```

The successful expanded live suite covered 1,426 of 2,125 eligible provider
statements (67.10%), compared with 1,263 of 2,115 (59.71%) before this expansion.
This is live statement coverage, not Nexus operation coverage; it remains below
75%. Both measurements use the successful provider subprocess counters only,
without mock runs or failed diagnostic runs.

The discovery test queries the supported list resource types and checks the
mDNS and WireGuard settings identities. On the live appliance, discovery failed
because the HAProxy response before configuration omitted its resolver list and
firewall rules contained duplicate identifiers. HAProxy discovery now passes
with the setup tool's configured resolver. A subsequent trial confirmed that
four non-read-only WAN rules shared an identifier; firewall rule discovery
remains excluded pending Netgate assistance. Discovery still reports omitted
lists and ambiguous identities rather than assuming an omitted list is empty
or merging duplicate rule identities. The offline mock test exercises all list
resource types:

```sh
TF_ACC=1 PFSENSE_ACC_DISPOSABLE=1 go test -count=1 -run '^TestAccListResources$' -v ./internal/provider
```

### ☁️ Automated AWS acceptance

The [quality assurance CI workflow](.github/workflows/quality-assurance-ci.yaml)
runs acceptance for pushes to `main`. To run it on demand, select a branch of
this repository when dispatching the workflow and enable `run-acceptance`.
Both paths wait for the build, lint and test jobs to succeed before provisioning
a fresh pfSense Plus appliance and an SSM relay. If a prerequisite fails or is
skipped, acceptance is skipped. Pull requests run the offline suite only, and
acceptance is not a required pull request check. The single acceptance job runs
the selected branch's code with provisioning credentials, so only trusted
contributors must be allowed to modify and dispatch branches. The workflow does
not select code from forks.

A temporary GitHub Actions trial of the simplified manual workflow passed the
remaining live tests and produced a separate coverage artefact. For JSON-based
data sources, the test checks for valid, non-null JSON, not the contents of
every response or behaviour across appliance configurations. The automatic
`main` run initially passed acceptance and cleanup but failed Pages artefact
lookup. After separating badge preparation and deployment, a subsequent
`main` run passed acceptance, cleanup and badge deployment.

The appliance and relay have public addresses for outbound access, but their
security groups expose no public inbound ports. The
appliance accepts GUI and Nexus traffic only from the relay. The workflow
enables Nexus and adds a
relay-only WAN rule using GUI form automation, then runs the acceptance tests
over an SSM tunnel. Before testing, it runs the API-based setup tool to install
and configure HAProxy and explicitly configure disabled UPnP. Package repository
access is required; installation or configuration failures stop testing and
still trigger teardown. A rejected GUI login is retried twice, 45 seconds apart,
to allow the appliance to initialise its disposable password; other bootstrap
errors fail immediately. This GUI bootstrap is not a documented Netgate API and may
break when appliance versions change. It has passed local and temporary GitHub
Actions trials. A local disposable trial passed the complete selected live
suite with the new prerequisites, including the three re-enabled data sources
and HAProxy discovery. The updated setup step still needs a GitHub Actions run.
The IPsec widget, firewall rule discovery and unsupported firmware remain
excluded.

The workflow attempts immediate instance destruction, including after failure.
An independent AWS Lambda runs every 15 minutes and removes expired,
appropriately tagged instances, session documents and password parameters in
the dedicated acceptance namespace. Instances expire three hours after a run
starts. CloudWatch alarms report janitor errors or missing
invocations via SNS; confirm the subscription email and monitor the alarms.
Malformed or missing expiry and VPC tags trigger an error rather than deletion.
IAM termination permissions use the project and VPC tags; restrict who can
add or change these tags, and audit any other policies on the GitHub role.
The safeguard cannot guarantee a hard cost cap: AWS outages, altered tags,
permissions, failed notifications or an unavailable scheduler can leave
resources running. Monitor the account and configure AWS billing alerts.

The appliance's disposable password is generated by the runner. EC2 user data,
instance metadata, Terraform state and runner files may contain it; restrict
access to these and never upload them as artefacts. A hosted runner is required
so its temporary files are discarded. The appliance's self-signed certificates
are accepted only through loopback SSM tunnels. Keep IAM and repository secrets
away from untrusted code. The live job collects a separate provider-process
statement-coverage profile; it does not measure API or feature coverage.

#### One-time AWS foundation

Before deploying, review the [foundation](tests/acceptance/aws/foundation/)
Terraform plan and associated IAM policies. It creates a persistent VPC,
networking, relay IAM role, Lambda, EventBridge schedule, log group, SNS topic
and CloudWatch alarms, and adds a policy to the existing GitHub OIDC role.
These resources can incur charges even between runs. Keep foundation state
secure and durable; do not delete it after applying. The role's trust permits
the provisioning environment on branches of this repository via GitHub OIDC;
the configuration checks the trust policy before attaching its permissions.

Set the following Terraform environment variables for an AWS account and
region where the pfSense Plus Marketplace subscription is active:

- `TF_VAR_region`: AWS region.
- `TF_VAR_account_id`: the intended AWS account ID. The provider refuses to
  operate when the credentials belong to another account.
- `TF_VAR_vpc_cidr`: a dedicated IPv4 VPC CIDR with a `/16` to `/20` prefix.
- `TF_VAR_pfsense_ami`: subscribed pfSense Plus AMI ID in that region.
- `TF_VAR_relay_ami`: an SSM-capable Linux AMI ID in that region.
- `TF_VAR_alarm_email`: an address for the SNS alarm subscription.
- `TF_VAR_github_repository_id` and `TF_VAR_github_owner_id`: the immutable
  GitHub repository and owner IDs.
- Optionally `TF_VAR_github_role_name`: the existing role, defaulting to
  `acceptance-tests`.

Use an appropriately privileged operator identity, not the GitHub role:
Inherited AWS credential environment variables can override an AWS profile;
clear them or use an isolated environment, and verify the identity before
planning or applying. The account-ID guard is required in addition to this
check.

```sh
terraform -chdir=tests/acceptance/aws/foundation init
terraform -chdir=tests/acceptance/aws/foundation plan
terraform -chdir=tests/acceptance/aws/foundation apply
```

Confirm the SNS subscription from its email. Configure these GitHub repository
variables from the foundation outputs and the input values above:

| Variable | Value |
| --- | --- |
| `ACCEPTANCE_AWS_REGION` | `TF_VAR_region` |
| `ACCEPTANCE_AWS_ACCOUNT_ID` | `TF_VAR_account_id` |
| `ACCEPTANCE_VPC_ID` | `vpc_id` output |
| `ACCEPTANCE_SUBNET_ID` | `subnet_id` output |
| `ACCEPTANCE_FIREWALL_SECURITY_GROUP_ID` | `firewall_security_group_id` output |
| `ACCEPTANCE_RELAY_SECURITY_GROUP_ID` | `relay_security_group_id` output |
| `ACCEPTANCE_RELAY_INSTANCE_PROFILE` | `relay_instance_profile` output |
| `ACCEPTANCE_PFSENSE_AMI` | `TF_VAR_pfsense_ami` |
| `ACCEPTANCE_RELAY_AMI` | `TF_VAR_relay_ami` |

The `acceptance-provision` environment must permit the repository branches
that will run acceptance. Apply the foundation with
`TF_VAR_allow_legacy_main_trust=true`, back up the existing role trust outside
the repository, and set it to the `github_provisioning_trust_policy` output.
During the workflow rename, the trust permits both `Build and deploy` and
`Quality assurance CI` in the provisioning environment on any repository
branch. Update and verify the existing role's trust before merging the renamed
workflow; otherwise acceptance cannot assume the role. This intentionally
grants selected branch code the provisioning role's permissions; do not use it
for untrusted branches or forks. The default GitHub OIDC subject template is
sufficient.

Set the repository secret `ACCEPTANCE_AWS_ROLE_ARN` to the existing OIDC role
ARN. Keep the AMI variables consistent with the foundation IAM policy when
upgrading. A push to `main` then starts the workflow; missing configuration
causes a visible failure. Verify a successful live run, both normal and
scheduled cleanup, and alarms before relying on automation. A local trial
verified immediate appliance termination, scheduled relay termination, root
volume deletion and SNS test-message delivery.

<a name="acceptance-coverage"></a>

## 📚 Acceptance coverage by domain

These compact tables are the acceptance evidence inventory for the registered
provider types. The operation badges on individual reference pages link to the
corresponding rows. Lists share their managed resource's reference page, where
the **Discovery** badge describes list testing separately from its lifecycle.
Badge links use the GitHub inventory URL so they also work when reference pages
are published in the Terraform Registry.

**Evidence basis:** the successful local disposable pfSense Plus 26.07.2 AWS
trials reviewed on 2026-12-04 and the checked-in test assertions. These are
maintained evidence badges, not indicators of the latest CI run. Other appliance
versions remain unverified. No badge establishes production readiness, active
traffic behaviour, or complete field/branch coverage.

The inventory includes **15 resources, 71 data sources, 15 lists and one
ephemeral resource**, including blocked and untested operations.

#### 🗺️ Domain index

- [Firewall and NAT](#acceptance-domain-firewall)
- [Traffic shaping and flow export](#acceptance-domain-traffic)
- [Networking and interfaces](#acceptance-domain-interfaces)
- [Virtual interface types](#acceptance-domain-virtual-interfaces)
- [Gateways and routes](#acceptance-domain-routing)
- [DNS and mDNS](#acceptance-domain-dns)
- [Dynamic DNS](#acceptance-domain-dynamic-dns)
- [DHCP and router advertisements](#acceptance-domain-dhcp)
- [WireGuard](#acceptance-domain-wireguard)
- [Other VPNs](#acceptance-domain-other-vpns)
- [HAProxy](#acceptance-domain-haproxy)
- [Network services](#acceptance-domain-network-services)
- [System and monitoring](#acceptance-domain-system)

| Code | Badge status | Meaning |
| --- | --- | --- |
| V | 🟢 Live verified | The named operation and its fixture assertions passed live, within the stated scope. |
| L | 🟡 Limited verification | Live execution passed, but assertions are narrower: basic reads, query completion, or destroy without reset. |
| B | 🔴 Blocked | The case is excluded because of the documented API or appliance limitation. |
| N | ⚪ Not tested | This operation has no selected live acceptance case; mock evidence does not change this status. |
| P | 🔵 Replacement tested | A configuration change was tested as delete/create, not an in-place API update. |

In resource rows, **C / R / U / D / I** means Create / Read / Update / Delete /
Import. The scope column links to the relevant test or exclusion. A verified
destroy may disable a singleton rather than delete its configuration; the row
describes that distinction.

Most data-source reads assert valid, non-null JSON, not the contents of every
field or populated configurations. The aliases read only checks typed-list
decoding and permits null. The rendered WireGuard configuration additionally
checks key consistency. Successful empty list queries do not establish
populated discovery: the list test asserts result presence and fixed identity
only for the mDNS and WireGuard settings singletons. Configuration generation
is not exercised by these identity-only live queries.

**Recommended maintenance:** when adding a provider type or adding, changing,
or excluding tests, review its domain row, operation badges, evidence links,
prerequisites and limitations together. Start new operations at **N** until
live evidence supports another status. Keep tables grouped by domain and type;
note absent resource/list registrations instead of adding empty tables. This
is encouraged review work, not a new CI, commit, merge, or completion gate.

<a name="acceptance-domain-firewall"></a>

### 🔥 Firewall and NAT

#### 🧱 Resources

| Terraform type | C / R / U / D / I | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-resource-firewall-alias"></a>[pfsense_firewall_alias](docs/resources/firewall_alias.md) | V / V / V / V / V | Random alias; name/description and removal asserted; reload completion unverified. [Test/exclusion](acceptance_test.go). |
| <a name="acceptance-resource-firewall-nat-npt"></a>[pfsense_firewall_nat_npt](docs/resources/firewall_nat_npt.md) | V / V / P / V / V | Disabled rule; replacement and out-of-band deletion; no active translation. [Test/exclusion](isolated_acceptance_test.go). |
| <a name="acceptance-resource-firewall-nat-one-to-one"></a>[pfsense_firewall_nat_one_to_one](docs/resources/firewall_nat_one_to_one.md) | V / V / P / V / V | Disabled rule; replacement and out-of-band deletion; no active translation. [Test/exclusion](isolated_acceptance_test.go). |
| <a name="acceptance-resource-firewall-nat-port-forward"></a>[pfsense_firewall_nat_port_forward](docs/resources/firewall_nat_port_forward.md) | V / V / V / V / V | Disabled rule, no associated filter rule; out-of-band deletion; no active forwarding. [Test/exclusion](isolated_acceptance_test.go). |
| <a name="acceptance-resource-firewall-rule"></a>[pfsense_firewall_rule](docs/resources/firewall_rule.md) | N / N / N / N / N | Mock-tested only; no live lifecycle selected. Duplicate WAN IDs block list discovery. [Test/exclusion](internal/provider/firewall_resources/resource_bindings_test.go). |
| <a name="acceptance-resource-firewall-schedule"></a>[pfsense_firewall_schedule](docs/resources/firewall_schedule.md) | V / V / V / V / V | Named schedule with one time range; API-assigned label retained; reload completion unverified. [Test/exclusion](schedule_acceptance_test.go). |
| <a name="acceptance-resource-firewall-virtual-ip"></a>[pfsense_firewall_virtual_ip](docs/resources/firewall_virtual_ip.md) | V / V / V / V / V | `other` mode; out-of-band deletion; no address advertisement or CARP verification. [Test/exclusion](isolated_acceptance_test.go). |

#### 📖 Data sources

| Terraform type | Read | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-data-source-firewall-aliases"></a>[pfsense_firewall_aliases](docs/data-sources/firewall_aliases.md) | L | Typed-list decoding only; the test also permits null. Alias contents are not asserted. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-firewall-interfaces"></a>[pfsense_firewall_interfaces](docs/data-sources/firewall_interfaces.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-firewall-rules"></a>[pfsense_firewall_rules](docs/data-sources/firewall_rules.md) | L | WAN selected; basic JSON read, not unique rule identity verification. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-firewall-schedules"></a>[pfsense_firewall_schedules](docs/data-sources/firewall_schedules.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-firewall-nat-npt"></a>[pfsense_firewall_nat_npt](docs/data-sources/firewall_nat_npt.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-firewall-nat-one-to-one"></a>[pfsense_firewall_nat_one_to_one](docs/data-sources/firewall_nat_one_to_one.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-firewall-nat-port-forward"></a>[pfsense_firewall_nat_port_forward](docs/data-sources/firewall_nat_port_forward.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-firewall-nat-outbound"></a>[pfsense_firewall_nat_outbound](docs/data-sources/firewall_nat_outbound.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-firewall-virtual-ips"></a>[pfsense_firewall_virtual_ips](docs/data-sources/firewall_virtual_ips.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |

#### 🔎 Lists

| Terraform type | Discovery | Populated result asserted? | Scope and evidence |
| --- | --- | --- | --- |
| <a name="acceptance-list-firewall-alias"></a>[pfsense_firewall_alias](docs/resources/firewall_alias.md) | L | No | Query completion only; populated results and configuration generation not asserted. [Test/exclusion](internal/provider/list_resources_acceptance_test.go). |
| <a name="acceptance-list-firewall-nat-npt"></a>[pfsense_firewall_nat_npt](docs/resources/firewall_nat_npt.md) | L | No | Query completion only; populated results and configuration generation not asserted. [Test/exclusion](internal/provider/list_resources_acceptance_test.go). |
| <a name="acceptance-list-firewall-nat-one-to-one"></a>[pfsense_firewall_nat_one_to_one](docs/resources/firewall_nat_one_to_one.md) | L | No | Query completion only; populated results and configuration generation not asserted. [Test/exclusion](internal/provider/list_resources_acceptance_test.go). |
| <a name="acceptance-list-firewall-nat-port-forward"></a>[pfsense_firewall_nat_port_forward](docs/resources/firewall_nat_port_forward.md) | L | No | Query completion only; populated results and configuration generation not asserted. [Test/exclusion](internal/provider/list_resources_acceptance_test.go). |
| <a name="acceptance-list-firewall-rule"></a>[pfsense_firewall_rule](docs/resources/firewall_rule.md) | B | Not tested | Excluded: duplicate non-read-only WAN rule IDs prevent unambiguous discovery. [Test/exclusion](internal/provider/list_resources_acceptance_test.go). |
| <a name="acceptance-list-firewall-schedule"></a>[pfsense_firewall_schedule](docs/resources/firewall_schedule.md) | L | No | Query completion only; populated results and configuration generation not asserted. [Test/exclusion](internal/provider/list_resources_acceptance_test.go). |
| <a name="acceptance-list-firewall-virtual-ip"></a>[pfsense_firewall_virtual_ip](docs/resources/firewall_virtual_ip.md) | L | No | Query completion only; populated results and configuration generation not asserted. [Test/exclusion](internal/provider/list_resources_acceptance_test.go). |

<a name="acceptance-domain-traffic"></a>

### 📈 Traffic shaping and flow export

#### 🧱 Resources

| Terraform type | C / R / U / D / I | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-resource-firewall-altq"></a>[pfsense_firewall_altq](docs/resources/firewall_altq.md) | V / V / V / V / V | Disabled WAN root; bandwidth update and out-of-band deletion; no child queues or active shaping. [Test/exclusion](altq_acceptance_test.go). |
| <a name="acceptance-resource-firewall-limiter"></a>[pfsense_firewall_limiter](docs/resources/firewall_limiter.md) | V / V / V / V / V | Disabled limiter; bandwidth/state and removal asserted; no active traffic. [Test/exclusion](limiter_acceptance_test.go). |
| <a name="acceptance-resource-firewall-pflow-exporter"></a>[pfsense_firewall_pflow_exporter](docs/resources/firewall_pflow_exporter.md) | V / V / V / V / V | Disabled exporter targeting loopback; out-of-band deletion; no active flow export. [Test/exclusion](isolated_acceptance_test.go). |

#### 📖 Data sources

| Terraform type | Read | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-data-source-firewall-altq"></a>[pfsense_firewall_altq](docs/data-sources/firewall_altq.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-firewall-limiters"></a>[pfsense_firewall_limiters](docs/data-sources/firewall_limiters.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-firewall-traffic-shaper"></a>[pfsense_firewall_traffic_shaper](docs/data-sources/firewall_traffic_shaper.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-firewall-pflow"></a>[pfsense_firewall_pflow](docs/data-sources/firewall_pflow.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-queue-stats"></a>[pfsense_queue_stats](docs/data-sources/queue_stats.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |

#### 🔎 Lists

| Terraform type | Discovery | Populated result asserted? | Scope and evidence |
| --- | --- | --- | --- |
| <a name="acceptance-list-firewall-altq"></a>[pfsense_firewall_altq](docs/resources/firewall_altq.md) | L | No | Query completion only; populated results and configuration generation not asserted. [Test/exclusion](internal/provider/list_resources_acceptance_test.go). |
| <a name="acceptance-list-firewall-limiter"></a>[pfsense_firewall_limiter](docs/resources/firewall_limiter.md) | L | No | Query completion only; populated results and configuration generation not asserted. [Test/exclusion](internal/provider/list_resources_acceptance_test.go). |
| <a name="acceptance-list-firewall-pflow-exporter"></a>[pfsense_firewall_pflow_exporter](docs/resources/firewall_pflow_exporter.md) | L | No | Query completion only; populated results and configuration generation not asserted. [Test/exclusion](internal/provider/list_resources_acceptance_test.go). |

<a name="acceptance-domain-interfaces"></a>

### 🌐 Networking and interfaces

#### 🧱 Resources

None registered.

#### 📖 Data sources

| Terraform type | Read | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-data-source-interfaces"></a>[pfsense_interfaces](docs/data-sources/interfaces.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-interface-assignments"></a>[pfsense_interface_assignments](docs/data-sources/interface_assignments.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-host-interfaces"></a>[pfsense_host_interfaces](docs/data-sources/host_interfaces.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-interface-descriptors"></a>[pfsense_interface_descriptors](docs/data-sources/interface_descriptors.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-interface-groups"></a>[pfsense_interface_groups](docs/data-sources/interface_groups.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-interfaces-status"></a>[pfsense_interfaces_status](docs/data-sources/interfaces_status.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-interface-stats"></a>[pfsense_interface_stats](docs/data-sources/interface_stats.md) | L | WAN explicitly selected; omission failed on the single-interface appliance. Basic JSON read only. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-interface-widgets"></a>[pfsense_interface_widgets](docs/data-sources/interface_widgets.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-interface-statistics-widget"></a>[pfsense_interface_statistics_widget](docs/data-sources/interface_statistics_widget.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |

#### 🔎 Lists

None registered.

<a name="acceptance-domain-virtual-interfaces"></a>

### 🔗 Virtual interface types

#### 🧱 Resources

None registered.

#### 📖 Data sources

| Terraform type | Read | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-data-source-bridge-interfaces"></a>[pfsense_bridge_interfaces](docs/data-sources/bridge_interfaces.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-gif-interfaces"></a>[pfsense_gif_interfaces](docs/data-sources/gif_interfaces.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-gre-interfaces"></a>[pfsense_gre_interfaces](docs/data-sources/gre_interfaces.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-lagg-interfaces"></a>[pfsense_lagg_interfaces](docs/data-sources/lagg_interfaces.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-qinq-interfaces"></a>[pfsense_qinq_interfaces](docs/data-sources/qinq_interfaces.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-vlan-interfaces"></a>[pfsense_vlan_interfaces](docs/data-sources/vlan_interfaces.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-vxlan-interfaces"></a>[pfsense_vxlan_interfaces](docs/data-sources/vxlan_interfaces.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |

#### 🔎 Lists

None registered.

<a name="acceptance-domain-routing"></a>

### 🧭 Gateways and routes

#### 🧱 Resources

None registered.

#### 📖 Data sources

| Terraform type | Read | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-data-source-gateways"></a>[pfsense_gateways](docs/data-sources/gateways.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-gateway-groups"></a>[pfsense_gateway_groups](docs/data-sources/gateway_groups.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-gateway-priorities"></a>[pfsense_gateway_priorities](docs/data-sources/gateway_priorities.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-gateways-status"></a>[pfsense_gateways_status](docs/data-sources/gateways_status.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-static-routes"></a>[pfsense_static_routes](docs/data-sources/static_routes.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-routes-dirty-state"></a>[pfsense_routes_dirty_state](docs/data-sources/routes_dirty_state.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-ndp-table"></a>[pfsense_ndp_table](docs/data-sources/ndp_table.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |

#### 🔎 Lists

None registered.

<a name="acceptance-domain-dns"></a>

### 🔎 DNS and mDNS

#### 🧱 Resources

| Terraform type | C / R / U / D / I | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-resource-mdns"></a>[pfsense_mdns](docs/resources/mdns.md) | V / V / V / V / V | Enable/reflection asserted; destroy disables the singleton. No service-traffic verification. [Test/exclusion](mdns_acceptance_test.go). |

#### 📖 Data sources

| Terraform type | Read | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-data-source-dns-forwarder"></a>[pfsense_dns_forwarder](docs/data-sources/dns_forwarder.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-dns-resolver"></a>[pfsense_dns_resolver](docs/data-sources/dns_resolver.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-dns-resolver-status"></a>[pfsense_dns_resolver_status](docs/data-sources/dns_resolver_status.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-dns-lookup"></a>[pfsense_dns_lookup](docs/data-sources/dns_lookup.md) | L | `localhost` requested; basic JSON read, not external DNS resolution. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-coredns"></a>[pfsense_coredns](docs/data-sources/coredns.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-coredns-easy-setup"></a>[pfsense_coredns_easy_setup](docs/data-sources/coredns_easy_setup.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-mdns"></a>[pfsense_mdns](docs/data-sources/mdns.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-mdns-stats"></a>[pfsense_mdns_stats](docs/data-sources/mdns_stats.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-mdns-browse"></a>[pfsense_mdns_browse](docs/data-sources/mdns_browse.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |

#### 🔎 Lists

| Terraform type | Discovery | Populated result asserted? | Scope and evidence |
| --- | --- | --- | --- |
| <a name="acceptance-list-mdns"></a>[pfsense_mdns](docs/resources/mdns.md) | V | Yes: singleton identity | Populated singleton required; `id = mdns` asserted. Configuration generation not tested. [Test/exclusion](internal/provider/list_resources_acceptance_test.go). |

<a name="acceptance-domain-dynamic-dns"></a>

### 🔄 Dynamic DNS

#### 🧱 Resources

None registered.

#### 📖 Data sources

| Terraform type | Read | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-data-source-dynamic-dns"></a>[pfsense_dynamic_dns](docs/data-sources/dynamic_dns.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-dynamic-dns-check-ip"></a>[pfsense_dynamic_dns_check_ip](docs/data-sources/dynamic_dns_check_ip.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-dynamic-dns-rfc"></a>[pfsense_dynamic_dns_rfc](docs/data-sources/dynamic_dns_rfc.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |

#### 🔎 Lists

None registered.

<a name="acceptance-domain-dhcp"></a>

### 📬 DHCP and router advertisements

#### 🧱 Resources

None registered.

#### 📖 Data sources

| Terraform type | Read | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-data-source-dhcp-leases"></a>[pfsense_dhcp_leases](docs/data-sources/dhcp_leases.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-dhcpv4-relay"></a>[pfsense_dhcpv4_relay](docs/data-sources/dhcpv4_relay.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-dhcpv6-relay"></a>[pfsense_dhcpv6_relay](docs/data-sources/dhcpv6_relay.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-router-advertisements"></a>[pfsense_router_advertisements](docs/data-sources/router_advertisements.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |

#### 🔎 Lists

None registered.

<a name="acceptance-domain-wireguard"></a>

### 🔐 WireGuard

#### 🧱 Resources

| Terraform type | C / R / U / D / I | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-resource-wireguard-settings"></a>[pfsense_wireguard_settings](docs/resources/wireguard_settings.md) | V / V / N / L / N | Enable/read asserted. Settings update/import not exercised; destroy relinquishes state without reset. [Test/exclusion](wireguard_acceptance_test.go). |
| <a name="acceptance-resource-wireguard-tunnel"></a>[pfsense_wireguard_tunnel](docs/resources/wireguard_tunnel.md) | V / V / V / V / V | Name/description and rendered key consistency asserted; no VPN handshake. [Test/exclusion](wireguard_acceptance_test.go). |
| <a name="acceptance-resource-wireguard-peer"></a>[pfsense_wireguard_peer](docs/resources/wireguard_peer.md) | V / V / V / V / V | Public key/description and removal asserted; no VPN handshake. [Test/exclusion](wireguard_acceptance_test.go). |

#### 📖 Data sources

| Terraform type | Read | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-data-source-wireguard-config"></a>[pfsense_wireguard_config](docs/data-sources/wireguard_config.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-wireguard-status"></a>[pfsense_wireguard_status](docs/data-sources/wireguard_status.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-wireguard-tunnel-conf"></a>[pfsense_wireguard_tunnel_conf](docs/data-sources/wireguard_tunnel_conf.md) | L | Existing test tunnel required; rendered private key must derive the tunnel public key. Other fields not asserted. [Test/exclusion](wireguard_acceptance_test.go). |

#### 🔎 Lists

| Terraform type | Discovery | Populated result asserted? | Scope and evidence |
| --- | --- | --- | --- |
| <a name="acceptance-list-wireguard-settings"></a>[pfsense_wireguard_settings](docs/resources/wireguard_settings.md) | V | Yes: singleton identity | Populated singleton required; `id = wireguard` asserted. Configuration generation not tested. [Test/exclusion](internal/provider/list_resources_acceptance_test.go). |
| <a name="acceptance-list-wireguard-tunnel"></a>[pfsense_wireguard_tunnel](docs/resources/wireguard_tunnel.md) | L | No | Query completion only; populated results and configuration generation not asserted. [Test/exclusion](internal/provider/list_resources_acceptance_test.go). |
| <a name="acceptance-list-wireguard-peer"></a>[pfsense_wireguard_peer](docs/resources/wireguard_peer.md) | L | No | Query completion only; populated results and configuration generation not asserted. [Test/exclusion](internal/provider/list_resources_acceptance_test.go). |

#### 🗝️ Ephemeral resources

| Terraform type | Generate | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-ephemeral-resource-wireguard-key-pair"></a>[pfsense_wireguard_key_pair](docs/ephemeral-resources/wireguard_key_pair.md) | V | Base64/X25519 key consistency and absence of the ephemeral resource from state asserted; other returned fields not asserted. [Test/exclusion](ephemeral_acceptance_test.go). |

<a name="acceptance-domain-other-vpns"></a>

### 🛡️ Other VPNs

#### 🧱 Resources

None registered.

#### 📖 Data sources

| Terraform type | Read | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-data-source-openvpn-status"></a>[pfsense_openvpn_status](docs/data-sources/openvpn_status.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-ipsec-widget"></a>[pfsense_ipsec_widget](docs/data-sources/ipsec_widget.md) | B | Excluded: Nexus cannot decode `connected.p1`; requires Netgate assistance. [Test/exclusion](acceptance_data_sources_test.go). |

#### 🔎 Lists

None registered.

<a name="acceptance-domain-haproxy"></a>

### ⚖️ HAProxy

#### 🧱 Resources

| Terraform type | C / R / U / D / I | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-resource-haproxy-resolver"></a>[pfsense_haproxy_resolver](docs/resources/haproxy_resolver.md) | V / V / V / V / V | Configured HAProxy required; changed IDs and out-of-band deletion asserted; no DNS traffic verification. [Test/exclusion](isolated_acceptance_test.go). |

#### 📖 Data sources

| Terraform type | Read | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-data-source-haproxy-resolvers"></a>[pfsense_haproxy_resolvers](docs/data-sources/haproxy_resolvers.md) | L | Configured HAProxy resolver required; basic JSON read only. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-haproxy-resolver-stats"></a>[pfsense_haproxy_resolver_stats](docs/data-sources/haproxy_resolver_stats.md) | L | HAProxy installed/configured by setup; basic JSON read only. [Test/exclusion](acceptance_data_sources_test.go). |

#### 🔎 Lists

| Terraform type | Discovery | Populated result asserted? | Scope and evidence |
| --- | --- | --- | --- |
| <a name="acceptance-list-haproxy-resolver"></a>[pfsense_haproxy_resolver](docs/resources/haproxy_resolver.md) | L | No | Setup creates a resolver, but the query test only requires completion, not a populated result. [Test/exclusion](internal/provider/list_resources_acceptance_test.go). |

<a name="acceptance-domain-network-services"></a>

### 📡 Network services

#### 🧱 Resources

None registered.

#### 📖 Data sources

| Terraform type | Read | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-data-source-igmp-proxies"></a>[pfsense_igmp_proxies](docs/data-sources/igmp_proxies.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-upnp-config"></a>[pfsense_upnp_config](docs/data-sources/upnp_config.md) | L | Explicit WAN interfaces; UPnP/NAT-PMP disabled by setup. Basic JSON read only. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-upnp-status"></a>[pfsense_upnp_status](docs/data-sources/upnp_status.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |

#### 🔎 Lists

None registered.

<a name="acceptance-domain-system"></a>

### 🖥️ System and monitoring

#### 🧱 Resources

None registered.

#### 📖 Data sources

| Terraform type | Read | Scope and evidence |
| --- | --- | --- |
| <a name="acceptance-data-source-system-status"></a>[pfsense_system_status](docs/data-sources/system_status.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-system-summary"></a>[pfsense_system_summary](docs/data-sources/system_summary.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-services-status"></a>[pfsense_services_status](docs/data-sources/services_status.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-service-watchdog"></a>[pfsense_service_watchdog](docs/data-sources/service_watchdog.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-certificate-options"></a>[pfsense_certificate_options](docs/data-sources/certificate_options.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-dirty-subsystems"></a>[pfsense_dirty_subsystems](docs/data-sources/dirty_subsystems.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-monitoring-datasets"></a>[pfsense_monitoring_datasets](docs/data-sources/monitoring_datasets.md) | L | Basic read only; valid, non-null JSON. [Test/exclusion](acceptance_data_sources_test.go). |
| <a name="acceptance-data-source-firmware-info"></a>[pfsense_firmware_info](docs/data-sources/firmware_info.md) | B | Excluded: firmware information is unavailable for the AWS appliance's hardware model. [Test/exclusion](acceptance_data_sources_test.go). |

#### 🔎 Lists

None registered.

## 📦 Testing release automation

The local release-script regression tests use temporary Git repositories and do
not push tags to GitHub or create releases:

```sh
node --test scripts/check-automation.test.ts
```

They cover selection of the current `main` commit, tag creation, same-run
retries, invalid input, conflicting tags, a changed `main`, and remote errors.
These tests do not exercise GitHub Actions permissions, signing, GoReleaser
uploads, or draft publication. The updated automatic-tagging workflow still
requires an end-to-end GitHub Actions run after it reaches `main`; see
[README.md](README.md#-preparing-a-release) for the release procedure.
