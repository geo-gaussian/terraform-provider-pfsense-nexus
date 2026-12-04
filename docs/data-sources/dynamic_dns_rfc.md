# 🧭 pfsense_dynamic_dns_rfc (Data Source)

Reads RFC DNS update configurations. A basic read passed on a disposable
pfSense Plus 26.07.2 AWS appliance; broader behaviour and other versions remain
unverified.

## 🧪 Example Usage

```terraform
data "pfsense_dynamic_dns_rfc" "current" {}
```

## 📋 Attribute Reference

- `json` — Complete sensitive API response. Use `jsondecode()` to access fields.

The response may include key material. Protect Terraform state and saved plans.
