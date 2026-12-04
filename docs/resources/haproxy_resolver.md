# 🔧 pfsense_haproxy_resolver (Resource)

Manages an HAProxy DNS resolver. Changes apply the complete HAProxy
configuration, including changes staged outside Terraform.

If applying fails after a write, inspect the HAProxy configuration and apply
it manually before retrying. Terraform refresh does not retry the apply.

!> Experimental: create, read, update, import, out-of-band deletion and destroy
passed on a disposable pfSense Plus 26.07.2 AWS appliance with HAProxy configured.
Resolver discovery also passed. DNS resolution through the test resolver and
compatibility with other appliance versions remain unverified.

Nexus changes the resolver ID when its configuration changes. The provider
retains the returned ID before applying and verifying the update, and allows
the resource identity to change. If applying fails, the latest ID is retained
for subsequent refresh and cleanup.

## 🧪 Example Usage

```terraform
resource "pfsense_haproxy_resolver" "example" {
  name = "example"
}
```

## ⚙️ Argument Reference

- `name` (Required) Unique resolver name.
- `server` (Optional) DNS server address.
- `port` (Optional) DNS server port.
- `id` (Computed) Identifier assigned by the API.

## 📥 Import

```shell
terraform import pfsense_haproxy_resolver.example RESOLVER_ID
```
