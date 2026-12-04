# 🧭 pfsense_ndp_table (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-ndp-table)

Reads the IPv6 neighbour discovery table, including local device addresses. The
JSON result is marked sensitive.

## 🧪 Example Usage

```terraform
data "pfsense_ndp_table" "current" {}
```

## 📋 Attribute Reference

- `json` — Complete sensitive JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain local network information; protect them accordingly.
