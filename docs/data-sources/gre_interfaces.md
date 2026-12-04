# 🧭 pfsense_gre_interfaces (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-gre-interfaces)

Reads configured GRE tunnel interfaces.

## 🧪 Example Usage

```terraform
data "pfsense_gre_interfaces" "current" {}

output "gre_interfaces" {
  value = jsondecode(data.pfsense_gre_interfaces.current.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
