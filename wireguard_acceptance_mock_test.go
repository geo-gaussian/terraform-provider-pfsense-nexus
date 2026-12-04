package main

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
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
			key, err := base64.StdEncoding.DecodeString(tunnel.Privatekey)
			if err != nil || len(key) != 32 {
				t.Error("invalid mock tunnel key")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			key[0] &= 248
			key[31] &= 127
			key[31] |= 64
			conf := "[Interface]\nPrivateKey = " + base64.StdEncoding.EncodeToString(key) + "\n"
			writeAcceptanceMock(t, w, api.WGTunnelConf{Conf: &conf})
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
			writeAcceptanceMock(t, w, api.WireGuardSettings{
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
			writeAcceptanceMock(t, w, api.PfsenseResult{Msg: "ok"})
		case (path == "/vpn/wg/peer" && req.Method == http.MethodPut) ||
			(strings.HasPrefix(path, "/vpn/wg/peer/") && req.Method == http.MethodPost):
			var value api.WGPeer
			if readWireGuardMock(t, w, req, &value) {
				peer = &value
			}
		case strings.HasPrefix(path, "/vpn/wg/peer/") && req.Method == http.MethodDelete:
			peer = nil
			writeAcceptanceMock(t, w, api.PfsenseResult{Msg: "ok"})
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

func TestRenderedTunnelKeyValidation(t *testing.T) {
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	other, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	valid := base64.StdEncoding.EncodeToString(key.Bytes())
	for _, tt := range []struct {
		name, config string
		valid        bool
	}{
		{"matching", "[Interface]\nPrivateKey = " + valid, true},
		{"missing", "[Interface]\n", false},
		{"invalid encoding", "[Interface]\nPrivateKey = ?", false},
		{"wrong key", "[Interface]\nPrivateKey = " + base64.StdEncoding.EncodeToString(other.Bytes()), false},
		{"wrong section", "[Peer]\nPrivateKey = " + valid, false},
		{"duplicate", "[Interface]\nPrivateKey = \nPrivateKey = " + valid, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := checkRenderedTunnelKey(tt.config, key.PublicKey().Bytes())
			if (err == nil) != tt.valid {
				t.Fatalf("unexpected key validation result: %v", err)
			}
		})
	}
}

func readWireGuardMock(t *testing.T, w http.ResponseWriter, req *http.Request, target any) bool {
	t.Helper()
	if err := json.NewDecoder(req.Body).Decode(target); err != nil {
		t.Error(err)
		w.WriteHeader(http.StatusBadRequest)
		return false
	}
	writeAcceptanceMock(t, w, api.PfsenseResult{Msg: "ok"})
	return true
}

func writeAcceptanceMock(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Error(err)
	}
}
