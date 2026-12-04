package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/geo-gaussian/terraform-provider-pfsense-nexus/internal/api"
)

func TestAccFirewallALTQLifecycle(t *testing.T) {
	runALTQAcceptance(t, acceptanceConfigFromEnvironment(t))
}

func runALTQAcceptance(t *testing.T, config acceptanceConfig) {
	t.Helper()
	h := newAcceptanceHarness(t, config)
	h.cliConfig = prepareTerraformFixture(t, h.dir, "acceptance-altq")
	if h.altqID(t) != "" {
		t.Fatal("refusing to modify an appliance with an existing ALTQ root queue")
	}
	const address = "pfsense_firewall_altq.test"
	h.extraEnv = []string{"TF_VAR_bandwidth=100"}
	t.Cleanup(func() {
		if id := h.altqID(t); id != "" {
			tracked, err := h.resourceTracked(address)
			if err != nil {
				t.Errorf("inspect ALTQ cleanup state: %v; dispose of the appliance", err)
				return
			}
			if !tracked {
				if _, err := h.run("import", "-input=false", "-no-color", address, id); err != nil {
					t.Errorf("ALTQ cleanup import failed: %v; dispose of the appliance", err)
					return
				}
			}
		}
		if _, err := h.run("destroy", "-auto-approve", "-input=false", "-no-color"); err != nil {
			t.Errorf("ALTQ cleanup failed: %v; dispose of the appliance", err)
		}
		if h.altqID(t) != "" {
			t.Error("ALTQ cleanup left a root queue; dispose of the appliance")
		}
	})
	h.requireRun(t, "apply", "-auto-approve", "-input=false", "-no-color")
	id := h.requireALTQState(t, "100")
	h.requireRun(t, "plan", "-detailed-exitcode", "-input=false", "-no-color")
	h.extraEnv = []string{"TF_VAR_bandwidth=200"}
	h.requireIsolatedChange(t, isolatedLifecycle{}, address)
	h.requireRun(t, "apply", "-auto-approve", "-input=false", "-no-color", "change.tfplan")
	if h.requireALTQState(t, "200") != id {
		t.Fatal("ALTQ root identity changed during update")
	}
	h.requireRun(t, "state", "rm", address)
	h.requireRun(t, "import", "-input=false", "-no-color", address, id)
	h.requireALTQState(t, "200")
	h.requireRun(t, "plan", "-detailed-exitcode", "-input=false", "-no-color")
	h.deleteIsolated(t, isolatedLifecycle{kind: "firewall_altq"}, id)
	h.requireRun(t, "apply", "-refresh-only", "-auto-approve", "-input=false", "-no-color")
	if tracked, err := h.resourceTracked(address); err != nil || tracked {
		t.Fatalf("deleted ALTQ remains in state: tracked=%t, error=%v", tracked, err)
	}
	h.requireRun(t, "apply", "-auto-approve", "-input=false", "-no-color")
	h.requireALTQState(t, "200")
	h.requireRun(t, "destroy", "-auto-approve", "-input=false", "-no-color")
	if h.altqID(t) != "" {
		t.Fatal("ALTQ root remains after destruction")
	}
}

func (h *acceptanceHarness) altqID(t *testing.T) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	result, err := h.api.FirewallGetALTQWithResponse(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if result.StatusCode() != http.StatusOK || result.JSON200 == nil || result.JSON200.Altq == nil {
		t.Fatal("missing or invalid ALTQ root list")
	}
	items := *result.JSON200.Altq
	if len(items) == 0 {
		return ""
	}
	if len(items) != 1 || items[0].Name == nil || *items[0].Name == "" || items[0].IfIdent != "wan" {
		t.Fatal("unexpected ALTQ roots; dispose of the appliance")
	}
	return *items[0].Name
}

func (h *acceptanceHarness) requireALTQState(t *testing.T, bandwidth string) string {
	t.Helper()
	values := h.acceptanceResourceValues(t, "pfsense_firewall_altq.test")
	id, ok := values["name"].(string)
	if !ok || id == "" || id != h.altqID(t) || values["enabled"] != false ||
		values["if_ident"] != "wan" || values["scheduler"] != "HFSC" ||
		values["bandwidth"] != bandwidth || values["bandwidthtype"] != "Mb" {
		t.Fatal("unexpected ALTQ Terraform state")
	}
	return id
}

func TestTerraformALTQAcceptanceMock(t *testing.T) {
	terraformExecutable(t)
	var mu sync.Mutex
	var current *api.ALTQRootQueue
	updates, deletes := 0, 0
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		path := strings.TrimPrefix(req.URL.Path, "/api/device/pfsense/localhost/api")
		switch {
		case req.URL.Path == "/api/login" && req.Method == http.MethodPost:
			writeAcceptanceMock(t, w, map[string]string{"token": "test-token"})
		case req.Header.Get("Authorization") != "Bearer test-token":
			w.WriteHeader(http.StatusUnauthorized)
		case path == "/firewall/traffic-shaper/altq" && req.Method == http.MethodGet:
			items := []api.ALTQRootQueue{}
			if current != nil {
				items = append(items, *current)
			}
			writeAcceptanceMock(t, w, api.ALTQRootQueues{Altq: &items})
		case (path == "/firewall/traffic-shaper/altq" && req.Method == http.MethodPut) ||
			(path == "/firewall/traffic-shaper/altq/wan" && req.Method == http.MethodPost):
			var value api.ALTQRootQueue
			if err := json.NewDecoder(req.Body).Decode(&value); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			name := "wan"
			value.Name = &name
			current = &value
			if req.Method == http.MethodPost {
				updates++
			}
			writeAcceptanceMock(t, w, map[string]string{"msg": "ok"})
		case path == "/firewall/traffic-shaper/altq/wan" && req.Method == http.MethodDelete:
			current = nil
			deletes++
			writeAcceptanceMock(t, w, map[string]string{"msg": "ok"})
		case path == "/system/filterreload/reload" && req.Method == http.MethodPost:
			writeAcceptanceMock(t, w, map[string]string{"result": "started"})
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	runALTQAcceptance(t, acceptanceConfig{
		url: server.URL, username: "test-user", password: strings.Repeat("x", 12), insecure: true,
	})
	mu.Lock()
	defer mu.Unlock()
	if current != nil || updates != 1 || deletes != 2 {
		t.Fatalf("unexpected ALTQ lifecycle: remaining=%t updates=%d deletes=%d", current != nil, updates, deletes)
	}
}
