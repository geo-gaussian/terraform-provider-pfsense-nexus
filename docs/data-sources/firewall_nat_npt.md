# 🧭 pfsense_firewall_nat_npt (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-firewall-nat-npt)

Reads configured IPv6 Network Prefix Translation rules.

## 🧪 Example Usage

```terraform
data "pfsense_firewall_nat_npt" "current" {}

output "npt_rules" {
  value = jsondecode(data.pfsense_firewall_nat_npt.current.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
