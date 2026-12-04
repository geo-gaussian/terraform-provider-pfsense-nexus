# 🧭 pfsense_firewall_nat_port_forward (Resource)

[![Create: Live verified](https://img.shields.io/badge/Create-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-nat-port-forward)
[![Read: Live verified](https://img.shields.io/badge/Read-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-nat-port-forward)
[![Update: Live verified](https://img.shields.io/badge/Update-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-nat-port-forward)
[![Delete: Live verified](https://img.shields.io/badge/Delete-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-nat-port-forward)
[![Import: Live verified](https://img.shields.io/badge/Import-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-nat-port-forward)
[![Discovery: Limited verification](https://img.shields.io/badge/Discovery-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-list-firewall-nat-port-forward)

Manages a port-forward NAT rule.

!> Experimental: a disabled-rule lifecycle without an associated filter rule,
including in-place update, import and out-of-band deletion, passed on a disposable
pfSense Plus 26.07.2 AWS appliance. Active forwarding, filter reload completion
and compatibility with other appliance versions remain unverified.

## 🧪 Example Usage

```terraform
resource "pfsense_firewall_nat_port_forward" "https" {
  interface = "wan"
  protocol  = "tcp"
  disabled  = true
  filter_rule_association = ""
  source = {
    type = "any"
  }
  destination = {
    address = "192.0.2.20/32"
    type    = "address"
    port    = "443"
  }
  target = {
    address = "192.0.2.10"
    type    = "address"
    port    = "443"
  }
  descr = "HTTPS service"
}
```

## ⚙️ Argument Reference

- `id` (Optional, Computed) API rule identifier; changing it replaces the
  resource.
- `interface`, `protocol`, and `ipprotocol` (Optional) Rule interface and
  protocol selectors.
- `source`, `destination`, and `target` (Optional) Address objects with
  `address`, `type`, `port`, and `not` fields.
- `descr` (Optional) Rule description.
- `disabled`, `nordr`, and `nosync` (Optional) Rule flags.
- `filter_rule_association` and `natreflection` (Optional) NAT behaviour
  settings.

The API response may include the associated filter-rule ID and audit timestamps;
these are populated from the API. Changes initiate a firewall filter reload but
do not confirm completion.

## 📥 Import

Import by API rule ID:

```shell
terraform import pfsense_firewall_nat_port_forward.https 12345
```
