package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/geo-gaussian/terraform-provider-pfsense-nexus/internal/api"
)

func TestTerraformWireGuardAcceptanceMock(t *testing.T) {
	terraformExecutable(t)
	var mu sync.Mutex
	config := api.WGConfig{}
	var tunnel *api.WGTunnel
	var peer *api.WGPeer
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if req.URL.Path == "/api/login" && req.Method == http.MethodPost {
			_, _ = fmt.Fprint(w, `{"token":"test-token"}`)
			return
		}
		if req.Header.Get("Authorization") != "Bearer test-token" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		path := strings.TrimPrefix(req.URL.Path, "/api/device/pfsense/localhost/api")
		switch {
		case path == "/vpn/wg/tunnel/tun_wg0/conf" && req.Method == http.MethodGet && tunnel != nil:
			conf := "[Interface]\nPrivateKey = " + tunnel.Privatekey + "\n"
			writeWireGuardMock(t, w, api.WGTunnelConf{Conf: &conf})
		case path == "/vpn/wg" && req.Method == http.MethodGet:
			tunnels := []api.WGTunnel{}
			peers := []api.WGPeer{}
			if tunnel != nil {
				tunnels = append(tunnels, *tunnel)
			}
			if peer != nil {
				peers = append(peers, *peer)
			}
			configs := []api.WGConfig{config}
			writeWireGuardMock(t, w, api.WireGuardSettings{
				Config: &configs, Tunnels: &api.WGTunnels{Item: &tunnels}, Peers: &api.WGPeers{Item: &peers},
			})
		case path == "/vpn/wg/settings" && req.Method == http.MethodPost:
			readWireGuardMock(t, w, req, &config)
		case (path == "/vpn/wg/tunnel" && req.Method == http.MethodPut) ||
			(strings.HasPrefix(path, "/vpn/wg/tunnel/") && req.Method == http.MethodPost):
			var value api.WGTunnel
			if readWireGuardMock(t, w, req, &value) {
				tunnel = &value
			}
		case strings.HasPrefix(path, "/vpn/wg/tunnel/") && req.Method == http.MethodDelete:
			tunnel = nil
			writeWireGuardMock(t, w, api.PfsenseResult{Msg: "ok"})
		case (path == "/vpn/wg/peer" && req.Method == http.MethodPut) ||
			(strings.HasPrefix(path, "/vpn/wg/peer/") && req.Method == http.MethodPost):
			var value api.WGPeer
			if readWireGuardMock(t, w, req, &value) {
				peer = &value
			}
		case strings.HasPrefix(path, "/vpn/wg/peer/") && req.Method == http.MethodDelete:
			peer = nil
			writeWireGuardMock(t, w, api.PfsenseResult{Msg: "ok"})
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	runWireGuardAcceptance(t, acceptanceConfig{
		url: server.URL, username: "test-user", password: strings.Repeat("x", 12), insecure: true,
	})
	mu.Lock()
	defer mu.Unlock()
	if tunnel != nil || peer != nil {
		t.Fatal("WireGuard acceptance cleanup left a tunnel or peer")
	}
}

func readWireGuardMock(t *testing.T, w http.ResponseWriter, req *http.Request, target any) bool {
	t.Helper()
	if err := json.NewDecoder(req.Body).Decode(target); err != nil {
		t.Error(err)
		w.WriteHeader(http.StatusBadRequest)
		return false
	}
	writeWireGuardMock(t, w, api.PfsenseResult{Msg: "ok"})
	return true
}

func writeWireGuardMock(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Error(err)
	}
}
