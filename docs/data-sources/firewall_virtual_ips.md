# 🧭 pfsense_firewall_virtual_ips (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-firewall-virtual-ips)

Reads configured firewall virtual IPs.

## 🧪 Example Usage

```terraform
data "pfsense_firewall_virtual_ips" "current" {}

output "virtual_ips" {
  value = jsondecode(data.pfsense_firewall_virtual_ips.current.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API, including virtual IPs and
  available interfaces.

Manage virtual IPs with the
[pfsense_firewall_virtual_ip resource](../resources/firewall_virtual_ip.md).
This data source does not apply configuration or reload the firewall. It is
included in the live suite; broader appliance behaviour and compatibility remain
unverified.
