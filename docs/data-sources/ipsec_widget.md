# 🧭 pfsense_ipsec_widget (Data Source)

[![Read: Blocked](https://img.shields.io/badge/Read-Blocked-red)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-ipsec-widget)

Reads IPsec tunnel and connection summary statistics.

On the disposable AWS appliance, Nexus failed to decode the widget's
`connected.p1` data. This read is excluded from live acceptance; successful
live behaviour remains unverified.

## 🧪 Example Usage

```terraform
data "pfsense_ipsec_widget" "current" {}

output "ipsec_status" {
  value = jsondecode(data.pfsense_ipsec_widget.current.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
