# 🧭 pfsense_dhcpv4_relay (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-dhcpv4-relay)

Reads DHCPv4 relay settings.

## 🧪 Example Usage

```terraform
data "pfsense_dhcpv4_relay" "current" {}

output "dhcpv4_relay" {
  value = jsondecode(data.pfsense_dhcpv4_relay.current.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
