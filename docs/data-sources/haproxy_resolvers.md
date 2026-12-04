# 🧭 pfsense_haproxy_resolvers (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-haproxy-resolvers)

Reads HAProxy DNS resolvers. A basic read passed on a disposable pfSense Plus
26.07.2 AWS appliance; broader behaviour and other versions remain unverified.
A subsequent read and discovery test passed with a configured resolver. The
API omits the list when none are configured; discovery reports this as an error
rather than assuming that an omitted list is empty.

## 🧪 Example Usage

```terraform
data "pfsense_haproxy_resolvers" "current" {}
```

## 📋 Attribute Reference

- `json` — Complete sensitive API response. Use `jsondecode()` to access fields.

The response may identify network hosts. Protect Terraform state and saved plans.
