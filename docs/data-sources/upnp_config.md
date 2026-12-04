# 🧭 pfsense_upnp_config (Data Source)

[![Read: Limited verification](https://img.shields.io/badge/Read-Limited_verification-yellow)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-upnp-config)

Reads UPnP and NAT-PMP service settings and access rules.

Reading explicitly configured interfaces with UPnP and NAT-PMP disabled passed
live acceptance on a disposable pfSense Plus 26.07.2 AWS appliance. The API's
defaults failed on the WAN-only appliance, which needs explicit interface
configuration. This test does not verify active UPnP mappings; compatibility
with other appliance versions remains unverified.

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
