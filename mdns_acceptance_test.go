package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/geo-gaussian/terraform-provider-pfsense-nexus/internal/api"
)

func TestAccMDNSLifecycle(t *testing.T) {
	runMDNSAcceptance(t, acceptanceConfigFromEnvironment(t))
}

func runMDNSAcceptance(t *testing.T, config acceptanceConfig) {
	t.Helper()
	h := newAcceptanceHarness(t, config)
	h.cliConfig = prepareTerraformFixture(t, h.dir, "acceptance-mdns")
	initial := h.mdnsConfiguration(t)
	if initial.Enable == nil || *initial.Enable {
		t.Fatal("mDNS acceptance tests require a disposable appliance with mDNS disabled")
	}
	t.Cleanup(func() {
		if _, err := h.run("destroy", "-auto-approve", "-input=false", "-no-color"); err != nil {
			t.Errorf("mDNS cleanup failed; dispose of the appliance: %v", err)
		}
		remaining := h.mdnsConfiguration(t)
		if remaining.Enable == nil || *remaining.Enable {
			t.Error("mDNS cleanup did not disable the service; dispose of the appliance")
		}
	})
	h.extraEnv = []string{"TF_VAR_mdns_reflection=true"}
	h.requireRun(t, "apply", "-auto-approve", "-input=false", "-no-color")
	h.requireMDNSState(t, true)
	h.requireRun(t, "plan", "-detailed-exitcode", "-input=false", "-no-color")
	h.extraEnv = []string{"TF_VAR_mdns_reflection=false"}
	h.requireRun(t, "apply", "-auto-approve", "-input=false", "-no-color")
	h.requireMDNSState(t, false)
	h.requireRun(t, "state", "rm", "pfsense_mdns.test")
	h.requireRun(t, "import", "-input=false", "-no-color", "pfsense_mdns.test", "mdns")
	h.requireMDNSState(t, false)
	h.requireRun(t, "plan", "-detailed-exitcode", "-input=false", "-no-color")
	h.requireRun(t, "destroy", "-auto-approve", "-input=false", "-no-color")
	if remaining := h.mdnsConfiguration(t); remaining.Enable == nil || *remaining.Enable {
		t.Fatal("mDNS remains enabled after destruction")
	}
}

func (h *acceptanceHarness) mdnsConfiguration(t *testing.T) *api.MDNSConfig {
	t.Helper()
	result, err := h.api.GetMDNSConfigWithResponse(context.Background())
	if err != nil {
		t.Fatalf("read mDNS configuration: %v", err)
	}
	if result.StatusCode() != http.StatusOK || result.JSON200 == nil {
		t.Fatalf("read mDNS configuration: HTTP %d or missing settings", result.StatusCode())
	}
	return result.JSON200
}

func (h *acceptanceHarness) requireMDNSState(t *testing.T, reflection bool) {
	t.Helper()
	var state struct {
		Values struct {
			Root struct {
				Resources []struct {
					Address string `json:"address"`
					Values  struct {
						ID         string `json:"id"`
						Enable     *bool  `json:"enable"`
						Reflection *bool  `json:"reflection"`
					} `json:"values"`
				} `json:"resources"`
			} `json:"root_module"`
		} `json:"values"`
	}
	if err := json.Unmarshal(h.requireRun(t, "show", "-json"), &state); err != nil {
		t.Fatalf("parse mDNS Terraform state: %v", err)
	}
	for _, resource := range state.Values.Root.Resources {
		if resource.Address == "pfsense_mdns.test" && resource.Values.ID == "mdns" &&
			resource.Values.Enable != nil && *resource.Values.Enable &&
			resource.Values.Reflection != nil && *resource.Values.Reflection == reflection {
			return
		}
	}
	t.Fatal("missing or unexpected mDNS state")
}

func TestTerraformMDNSAcceptanceMock(t *testing.T) {
	terraformExecutable(t)
	var mu sync.Mutex
	enabled, reflection := false, true
	config := api.MDNSConfig{Enable: &enabled, Reflection: &reflection}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case req.URL.Path == "/api/login" && req.Method == http.MethodPost:
			token := "test-token"
			writeAcceptanceMock(t, w, api.LoginResponse{Token: &token})
		case req.Header.Get("Authorization") != "Bearer test-token":
			w.WriteHeader(http.StatusUnauthorized)
		case req.URL.Path == "/api/device/pfsense/localhost/api/services/mdns" && req.Method == http.MethodGet:
			writeAcceptanceMock(t, w, config)
		case req.URL.Path == "/api/device/pfsense/localhost/api/services/mdns" && req.Method == http.MethodPost:
			if err := json.NewDecoder(req.Body).Decode(&config); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			writeAcceptanceMock(t, w, config)
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	runMDNSAcceptance(t, acceptanceConfig{
		url: server.URL, username: "test-user", password: strings.Repeat("x", 12), insecure: true,
	})
	mu.Lock()
	defer mu.Unlock()
	if config.Enable == nil || *config.Enable {
		t.Fatal("mDNS acceptance cleanup left the service enabled")
	}
}
