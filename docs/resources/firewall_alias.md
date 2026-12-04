# 🧭 pfsense_firewall_alias (Resource)

[![Create: Live verified](https://img.shields.io/badge/Create-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-alias)
[![Read: Live verified](https://img.shields.io/badge/Read-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-alias)
[![Update: Live verified](https://img.shields.io/badge/Update-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-alias)
[![Delete: Live verified](https://img.shields.io/badge/Delete-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-alias)
[![Import: Live verified](https://img.shields.io/badge/Import-Live_verified-brightgreen)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-resource-firewall-alias)
[![Discovery: Limited verification](https://img.shields.io/badge/Discovery-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-list-firewall-alias)

Manages a firewall alias on the controller's local firewall.

!> Experimental: the alias lifecycle passed on a disposable pfSense Plus
26.07.2 AWS appliance, but filter reload completion was not checked. Other
appliance versions remain unverified. Do not use this resource on a production
firewall.

## 🧪 Example Usage

```terraform
resource "pfsense_firewall_alias" "example" {
  name    = "example"
  type    = "host"
  targets = [{ name = "host.example.test" }]
}
```

## ⚙️ Argument Reference

- `name` (Required) Alias name. Only letters, digits, and underscores are
  allowed. Changing it replaces the resource.
- `type` (Optional) One of `host`, `network`, `url`, `urltable`,
  `urltable_ports`, `port`, or `url_ports`.
- `address` (Optional) Space-separated addresses.
- `descr` (Optional) Alias description.
- `detail` (Optional) Alias detail.
- `tags` (Optional) Alias tags.
- `updatefreq` (Optional) Update frequency.
- `targets` (Optional) List of target objects:
  - `name` (Required) Target name.
  - `descr` (Optional) Target description.
  - `updatefreq` (Optional) Target update frequency.

Optional attributes can be populated by the API when not configured. Changes
initiate a firewall filter reload, but do not confirm it has completed. If a
write or reload fails, inspect the firewall configuration and initiate a
reload manually before retrying.

## 📥 Import

Import an existing alias by name:

```shell
terraform import pfsense_firewall_alias.example example
```
