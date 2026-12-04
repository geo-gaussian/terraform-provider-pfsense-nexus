# 🧭 pfsense_coredns_easy_setup (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-coredns-easy-setup)

Reads whether CoreDNS easy setup is required, without triggering setup.
A basic read passed on a disposable pfSense Plus 26.07.2 AWS appliance;
broader behaviour and other versions remain unverified.

## 🧪 Example Usage

```terraform
data "pfsense_coredns_easy_setup" "current" {}
```

## 📋 Attribute Reference

- `json` — Complete API response. Use `jsondecode()` to access fields.
