# 🧭 pfsense_dns_resolver (Data Source)

Reads the DNS Resolver configuration, including host and domain overrides and
access controls. A basic read passed on a disposable pfSense Plus 26.07.2 AWS
appliance; broader behaviour and other versions remain unverified.

## 🧪 Example Usage

```terraform
data "pfsense_dns_resolver" "current" {}
```

## 📋 Attribute Reference

- `json` — Complete sensitive API response. Use `jsondecode()` to access fields.

Custom options may contain secrets. Protect Terraform state and saved plans.
