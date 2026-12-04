# 🧭 pfsense_firewall_altq (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-firewall-altq)

Reads configured ALTQ queues.

## 🧪 Example Usage

```terraform
data "pfsense_firewall_altq" "current" {}

output "altq" {
  value = jsondecode(data.pfsense_firewall_altq.current.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
