# 🔧 pfsense_mdns (Resource)

[![Create: Live verified](https://img.shields.io/badge/Create-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-mdns)
[![Read: Live verified](https://img.shields.io/badge/Read-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-mdns)
[![Update: Live verified](https://img.shields.io/badge/Update-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-mdns)
[![Delete: Live verified](https://img.shields.io/badge/Delete-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-mdns)
[![Import: Live verified](https://img.shields.io/badge/Import-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-mdns)
[![Discovery: Live verified](https://img.shields.io/badge/Discovery-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-list-mdns)

Manages the global multicast DNS service configuration.

!> The mDNS lifecycle passed on a disposable pfSense Plus 26.07.2 AWS
appliance. Compatibility with other appliance versions remains unverified.

## 🧪 Example Usage

```terraform
resource "pfsense_mdns" "global" {
  enable             = true
  include_interfaces = ["lan"]
  reflection         = false
}
```

## ⚙️ Argument Reference

- `enable` (Optional) Enable the service.
- `carp_vip_intf` (Optional) CARP interface used for high availability.
- `include_interfaces` (Optional) Interfaces on which to listen.
- `exclude_interfaces` (Optional) Interfaces excluded from listening.
- `disable_ipv4`, `disable_ipv6` (Optional) Disable the relevant IP version.
- `reflection` (Optional) Reflect multicast DNS across networks.
- `publish` (Optional) Publishing options: `enable`, `addresses`, `hostinfo`,
  `workstation`, `domain`, `custom_hostname`, `custom_domain`,
  `aaaa_over_ipv4` and `a_over_ipv6`.
- `id` (Computed) Singleton identifier.

Destroy disables the service while retaining its other settings. Updates read
the current configuration first; concurrent writers may still overwrite one
another because requests are not locked across Terraform processes.

## 📥 Import

```shell
terraform import pfsense_mdns.global mdns
```
