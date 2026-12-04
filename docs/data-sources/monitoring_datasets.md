# 🧭 pfsense_monitoring_datasets (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-monitoring-datasets)

Reads the available system monitoring datasets.

## 🧪 Example Usage

```terraform
data "pfsense_monitoring_datasets" "available" {}

output "monitoring_datasets" {
  value = jsondecode(data.pfsense_monitoring_datasets.available.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
