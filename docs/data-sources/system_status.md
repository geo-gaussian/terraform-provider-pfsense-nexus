# 🧭 pfsense_system_status (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-system-status)

Reads system and interface status details. The JSON result is marked sensitive
because it may include licence and controller information.

## 🧪 Example Usage

```terraform
data "pfsense_system_status" "current" {}
```

## 📋 Attribute Reference

- `json` — Complete sensitive JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain system details; protect them accordingly.
