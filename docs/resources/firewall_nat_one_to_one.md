# 🧭 pfsense_firewall_nat_one_to_one (Resource)

[![Create: Live verified](https://img.shields.io/badge/Create-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-nat-one-to-one)
[![Read: Live verified](https://img.shields.io/badge/Read-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-nat-one-to-one)
[![Update: Replacement tested](https://img.shields.io/badge/Update-Replacement_tested-blue)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-nat-one-to-one)
[![Delete: Live verified](https://img.shields.io/badge/Delete-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-nat-one-to-one)
[![Import: Live verified](https://img.shields.io/badge/Import-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-nat-one-to-one)
[![Discovery: Limited verification](https://img.shields.io/badge/Discovery-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-list-firewall-nat-one-to-one)

Manages a one-to-one NAT rule.

!> Experimental: a disabled-rule lifecycle, including replacement, import and
out-of-band deletion, passed on a disposable pfSense Plus 26.07.2 AWS appliance.
Active translation, filter reload completion and compatibility with other
appliance versions remain unverified.

## 🧪 Example Usage

```terraform
resource "pfsense_firewall_nat_one_to_one" "example" {
  interface = "wan"
  disabled  = true
  external = {
    address = "198.51.100.10"
    type    = "address"
  }
  source = {
    address = "192.0.2.10/32"
    type    = "address"
  }
  destination = {
    type = "any"
  }
  descr = "One-to-one NAT example"
}
```

## ⚙️ Argument Reference

- `id` (Optional, Computed) API rule identifier; changing it replaces the
  resource.
- `interface` (Optional) Firewall interface.
- `external`, `destination`, and `source` (Optional) Address objects with
  `address`, `type`, `port`, and `not` fields.
- `descr` (Optional) Rule description.
- `disabled` and `nobinat` (Optional) Rule flags.
- `ipprotocol` (Optional) IP protocol.

This API has no update operation, so changes replace the resource. The provider
initiates a firewall filter reload after mutations but does not wait for
completion.

## 📥 Import

Import by API rule ID:

```shell
terraform import pfsense_firewall_nat_one_to_one.example 12345
```
