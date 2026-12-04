{
  schemaVersion: "1.0",
  description: "Acceptance Nexus API forwarding for one run",
  sessionType: "Port",
  parameters: {
    localPortNumber: {
      type: "String",
      allowedPattern: "^([1-9][0-9]{0,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-5])$",
      default: "18444"
    }
  },
  properties: {
    type: "LocalPortForwarding",
    host: $host,
    portNumber: "8443",
    localPortNumber: "{{ localPortNumber }}"
  }
}
