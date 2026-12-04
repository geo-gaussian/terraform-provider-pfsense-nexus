# 🧭 pfsense_system_summary (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-system-summary)

Reads the system name, operating system, architecture, and API version.

## 🧪 Example Usage

```terraform
data "pfsense_system_summary" "current" {}

output "system_summary" {
  value = jsondecode(data.pfsense_system_summary.current.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
