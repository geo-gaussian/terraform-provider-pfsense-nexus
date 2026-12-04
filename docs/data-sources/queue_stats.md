# 🧭 pfsense_queue_stats (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-queue-stats)

Reads traffic-shaping queue statistics.

## 🧪 Example Usage

```terraform
data "pfsense_queue_stats" "current" {}

output "queue_stats" {
  value = jsondecode(data.pfsense_queue_stats.current.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
