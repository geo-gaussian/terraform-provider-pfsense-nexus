# 🧭 pfsense_interface_stats (Data Source)

Reads network interface traffic statistics and host addresses. The JSON result
is marked sensitive.

Reading without an explicit interface failed on the single-interface disposable
AWS appliance. Selecting `wan` passed live acceptance on pfSense Plus 26.07.2.
Compatibility with other appliance versions remains unverified.

## 🧪 Example Usage

```terraform
data "pfsense_interface_stats" "current" {
  interface = "wan"
}
```

## 📋 Attribute Reference

- `interface` — Optional assigned interface name, such as `wan`. When omitted,
  the API selects its default interface; this failed on the WAN-only test appliance.
- `json` — Complete sensitive JSON response from the API.

Use `jsondecode()` to access response fields. Terraform state and saved plans
contain network details; protect them accordingly.
