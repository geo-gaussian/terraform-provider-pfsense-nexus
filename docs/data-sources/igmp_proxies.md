# 🧭 pfsense_igmp_proxies (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-igmp-proxies)

Reads configured IGMP proxy settings.

## 🧪 Example Usage

```terraform
data "pfsense_igmp_proxies" "current" {}

output "igmp_proxies" {
  value = jsondecode(data.pfsense_igmp_proxies.current.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
