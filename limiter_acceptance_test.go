package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/geo-gaussian/terraform-provider-pfsense-nexus/internal/api"
)

func TestAccFirewallLimiterLifecycle(t *testing.T) {
	config := acceptanceConfigFromEnvironment(t)
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	config.name = "tf_acceptance_" + hex.EncodeToString(suffix[:])
	runLimiterAcceptance(t, config)
}

func runLimiterAcceptance(t *testing.T, config acceptanceConfig) {
	t.Helper()
	h := newAcceptanceHarness(t, config)
	h.cliConfig = prepareTerraformFixture(t, h.dir, "acceptance-limiter")
	if h.limiterExists(t) {
		t.Fatal("refusing to modify an existing limiter")
	}
	h.extraEnv = []string{"TF_VAR_limiter_name=" + config.name, "TF_VAR_limiter_description=" + h.description}
	t.Cleanup(func() {
		if h.limiterExists(t) {
			tracked, err := h.resourceTracked("pfsense_firewall_limiter.test")
			if err != nil {
				t.Errorf("inspect limiter state: %v; dispose of the appliance", err)
				return
			}
			if !tracked {
				if _, err := h.run("import", "-input=false", "-no-color",
					"pfsense_firewall_limiter.test", config.name); err != nil {
					t.Errorf("limiter cleanup import failed; dispose of the appliance: %v", err)
					return
				}
			}
		}
		if _, err := h.run("destroy", "-auto-approve", "-input=false", "-no-color"); err != nil {
			t.Errorf("limiter cleanup failed; dispose of the appliance: %v", err)
		}
		if h.limiterExists(t) {
			t.Error("limiter cleanup did not remove the limiter; dispose of the appliance")
		}
	})
	h.requireRun(t, "apply", "-auto-approve", "-input=false", "-no-color")
	h.requireLimiterState(t)
	h.requireRun(t, "plan", "-detailed-exitcode", "-input=false", "-no-color")
	h.description = "acceptance updated"
	h.extraEnv = []string{"TF_VAR_limiter_name=" + config.name, "TF_VAR_limiter_description=" + h.description}
	h.requireRun(t, "apply", "-auto-approve", "-input=false", "-no-color")
	h.requireLimiterState(t)
	h.requireRun(t, "state", "rm", "pfsense_firewall_limiter.test")
	h.requireRun(t, "import", "-input=false", "-no-color", "pfsense_firewall_limiter.test", config.name)
	h.requireLimiterState(t)
	h.requireRun(t, "plan", "-detailed-exitcode", "-input=false", "-no-color")
	h.requireRun(t, "destroy", "-auto-approve", "-input=false", "-no-color")
	if h.limiterExists(t) {
		t.Fatal("limiter remains after destruction")
	}
}

func (h *acceptanceHarness) limiterExists(t *testing.T) bool {
	t.Helper()
	result, err := h.api.FirewallGetLimiterWithResponse(context.Background())
	if err != nil {
		t.Fatalf("read firewall limiters: %v", err)
	}
	if result.StatusCode() != http.StatusOK || result.JSON200 == nil || result.JSON200.Limiter == nil {
		t.Fatalf("read firewall limiters: HTTP %d or missing list", result.StatusCode())
	}
	for _, item := range *result.JSON200.Limiter {
		if strings.EqualFold(item.Name, h.config.name) {
			return true
		}
	}
	return false
}

func (h *acceptanceHarness) requireLimiterState(t *testing.T) {
	t.Helper()
	var state struct {
		Values struct {
			Root struct {
				Resources []struct {
					Address string `json:"address"`
					Values  struct {
						Name        string `json:"name"`
						Description string `json:"description"`
						Enabled     *bool  `json:"enabled"`
						Mask        string `json:"mask"`
						Aqm         string `json:"aqm"`
						Sched       string `json:"sched"`
						Bandwidth   []struct {
							Bw      int    `json:"bw"`
							Bwscale string `json:"bwscale"`
						} `json:"bandwidth"`
					} `json:"values"`
				} `json:"resources"`
			} `json:"root_module"`
		} `json:"values"`
	}
	if err := json.Unmarshal(h.requireRun(t, "show", "-json"), &state); err != nil {
		t.Fatalf("parse limiter Terraform state: %v", err)
	}
	for _, item := range state.Values.Root.Resources {
		value := item.Values
		if item.Address == "pfsense_firewall_limiter.test" && value.Name == h.config.name &&
			value.Description == h.description && value.Enabled != nil && !*value.Enabled &&
			value.Mask == "none" && value.Aqm == "droptail" && value.Sched == "fifo" && len(value.Bandwidth) == 1 &&
			value.Bandwidth[0].Bw == 100 && value.Bandwidth[0].Bwscale == "Mb" {
			return
		}
	}
	t.Fatal("missing or unexpected firewall limiter state")
}

func TestTerraformLimiterAcceptanceMock(t *testing.T) {
	terraformExecutable(t)
	var mu sync.Mutex
	var current *api.Limiter
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		path := strings.TrimPrefix(req.URL.Path, "/api/device/pfsense/localhost/api")
		switch {
		case req.URL.Path == "/api/login" && req.Method == http.MethodPost:
			token := "test-token"
			writeAcceptanceMock(t, w, api.LoginResponse{Token: &token})
		case req.Header.Get("Authorization") != "Bearer test-token":
			w.WriteHeader(http.StatusUnauthorized)
		case path == "/firewall/traffic-shaper/limiter" && req.Method == http.MethodGet:
			items := []api.Limiter{}
			if current != nil {
				items = append(items, *current)
			}
			writeAcceptanceMock(t, w, api.Limiters{Limiter: &items})
		case (path == "/firewall/traffic-shaper/limiter" && req.Method == http.MethodPut) ||
			(path == "/firewall/traffic-shaper/limiter/test-limiter" && req.Method == http.MethodPost):
			var value api.Limiter
			if err := json.NewDecoder(req.Body).Decode(&value); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			current = &value
			writeAcceptanceMock(t, w, api.PfsenseResult{Msg: "ok"})
		case path == "/firewall/traffic-shaper/limiter/test-limiter" && req.Method == http.MethodDelete:
			current = nil
			writeAcceptanceMock(t, w, api.PfsenseResult{Msg: "ok"})
		case path == "/system/filterreload/reload" && req.Method == http.MethodPost:
			result := "started"
			writeAcceptanceMock(t, w, api.Result{Result: &result})
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	runLimiterAcceptance(t, acceptanceConfig{
		url: server.URL, username: "test-user", password: strings.Repeat("x", 12), insecure: true, name: "test-limiter",
	})
	mu.Lock()
	defer mu.Unlock()
	if current != nil {
		t.Fatal("limiter acceptance cleanup left a limiter")
	}
}
