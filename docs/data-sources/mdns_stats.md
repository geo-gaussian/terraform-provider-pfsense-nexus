# 🧭 pfsense_mdns_stats (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-mdns-stats)

Reads multicast DNS service state and records. A basic read passed on a
disposable pfSense Plus 26.07.2 AWS appliance; broader behaviour and other
versions remain unverified.

## 🧪 Example Usage

```terraform
data "pfsense_mdns_stats" "current" {}
```

## 📋 Attribute Reference

- `json` — Complete sensitive API response. Use `jsondecode()` to access fields.

The response may identify network hosts. Protect Terraform state and saved plans.
