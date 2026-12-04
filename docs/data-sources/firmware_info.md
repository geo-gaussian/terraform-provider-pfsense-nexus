# 🧭 pfsense_firmware_info (Data Source)

[![Read: Blocked](https://img.shields.io/badge/Read-Blocked-red)](https://github.com/geo-gaussian/terraform-provider-pfsense-nexus/blob/main/DEVELOPMENT.md#acceptance-data-source-firmware-info)

Reads the installed firmware version and available upgrade information. It
does not install or upgrade firmware.

On the tested pfSense Plus AWS appliance, the API reports that firmware
information is unavailable for its hardware model. This data source is
excluded from the AWS live acceptance suite; successful live behaviour remains
unverified.

## 🧪 Example Usage

```terraform
data "pfsense_firmware_info" "current" {}

output "firmware_info" {
  value = jsondecode(data.pfsense_firmware_info.current.json)
}
```

## 📋 Attribute Reference

- `json` — Complete JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain the response; protect them accordingly.
