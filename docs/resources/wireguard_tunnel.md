# 🔐 pfsense_wireguard_tunnel (Resource)

[![Create: Live verified](https://img.shields.io/badge/Create-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-wireguard-tunnel)
[![Read: Live verified](https://img.shields.io/badge/Read-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-wireguard-tunnel)
[![Update: Live verified](https://img.shields.io/badge/Update-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-wireguard-tunnel)
[![Delete: Live verified](https://img.shields.io/badge/Delete-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-wireguard-tunnel)
[![Import: Live verified](https://img.shields.io/badge/Import-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-wireguard-tunnel)
[![Discovery: Limited verification](https://img.shields.io/badge/Discovery-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-list-wireguard-tunnel)

Manages a WireGuard tunnel.

!> Tunnel creation, refresh, update, import and deletion have been tested on
one disposable pfSense Plus 26.07.2 AWS instance. VPN traffic and compatibility
with other appliances remain unverified.

## 🧪 Example Usage

```terraform
variable "wireguard_private_key" {
  type      = string
  sensitive = true
}

variable "wireguard_public_key" {
  type = string
}

resource "pfsense_wireguard_tunnel" "site" {
  name       = "tun_wg0"
  privatekey = var.wireguard_private_key
  publickey  = var.wireguard_public_key
  enabled    = true
  listenport = 51820
  addresses  = [{ address = "10.0.0.1/24" }]
}
```

## ⚙️ Argument Reference

- `name` (Required) Tunnel name. Changing it replaces the resource.
  On the tested appliance, creating `wg0` produced `tun_wg0` and the provider
  could not verify the write. Use an available appliance-native name such as
  `tun_wg0` on a fresh instance; other naming behaviour remains unverified.
- `privatekey` (Optional, Sensitive) Tunnel private key. It must be provided
  when creating or updating a tunnel. If the API omits it or returns an empty
  value during reads, the provider retains its prior state value. Sensitive
  values can remain in Terraform state; protect state and saved plans.
- `publickey` (Required) Tunnel public key.
- `descr` (Optional) Tunnel description.
- `enabled` (Optional) Whether the tunnel is enabled.
- `listenport` (Optional) UDP listen port.
- `mtu` (Optional) Tunnel MTU.
- `addresses` (Optional) List of tunnel addresses:
  - `address` (Required) CIDR address and mask.
  - `descr` (Optional) Address description.

## 📥 Import

Import an existing tunnel by name. If the API omits its private key or returns
an empty value, supply the key in configuration before making changes that
require a tunnel write.

```shell
terraform import pfsense_wireguard_tunnel.site tun_wg0
```
