# 🧭 pfsense_gateway_priorities (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-gateway-priorities)

Reads configured gateways and their priority labels.

## 🧪 Example Usage

```terraform
data "pfsense_gateway_priorities" "current" {}

output "gateway_priorities" {
  value = jsondecode(data.pfsense_gateway_priorities.current.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
