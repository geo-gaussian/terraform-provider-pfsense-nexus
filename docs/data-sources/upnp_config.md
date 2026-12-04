# 🧭 pfsense_upnp_config (Data Source)

Reads UPnP and NAT-PMP service settings and access rules.

The disposable AWS appliance reported that no interface was available for the
UPnP configuration. This read is excluded from live acceptance; successful
live behaviour remains unverified.

## 🧪 Example Usage

```terraform
data "pfsense_upnp_config" "current" {}

output "upnp_config" {
  value = jsondecode(data.pfsense_upnp_config.current.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
