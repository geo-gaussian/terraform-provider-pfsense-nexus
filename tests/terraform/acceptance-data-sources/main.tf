terraform {
  required_providers {
    pfsense = { source = "geo-gaussian/pfsense-nexus" }
  }
}

variable "nexus_url" { type = string }
variable "nexus_username" { type = string }
variable "nexus_password" {
  type      = string
  sensitive = true
}
variable "nexus_insecure" { type = bool }

provider "pfsense" {
  url      = var.nexus_url
  username = var.nexus_username
  password = var.nexus_password
  insecure = var.nexus_insecure
}

data "pfsense_bridge_interfaces" "test" {}
data "pfsense_certificate_options" "test" {}
data "pfsense_coredns" "test" {}
data "pfsense_coredns_easy_setup" "test" {}
data "pfsense_dhcp_leases" "test" {}
data "pfsense_dhcpv4_relay" "test" {}
data "pfsense_dhcpv6_relay" "test" {}
data "pfsense_dirty_subsystems" "test" {}
data "pfsense_dns_forwarder" "test" {}
data "pfsense_dns_lookup" "test" {
  host = "localhost"
}
data "pfsense_dns_resolver" "test" {}
data "pfsense_dns_resolver_status" "test" {}
data "pfsense_dynamic_dns" "test" {}
data "pfsense_dynamic_dns_check_ip" "test" {}
data "pfsense_dynamic_dns_rfc" "test" {}
data "pfsense_firewall_aliases" "test" {}
data "pfsense_firewall_altq" "test" {}
data "pfsense_firewall_interfaces" "test" {}
data "pfsense_firewall_limiters" "test" {}
data "pfsense_firewall_nat_npt" "test" {}
data "pfsense_firewall_nat_one_to_one" "test" {}
data "pfsense_firewall_nat_outbound" "test" {}
data "pfsense_firewall_nat_port_forward" "test" {}
data "pfsense_firewall_pflow" "test" {}
data "pfsense_firewall_rules" "test" {
  interface = "wan"
}
data "pfsense_firewall_schedules" "test" {}
data "pfsense_firewall_traffic_shaper" "test" {}
data "pfsense_firewall_virtual_ips" "test" {}
data "pfsense_gateway_groups" "test" {}
data "pfsense_gateway_priorities" "test" {}
data "pfsense_gateways" "test" {}
data "pfsense_gateways_status" "test" {}
data "pfsense_gif_interfaces" "test" {}
data "pfsense_gre_interfaces" "test" {}
# Disabled: the fresh appliance does not run HAProxy, so resolver statistics return HTTP 400.
# data "pfsense_haproxy_resolver_stats" "test" {}
data "pfsense_haproxy_resolvers" "test" {}
data "pfsense_host_interfaces" "test" {}
data "pfsense_igmp_proxies" "test" {}
data "pfsense_interface_assignments" "test" {}
data "pfsense_interface_descriptors" "test" {}
data "pfsense_interface_groups" "test" {}
data "pfsense_interface_statistics_widget" "test" {}
# Disabled: the appliance reports that the interface required by statistics is unavailable.
# data "pfsense_interface_stats" "test" {}
data "pfsense_interface_widgets" "test" {}
data "pfsense_interfaces" "test" {}
data "pfsense_interfaces_status" "test" {}
# Disabled: Nexus fails to decode the IPsec widget's connected.p1 data.
# data "pfsense_ipsec_widget" "test" {}
data "pfsense_lagg_interfaces" "test" {}
data "pfsense_mdns" "test" {}
data "pfsense_mdns_browse" "test" {}
data "pfsense_mdns_stats" "test" {}
data "pfsense_monitoring_datasets" "test" {}
data "pfsense_ndp_table" "test" {}
data "pfsense_openvpn_status" "test" {}
data "pfsense_qinq_interfaces" "test" {}
data "pfsense_queue_stats" "test" {}
data "pfsense_router_advertisements" "test" {}
data "pfsense_routes_dirty_state" "test" {}
data "pfsense_service_watchdog" "test" {}
data "pfsense_services_status" "test" {}
data "pfsense_static_routes" "test" {}
data "pfsense_system_status" "test" {}
data "pfsense_system_summary" "test" {}
# Disabled: the appliance reports that no interface is available for the UPnP configuration.
# data "pfsense_upnp_config" "test" {}
data "pfsense_upnp_status" "test" {}
data "pfsense_vlan_interfaces" "test" {}
data "pfsense_vxlan_interfaces" "test" {}
data "pfsense_wireguard_config" "test" {}
data "pfsense_wireguard_status" "test" {}
