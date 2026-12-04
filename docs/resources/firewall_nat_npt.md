# 🧭 pfsense_firewall_nat_npt (Resource)

[![Create: Live verified](https://img.shields.io/badge/Create-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-nat-npt)
[![Read: Live verified](https://img.shields.io/badge/Read-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-nat-npt)
[![Update: Replacement tested](https://img.shields.io/badge/Update-Replacement_tested-blue)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-nat-npt)
[![Delete: Live verified](https://img.shields.io/badge/Delete-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-nat-npt)
[![Import: Live verified](https://img.shields.io/badge/Import-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-nat-npt)
[![Discovery: Limited verification](https://img.shields.io/badge/Discovery-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-list-firewall-nat-npt)

Manages an IPv6 Network Prefix Translation (NPT) rule.

!> Experimental: a disabled-rule lifecycle, including replacement, import and
out-of-band deletion, passed on a disposable pfSense Plus 26.07.2 AWS appliance.
Active translation, filter reload completion and compatibility with other
appliance versions remain unverified.

## 🧪 Example Usage

```terraform
resource "pfsense_firewall_nat_npt" "example" {
  interface = "wan"
  disabled  = true
  source = {
    address = "2001:db8:1::/64"
  }
  destination = {
    address = "2001:db8:2::/64"
    type    = "prefix"
  }
  descr = "NPT example"
}
```

## ⚙️ Argument Reference

- `id` (Optional, Computed) API rule identifier; changing it replaces the
  resource.
- `interface` (Optional) Firewall interface.
- `source` and `destination` (Optional) Address objects with `address`,
  `type`, and `not` fields.
- `descr` (Optional) Rule description.
- `disabled` (Optional) Whether the rule is disabled.

This API has no update operation, so changes replace the resource. The provider
initiates a firewall filter reload after mutations but does not wait for
completion.

## 📥 Import

Import by API rule ID:

```shell
terraform import pfsense_firewall_nat_npt.example 12345
```
