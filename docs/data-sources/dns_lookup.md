# 🧭 pfsense_dns_lookup (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-dns-lookup)

Looks up DNS records for a host. A basic read passed on a disposable pfSense
Plus 26.07.2 AWS appliance; broader behaviour and other versions remain unverified.

## 🧪 Example Usage

```terraform
data "pfsense_dns_lookup" "example" {
  host = "example.test"
}
```

## 📋 Attribute Reference

- `host` — Required host name.
- `json` — Complete sensitive API response. Use `jsondecode()` to access fields.

The response may identify network hosts. Protect Terraform state and saved plans.
