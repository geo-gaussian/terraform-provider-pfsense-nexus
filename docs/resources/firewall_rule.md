# 🧭 pfsense_firewall_rule (Resource)

[![Create: Not tested](https://img.shields.io/badge/Create-Not_tested-lightgrey)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-rule)
[![Read: Not tested](https://img.shields.io/badge/Read-Not_tested-lightgrey)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-rule)
[![Update: Not tested](https://img.shields.io/badge/Update-Not_tested-lightgrey)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-rule)
[![Delete: Not tested](https://img.shields.io/badge/Delete-Not_tested-lightgrey)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-rule)
[![Import: Not tested](https://img.shields.io/badge/Import-Not_tested-lightgrey)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-rule)
[![Discovery: Blocked](https://img.shields.io/badge/Discovery-Blocked-red)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-list-firewall-rule)

Manages a firewall filter rule on an interface.

!> Experimental: mutations and reloads have only been tested against mock
servers. Appliance behaviour and compatibility remain unverified.

## 🧪 Example Usage

```terraform
resource "pfsense_firewall_rule" "https" {
  interface  = "lan"
  type       = "pass"
  ipprotocol = "inet"
  protocol   = "tcp"
  descr      = "Allow HTTPS to service"
  source = {
    any = true
  }
  destination = {
    address = "192.0.2.10"
    port    = "443"
  }
}
```

## ⚙️ Argument Reference

- `id` (Optional, Computed) API rule identifier.
- `interface` (Required) Interface containing the rule. Changing the interface
  replaces the resource.
- `type`, `ipprotocol`, `protocol`, `direction`, `gateway`, and `sched`
  (Optional) Rule action and matching settings.
- `source` and `destination` (Optional) Address/port objects; use `any`,
  `address`, `network`, `port`, `not`, or `alias_id` as appropriate.
- `descr` (Optional) Rule description.
- Other optional fields support the API's logging, state, TCP flags, tagging,
  limits, queue, limiter, and NAT options.

The API rule model is exposed as typed Terraform attributes. API-generated
labels, state counters, and audit timestamps are not configurable. Imports use
`interface/id`, for example `lan/12345`. Mutations initiate a firewall filter
reload but do not confirm completion.

## 📥 Import

```shell
terraform import pfsense_firewall_rule.https lan/12345
```
