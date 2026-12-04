# 🧭 pfsense_certificate_options (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-certificate-options)

Reads the available certificate creation algorithms and key sizes.

## 🧪 Example Usage

```terraform
data "pfsense_certificate_options" "available" {}

output "certificate_options" {
  value = jsondecode(data.pfsense_certificate_options.available.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
