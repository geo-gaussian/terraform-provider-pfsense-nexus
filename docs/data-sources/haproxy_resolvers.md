# 🧭 pfsense_haproxy_resolvers (Data Source)

Reads HAProxy DNS resolvers. A basic read passed on a disposable pfSense Plus
26.07.2 AWS appliance; broader behaviour and other versions remain unverified.
The response omitted the resolver list, so HAProxy resolver discovery remains
excluded from live acceptance.

## 🧪 Example Usage

```terraform
data "pfsense_haproxy_resolvers" "current" {}
```

## 📋 Attribute Reference

- `json` — Complete sensitive API response. Use `jsondecode()` to access fields.

The response may identify network hosts. Protect Terraform state and saved plans.
