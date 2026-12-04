# 🧭 pfsense_dhcpv6_relay (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-dhcpv6-relay)

Reads DHCPv6 relay settings.

## 🧪 Example Usage

```terraform
data "pfsense_dhcpv6_relay" "current" {}

output "dhcpv6_relay" {
  value = jsondecode(data.pfsense_dhcpv6_relay.current.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
