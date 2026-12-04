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
that job to pass before merging.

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

## 🖥️ Live acceptance tests

The opt-in alias and WireGuard tests exercise create, refresh, update, import
and destroy through Terraform against a Nexus appliance. They check Terraform
state and verify that the managed objects are absent after destruction. Both
harnesses also run against mock servers in the offline suite. The alias test
passed on a disposable pfSense Plus 26.07.2 AWS instance.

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
unavailable for its hardware model. Its successful live behaviour is not
verified; the other data sources remain in the acceptance fixture.

```sh
TF_ACC=1 PFSENSE_ACC_DISPOSABLE=1 go test -count=1 -run '^TestAcc(DataSources|EphemeralKeyPair)$' -v .
```

The ephemeral key-pair test passed on a disposable pfSense Plus 26.07.2 AWS
instance. On the same trial, four other read-only data sources returned HTTP
400: HAProxy was not running; interface statistics and UPnP configuration
reported missing interfaces; and the IPsec widget reported an API-side JSON
decoding error. These failures remain unresolved.

The WireGuard test refuses an appliance with existing tunnels or peers, changes
the global settings, and creates a tunnel and peer with generated test keys. It
also reads the tunnel's rendered configuration, which may contain a private key
in Terraform state. It does not test a VPN handshake. Terraform cannot reset
the global settings on destroy, and failed or interrupted operations can leave
untracked resources; always dispose of the appliance, including after a
successful test. The lifecycle and tunnel configuration data-source check
passed on a disposable pfSense Plus 26.07.2 AWS instance. The check compares
the public key derived from the rendered private key rather than requiring
identical private-key bytes.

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

The discovery test queries all registered list resource types and checks the
mDNS and WireGuard settings identities. On the live appliance, discovery failed
because the HAProxy response omitted its resolver list and firewall rules
contained duplicate identifiers. A subsequent trial confirmed that four
non-read-only WAN rules shared an identifier. These failures remain unresolved;
discovery deliberately reports them rather than assuming an omitted list is
empty or merging ambiguous rule identities:

```sh
TF_ACC=1 PFSENSE_ACC_DISPOSABLE=1 go test -count=1 -run '^TestAccListResources$' -v ./internal/provider
```

### ☁️ Automated AWS acceptance

The [build and deploy workflow](.github/workflows/build-and-deploy.yaml)
provisions a fresh pfSense Plus appliance and an SSM relay for each push to
`main`. The proposed manual workflow is dispatched from `main` with
`run-acceptance` enabled and a `target-branch`; an optional
`target-repository` selects an accessible fork. Pull requests otherwise run
the offline suite only, and acceptance is not a required pull request check.
A temporary GitHub Actions branch trial verified trusted provisioning and
isolated branch execution, but its acceptance tests failed on the live API
responses described above. The production manual dispatch and automatic
`main` run still require verification after deployment.
Do not enable the custom OIDC template until the trusted workflow is deployed
to `main` and the migration checks below pass.

The appliance and relay have public addresses for outbound access, but their
security groups expose no public inbound ports. The
appliance accepts GUI and Nexus traffic only from the relay. The workflow
enables Nexus and adds a
relay-only WAN rule using GUI form automation, then runs the acceptance tests
over an SSM tunnel. A rejected GUI login is retried twice, 45 seconds apart,
to allow the appliance to initialise its disposable password; other bootstrap
errors fail immediately. This GUI bootstrap is not a documented Netgate API and may
break when appliance versions change. It has passed local and temporary GitHub
Actions trials. The expanded test selection currently fails on the appliance
responses described above; do not treat the acceptance suite as passing.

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
away from untrusted code. Live provider-process coverage is not collected.

#### One-time AWS foundation

Before deploying, review the [foundation](tests/acceptance/aws/foundation/)
Terraform plan and associated IAM policies. It creates a persistent VPC,
networking, relay IAM role, Lambda, EventBridge schedule, log group, SNS topic
and CloudWatch alarms, and adds a policy to the existing GitHub OIDC role.
These resources can incur charges even between runs. Keep foundation state
secure and durable; do not delete it after applying. The role's trust must
allow only this repository's `main` branch via GitHub OIDC; the configuration
checks the trust policy before attaching its permissions.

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
| `ACCEPTANCE_BRANCH_ROLE_ARN` | `branch_role_arn` output |

Manual branch runs use a separate restricted role, a run-specific GitHub OIDC
subject, an SSM document with a fixed Nexus destination and a tagged encrypted
password parameter. The provisioning and cleanup jobs use the
`acceptance-provision` GitHub environment; branch code must never run there.
The existing provisioning role trust must be migrated before deploying this
workflow, or automatic `main` acceptance will fail. The foundation emits a
`github_provisioning_trust_policy` output for the migration and provides the
proposed [OIDC subject template](tests/acceptance/aws/foundation/oidc-subject.json).
Keep the legacy trust during migration, and remove it only after the new
environment trust and subject template have been verified.

For the migration, use the following order:

1. Apply the foundation with `TF_VAR_allow_legacy_main_trust=true`. Set the
  existing role's trust to the `github_provisioning_trust_policy` output.
  Keep the original trust backed up outside the repository. Restrict the
  `acceptance-provision` environment to `main` and do not add an approval
  requirement, so automatic pushes remain unattended.
2. Deploy the workflow to `main`. The transitional trust permits the
  environment-bound automatic job with the default OIDC template. Manual
  provisioning refuses to run until it verifies the run-specific subject.
3. Confirm that all other repository OIDC integrations can use the custom
  subject, then install the proposed template:

  ```sh
  gh api --method PUT repos/geo-gaussian/terraform-provider-pfsense-nexus/actions/oidc/customization/sub \
    --input tests/acceptance/aws/foundation/oidc-subject.json
  ```

4. Verify a `main` push and a manual branch run, including failure and
  cleanup. Reapply the foundation with `TF_VAR_allow_legacy_main_trust=false`,
  then update the existing role's trust from the resulting policy output.
  Keep the legacy trust disabled after migration.

The role policy passed AWS IAM syntax checks. Temporary GitHub OIDC probes
confirmed that a matching subject can read its tagged parameter and forward
traffic through its relay and document. A different subject, another relay,
another document and the generic remote-forwarding document were denied; an
attempt to override the fixed destination was rejected. An environment-bound
role was available to its trusted job but not to an environment-free job.
Temporary probe resources and configuration were removed. A live invocation
of the updated janitor also removed an expired session document and parameter.
The complete workflow, concurrent runs and cancellation still require
end-to-end validation.

Set the repository secret `ACCEPTANCE_AWS_ROLE_ARN` to the existing OIDC role
ARN. Keep the AMI variables consistent with the foundation IAM policy when
upgrading. A push to `main` then starts the workflow; missing configuration
causes a visible failure. Verify a successful live run, both normal and
scheduled cleanup, and alarms before relying on automation. A local trial
verified immediate appliance termination, scheduled relay termination, root
volume deletion and SNS test-message delivery. The main-branch workflow itself
has not yet undergone that end-to-end verification.
