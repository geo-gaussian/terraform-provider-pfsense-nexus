package main

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/geo-gaussian/terraform-provider-pfsense-nexus/internal/api"
)

func TestAccWireGuardLifecycle(t *testing.T) {
	runWireGuardAcceptance(t, acceptanceConfigFromEnvironment(t))
}

func runWireGuardAcceptance(t *testing.T, config acceptanceConfig) {
	t.Helper()
	h := newAcceptanceHarness(t, config)
	h.cliConfig = prepareTerraformFixture(t, h.dir, "acceptance-wireguard")
	tunnel, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	peer, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	privateKey := base64.StdEncoding.EncodeToString(tunnel.Bytes())
	peerKey := base64.StdEncoding.EncodeToString(peer.PublicKey().Bytes())
	h.secrets = []string{privateKey}
	h.extraEnv = []string{
		"TF_VAR_wireguard_private_key=" + privateKey,
		"TF_VAR_wireguard_public_key=" + base64.StdEncoding.EncodeToString(tunnel.PublicKey().Bytes()),
		"TF_VAR_wireguard_peer_public_key=" + peerKey,
	}
	initial := h.wireGuardConfiguration(t)
	if len(*initial.Tunnels.Item) != 0 || len(*initial.Peers.Item) != 0 {
		t.Fatal("WireGuard acceptance tests require a fresh appliance without tunnels or peers")
	}
	t.Cleanup(func() {
		if _, err := h.run("destroy", "-auto-approve", "-input=false", "-no-color"); err != nil {
			t.Errorf("WireGuard cleanup failed; dispose of the appliance: %v", err)
		}
	})
	h.requireRun(t, "apply", "-auto-approve", "-input=false", "-no-color")
	h.requireWireGuardState(t, peerKey)
	h.requireRun(t, "plan", "-detailed-exitcode", "-input=false", "-no-color")
	h.description = "acceptance updated"
	h.requireRun(t, "apply", "-auto-approve", "-input=false", "-no-color")
	h.requireWireGuardState(t, peerKey)
	h.requireRun(t, "state", "rm", "pfsense_wireguard_tunnel.test", "pfsense_wireguard_peer.test")
	h.requireRun(t, "import", "-input=false", "-no-color", "pfsense_wireguard_tunnel.test", "tun_wg0")
	h.requireRun(t, "import", "-input=false", "-no-color", "pfsense_wireguard_peer.test", peerKey)
	h.requireWireGuardState(t, peerKey)
	h.requireRun(t, "plan", "-detailed-exitcode", "-input=false", "-no-color")
	h.requireRun(t, "destroy", "-auto-approve", "-input=false", "-no-color")
	remaining := h.wireGuardConfiguration(t)
	if len(*remaining.Tunnels.Item) != 0 || len(*remaining.Peers.Item) != 0 {
		t.Fatal("WireGuard tunnel or peer remains after destruction")
	}
}

func (h *acceptanceHarness) wireGuardConfiguration(t *testing.T) *api.WireGuardSettings {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	result, err := h.api.GetWireGuardWithResponse(ctx)
	if err != nil {
		t.Fatalf("read WireGuard configuration: %v", err)
	}
	if result.StatusCode() != 200 || result.JSON200 == nil || result.JSON200.Tunnels == nil ||
		result.JSON200.Tunnels.Item == nil || result.JSON200.Peers == nil || result.JSON200.Peers.Item == nil {
		t.Fatalf("read WireGuard configuration: HTTP %d or missing tunnel/peer lists", result.StatusCode())
	}
	return result.JSON200
}

func (h *acceptanceHarness) requireWireGuardState(t *testing.T, peerKey string) {
	t.Helper()
	var state struct {
		Values struct {
			Root struct {
				Resources []struct {
					Address string `json:"address"`
					Values  struct {
						Name      string `json:"name"`
						PublicKey string `json:"publickey"`
						Descr     string `json:"descr"`
						Enable    bool   `json:"enable"`
						JSON      string `json:"json"`
					} `json:"values"`
				} `json:"resources"`
			} `json:"root_module"`
		} `json:"values"`
	}
	if err := json.Unmarshal(h.requireRun(t, "show", "-json"), &state); err != nil {
		t.Fatalf("parse WireGuard Terraform state: %v", err)
	}
	found := map[string]bool{}
	for _, resource := range state.Values.Root.Resources {
		switch resource.Address {
		case "pfsense_wireguard_settings.test":
			found[resource.Address] = resource.Values.Enable
		case "pfsense_wireguard_tunnel.test":
			found[resource.Address] = resource.Values.Name == "tun_wg0" && resource.Values.Descr == h.description
		case "pfsense_wireguard_peer.test":
			found[resource.Address] = resource.Values.PublicKey == peerKey && resource.Values.Descr == h.description
		case "data.pfsense_wireguard_tunnel_conf.test":
			var config struct {
				Conf string `json:"conf"`
			}
			found[resource.Address] = json.Unmarshal([]byte(resource.Values.JSON), &config) == nil &&
				strings.Contains(config.Conf, h.secrets[0])
		}
	}
	for _, name := range []string{
		"pfsense_wireguard_settings.test", "pfsense_wireguard_tunnel.test", "pfsense_wireguard_peer.test",
		"data.pfsense_wireguard_tunnel_conf.test",
	} {
		if !found[name] {
			t.Fatalf("missing or unexpected WireGuard state for %s", name)
		}
	}
}
