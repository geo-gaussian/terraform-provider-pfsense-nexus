# 🔧 pfsense_wireguard_settings (Resource)

[![Create: Live verified](https://img.shields.io/badge/Create-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-wireguard-settings)
[![Read: Live verified](https://img.shields.io/badge/Read-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-wireguard-settings)
[![Update: Not tested](https://img.shields.io/badge/Update-Not_tested-lightgrey)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-wireguard-settings)
[![Delete: Limited verification](https://img.shields.io/badge/Delete-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-wireguard-settings)
[![Import: Not tested](https://img.shields.io/badge/Import-Not_tested-lightgrey)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-wireguard-settings)
[![Discovery: Live verified](https://img.shields.io/badge/Discovery-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-list-wireguard-settings)

Manages the global WireGuard settings singleton.

!> The live fixture creates settings with `enable = true` and checks the enabled
state on one disposable pfSense Plus 26.07.2 AWS instance. Settings update and
import are not exercised by that fixture. Destroy only relinquishes management,
without an API reset. Other appliance versions and a VPN handshake remain
unverified.

## 🧪 Example Usage

```terraform
resource "pfsense_wireguard_settings" "global" {
  enable          = true
  keep_conf       = true
  interface_group = "all"
  hide_secrets    = true
  hide_peers      = false
}
```

## ⚙️ Argument Reference

- `enable` (Optional) Enable WireGuard.
- `keep_conf` (Optional) Keep the generated configuration.
- `resolve_interval` (Optional) DNS resolution interval.
- `resolve_interval_track` (Optional) Track DNS resolution intervals.
- `interface_group` (Optional) Interface group: `all`, `unassigned`, or `none`.
- `hide_secrets` (Optional) Hide secrets in generated configuration.
- `hide_peers` (Optional) Hide peer configuration.
- `id` (Computed) Singleton identifier.

The API has no operation to delete global settings. Destroying this Terraform
resource only relinquishes management; it does not reset or disable the
firewall's settings.

## 📥 Import

Import the singleton using its fixed ID:

```shell
terraform import pfsense_wireguard_settings.global wireguard
```
