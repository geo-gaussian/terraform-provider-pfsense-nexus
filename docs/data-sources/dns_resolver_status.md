# 🧭 pfsense_dns_resolver_status (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-dns-resolver-status)

Reads DNS Resolver query and server status statistics.

## 🧪 Example Usage

```terraform
data "pfsense_dns_resolver_status" "current" {}

output "dns_resolver_status" {
  value = jsondecode(data.pfsense_dns_resolver_status.current.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
