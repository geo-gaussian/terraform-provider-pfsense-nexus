# 🧭 pfsense_dynamic_dns_check_ip (Data Source)

Reads Dynamic DNS CheckIP services. A basic read passed on a disposable pfSense
Plus 26.07.2 AWS appliance; broader behaviour and other versions remain unverified.

## 🧪 Example Usage

```terraform
data "pfsense_dynamic_dns_check_ip" "current" {}
```

## 📋 Attribute Reference

- `json` — Complete sensitive API response. Use `jsondecode()` to access fields.

The response may include credentials. Protect Terraform state and saved plans.
