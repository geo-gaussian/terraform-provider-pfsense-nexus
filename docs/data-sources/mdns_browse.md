# 🧭 pfsense_mdns_browse (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-mdns-browse)

Browses multicast DNS services. A basic read without a service filter passed on
a disposable pfSense Plus 26.07.2 AWS appliance; filtered browsing, broader
behaviour and other versions remain unverified.

## 🧪 Example Usage

```terraform
data "pfsense_mdns_browse" "current" {
  service = "_http._tcp"
}
```

## 📋 Attribute Reference

- `service` — Optional service type. Omit to browse without a service filter.
- `json` — Complete sensitive API response. Use `jsondecode()` to access fields.

The response may identify network hosts. Protect Terraform state and saved plans.
