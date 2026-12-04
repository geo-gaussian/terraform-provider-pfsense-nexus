# 🧭 pfsense_firewall_virtual_ip (Resource)

[![Create: Live verified](https://img.shields.io/badge/Create-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-virtual-ip)
[![Read: Live verified](https://img.shields.io/badge/Read-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-virtual-ip)
[![Update: Live verified](https://img.shields.io/badge/Update-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-virtual-ip)
[![Delete: Live verified](https://img.shields.io/badge/Delete-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-virtual-ip)
[![Import: Live verified](https://img.shields.io/badge/Import-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-virtual-ip)
[![Discovery: Limited verification](https://img.shields.io/badge/Discovery-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-list-firewall-virtual-ip)

Manages a firewall virtual IP.

!> Experimental: an `other`-mode lifecycle, including in-place update, import
and out-of-band deletion, passed on a disposable pfSense Plus 26.07.2 AWS
appliance. Other modes, address advertisement, filter reload completion and
compatibility with other appliance versions remain unverified.

## 🧪 Example Usage

```terraform
resource "pfsense_firewall_virtual_ip" "service" {
  mode      = "ipalias"
  interface = "wan"
  subnet    = "198.51.100.20/32"
  descr     = "Service address"
}
```

## ⚙️ Argument Reference

- `id` (Optional, Computed) API virtual-IP identifier; changing it replaces
  the resource.
- `mode`, `interface`, `subnet`, and `descr` (Optional) Virtual-IP type,
  interface, address, and description.
- `vhid`, `advskew`, `advbase`, `carp_mode`, and `carp_peer` (Optional) CARP
  settings.
- `uniqid` (Optional) API uniqueness identifier.
- `password` and `password_confirm` (Optional, Sensitive) CARP password values.
  If the API omits them or returns empty values on read, the provider retains
  the existing state values. Protect Terraform state and saved plans.

Mutations initiate a firewall filter reload but do not confirm completion.

## 📥 Import

Import by API virtual-IP ID:

```shell
terraform import pfsense_firewall_virtual_ip.service 12345
```
