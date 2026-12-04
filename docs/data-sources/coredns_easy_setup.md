# 🧭 pfsense_coredns_easy_setup (Data Source)

Reads whether CoreDNS easy setup is required, without triggering setup.
A basic read passed on a disposable pfSense Plus 26.07.2 AWS appliance;
broader behaviour and other versions remain unverified.

## 🧪 Example Usage

```terraform
data "pfsense_coredns_easy_setup" "current" {}
```

## 📋 Attribute Reference

- `json` — Complete API response. Use `jsondecode()` to access fields.
