# 🧭 pfsense_firewall_limiter (Resource)

[![Create: Live verified](https://img.shields.io/badge/Create-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-limiter)
[![Read: Live verified](https://img.shields.io/badge/Read-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-limiter)
[![Update: Live verified](https://img.shields.io/badge/Update-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-limiter)
[![Delete: Live verified](https://img.shields.io/badge/Delete-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-limiter)
[![Import: Live verified](https://img.shields.io/badge/Import-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-limiter)
[![Discovery: Limited verification](https://img.shields.io/badge/Discovery-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-list-firewall-limiter)

Manages a firewall limiter and its queues.

!> Experimental: a disabled limiter lifecycle passed on a disposable pfSense
Plus 26.07.2 AWS appliance. Other versions and active traffic behaviour remain
unverified; filter reload completion is not checked.

## 🧪 Example Usage

```terraform
resource "pfsense_firewall_limiter" "download" {
  name        = "download"
  enabled     = true
  description = "Download bandwidth"
  bandwidth = [{
    bw      = 100
    bwscale = "Mb"
  }]
  mask = "dstaddress"
  aqm  = "codel"
  sched = "fq_codel"
  queue = [{
    name        = "interactive"
    enabled     = true
    description = "Interactive traffic"
  }]
}
```

## ⚙️ Argument Reference

- `name` (Required) Limiter name; changing it replaces the resource.
- `enabled`, `description`, `mask`, `maskbits`, and `maskbitsv6` (Optional)
  Limiter state and address masking.
- `bandwidth` (Optional) Bandwidth entries with `bw`, `bwscale`, and `bwsched`.
- `aqm`, `sched`, `qlimit`, `delay`, `plr`, and `buckets` (Optional) Queue
  management and scheduling settings.
- `queue` (Optional) Nested limiter queues. Queue attributes follow the
  corresponding API model, including `name`, `enabled`, `mask`, `aqm`, `sched`,
  and queue limits.
- `param_*` and `pie_*` (Optional) Algorithm-specific parameters.

Queues are managed together with their parent limiter. Mutations initiate a
firewall filter reload but do not confirm completion.
On pfSense Plus 26.07.2, creation returned an error when `mask`, `aqm`, and
`sched` were omitted; supply valid values for all three.

## 📥 Import

Import by limiter name:

```shell
terraform import pfsense_firewall_limiter.download download
```
