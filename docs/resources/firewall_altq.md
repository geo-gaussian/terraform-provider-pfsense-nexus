# 🧭 pfsense_firewall_altq (Resource)

[![Create: Live verified](https://img.shields.io/badge/Create-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-altq)
[![Read: Live verified](https://img.shields.io/badge/Read-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-altq)
[![Update: Live verified](https://img.shields.io/badge/Update-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-altq)
[![Delete: Live verified](https://img.shields.io/badge/Delete-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-altq)
[![Import: Live verified](https://img.shields.io/badge/Import-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-altq)
[![Discovery: Limited verification](https://img.shields.io/badge/Discovery-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-list-firewall-altq)

Manages an ALTQ root queue and its child queues.

!> Experimental: a disabled WAN root-queue lifecycle, including in-place update,
import and out-of-band deletion, passed on a disposable pfSense Plus 26.07.2 AWS
appliance. Child queues, active shaping, filter reload completion and
compatibility with other appliance versions remain unverified.

## 🧪 Example Usage

```terraform
resource "pfsense_firewall_altq" "wan" {
  if_ident      = "wan"
  scheduler     = "HFSC"
  bandwidth     = "100"
  bandwidthtype = "Mb"
  queue = [{
    name        = "web"
    description = "Web traffic"
    bandwidth   = "80"
    bandwidthtype = "%"
  }]
}
```

## ⚙️ Argument Reference

- `if_ident`, `scheduler`, `bandwidth`, and `bandwidthtype` (Required) Root
  queue interface, scheduling algorithm, and bandwidth.
- `name` (Optional, Computed) API-generated queue identifier; use the computed
  value for import.
- `enabled`, `if_assigned_name`, `qlimit`, and `tbrsize` (Optional) Root queue
  settings.
- `queue` (Optional) Child queues with `name` and supported queue properties
  such as `priority`, `qlimit`, `description`, `bandwidth`, and HFSC limits.

Queue settings are managed together as one Terraform resource. Nested queues
are supported one level below the root. Mutations initiate a firewall filter
reload but do not confirm completion.

## 📥 Import

Import by API root-queue name:

```shell
terraform import pfsense_firewall_altq.wan <queue-name>
```
