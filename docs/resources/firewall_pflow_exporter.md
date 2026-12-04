# 🧭 pfsense_firewall_pflow_exporter (Resource)

[![Create: Live verified](https://img.shields.io/badge/Create-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-pflow-exporter)
[![Read: Live verified](https://img.shields.io/badge/Read-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-pflow-exporter)
[![Update: Live verified](https://img.shields.io/badge/Update-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-pflow-exporter)
[![Delete: Live verified](https://img.shields.io/badge/Delete-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-pflow-exporter)
[![Import: Live verified](https://img.shields.io/badge/Import-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-pflow-exporter)
[![Discovery: Limited verification](https://img.shields.io/badge/Discovery-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-list-firewall-pflow-exporter)

Manages a packet-flow exporter.

!> Experimental: a disabled-exporter lifecycle targeting loopback, including
in-place update, import and out-of-band deletion, passed on a disposable pfSense
Plus 26.07.2 AWS appliance. Active flow export, filter reload completion and
compatibility with other appliance versions remain unverified.

## 🧪 Example Usage

```terraform
resource "pfsense_firewall_pflow_exporter" "collector" {
  enable  = true
  src     = "192.0.2.1"
  srcport = 2055
  dst     = "198.51.100.20"
  dstport = 2055
  proto   = "10"
  descr   = "Flow collector"
}
```

## ⚙️ Argument Reference

- `id` (Optional, Computed) API exporter identifier; changing it replaces the
  resource.
- `enable`, `src`, `srcport`, `dst`, `dstport`, `proto`, and `domain`
  (Optional) Exporter settings.
- `descr` (Optional) Exporter description.

Global packet-flow options are exposed by the
[`pfsense_firewall_pflow` data source](../data-sources/firewall_pflow.md).
Mutations initiate a firewall filter reload but do not confirm completion.

## 📥 Import

Import by API exporter ID:

```shell
terraform import pfsense_firewall_pflow_exporter.collector 12345
```
