# 🧭 pfsense_firewall_schedules (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-firewall-schedules)

Reads configured firewall schedules.

## 🧪 Example Usage

```terraform
data "pfsense_firewall_schedules" "current" {}

output "firewall_schedules" {
  value = jsondecode(data.pfsense_firewall_schedules.current.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
