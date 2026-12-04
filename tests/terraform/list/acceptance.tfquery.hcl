list "pfsense_firewall_alias" "aliases" {
  provider = pfsense-nexus
  limit    = 10000
}

list "pfsense_firewall_nat_npt" "npt" {
  provider = pfsense-nexus
  limit    = 10000
}

list "pfsense_firewall_nat_one_to_one" "one_to_one" {
  provider = pfsense-nexus
  limit    = 10000
}

list "pfsense_firewall_nat_port_forward" "port_forwards" {
  provider = pfsense-nexus
  limit    = 10000
}

# Disabled: multiple WAN rules have the same identifier, so discovery cannot distinguish them safely.
# list "pfsense_firewall_rule" "rules" { ... }

list "pfsense_firewall_schedule" "schedules" {
  provider = pfsense-nexus
  limit    = 10000
}

list "pfsense_firewall_altq" "altq" {
  provider = pfsense-nexus
  limit    = 10000
}

list "pfsense_firewall_limiter" "limiters" {
  provider = pfsense-nexus
  limit    = 10000
}

list "pfsense_firewall_pflow_exporter" "exporters" {
  provider = pfsense-nexus
  limit    = 10000
}

list "pfsense_firewall_virtual_ip" "virtual_ips" {
  provider = pfsense-nexus
  limit    = 10000
}

list "pfsense_wireguard_settings" "settings" {
  provider = pfsense-nexus
  limit    = 10000
}

list "pfsense_wireguard_tunnel" "tunnels" {
  provider = pfsense-nexus
  limit    = 10000
}

list "pfsense_wireguard_peer" "peers" {
  provider = pfsense-nexus
  limit    = 10000
}

# Disabled: the appliance omits the HAProxy resolver list; an omitted list may not be empty.
# list "pfsense_haproxy_resolver" "resolvers" { ... }

list "pfsense_mdns" "mdns" {
  provider = pfsense-nexus
  limit    = 10000
}
