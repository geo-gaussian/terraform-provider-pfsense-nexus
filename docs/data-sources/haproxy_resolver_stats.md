# 🧭 pfsense_haproxy_resolver_stats (Data Source)

Reads HAProxy DNS resolver statistics. The HAProxy package must be installed,
the service running, and a global resolver configured. This read passed on a
disposable pfSense Plus 26.07.2 AWS appliance with those prerequisites.
Compatibility with other appliance versions remains unverified.

## 🧪 Example Usage

```terraform
data "pfsense_haproxy_resolver_stats" "current" {}
```

## 📋 Attribute Reference

- `json` — Complete sensitive API response. Use `jsondecode()` to access fields.

The response may identify network hosts. Protect Terraform state and saved plans.
