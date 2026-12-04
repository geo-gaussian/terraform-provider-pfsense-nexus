# 🧭 pfsense_services_status (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-services-status)

Reads enabled and running status for system services.

## 🧪 Example Usage

```terraform
data "pfsense_services_status" "current" {}

output "services_status" {
  value = jsondecode(data.pfsense_services_status.current.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
