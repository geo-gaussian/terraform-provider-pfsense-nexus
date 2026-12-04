# 🧭 pfsense_interfaces_status (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-interfaces-status)

Reads configured interface status and network details. The JSON result is
marked sensitive.

## 🧪 Example Usage

```terraform
data "pfsense_interfaces_status" "current" {}
```

## 📋 Attribute Reference

- `json` — Complete sensitive JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain interface details; protect them accordingly.
