package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/geo-gaussian/terraform-provider-pfsense-nexus/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

func TestAccDataSources(t *testing.T) {
	runDataSourcesAcceptance(t, acceptanceConfigFromEnvironment(t))
}

func runDataSourcesAcceptance(t *testing.T, config acceptanceConfig) {
	t.Helper()
	h := newAcceptanceHarness(t, config)
	h.cliConfig = prepareTerraformFixture(t, h.dir, "acceptance-data-sources")
	h.requireRun(t, "apply", "-auto-approve", "-input=false", "-no-color")
	var state struct {
		Values struct {
			Root struct {
				Resources []struct {
					Type   string                     `json:"type"`
					Values map[string]json.RawMessage `json:"values"`
				} `json:"resources"`
			} `json:"root_module"`
		} `json:"values"`
	}
	if err := json.Unmarshal(h.requireRun(t, "show", "-json"), &state); err != nil {
		t.Fatalf("parse data source state: %v", err)
	}
	expected := make(map[string]bool)
	for _, factory := range provider.New("acceptance")().DataSources(context.Background()) {
		var metadata datasource.MetadataResponse
		factory().Metadata(context.Background(), datasource.MetadataRequest{ProviderTypeName: "pfsense"}, &metadata)
		expected[metadata.TypeName] = false
	}
	// The rendered tunnel configuration requires an existing WireGuard tunnel.
	delete(expected, "pfsense_wireguard_tunnel_conf")
	// The firmware endpoint is unavailable on the disposable AWS appliance.
	delete(expected, "pfsense_firmware_info")
	t.Log("pfsense_firmware_info is excluded: firmware information is unavailable on the AWS appliance")
	for _, item := range state.Values.Root.Resources {
		if _, ok := expected[item.Type]; !ok {
			t.Errorf("unexpected data source in state: %s", item.Type)
			continue
		}
		expected[item.Type] = true
		if item.Type == "pfsense_firewall_aliases" {
			var aliases []json.RawMessage
			if err := json.Unmarshal(item.Values["aliases"], &aliases); err != nil {
				t.Error("firewall aliases did not return a list or null")
			}
			continue
		}
		var payload string
		if err := json.Unmarshal(item.Values["json"], &payload); err != nil || !json.Valid([]byte(payload)) ||
			strings.TrimSpace(payload) == "null" {
			t.Errorf("%s did not return valid, non-null JSON", item.Type)
		}
	}
	for name, found := range expected {
		if !found {
			t.Errorf("data source missing from state: %s", name)
		}
	}
}

func TestTerraformDataSourcesAcceptanceMock(t *testing.T) {
	terraformExecutable(t)
	login, err := os.ReadFile("tests/terraform/acceptance-data-sources/login.json")
	if err != nil {
		t.Fatal(err)
	}
	response, err := os.ReadFile("tests/terraform/acceptance-data-sources/response.json")
	if err != nil {
		t.Fatal(err)
	}
	aliases, err := os.ReadFile("tests/terraform/acceptance-data-sources/aliases.json")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/login" && r.Method == http.MethodPost {
			_, _ = w.Write(login)
			return
		}
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "Bearer test-token" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/api/device/pfsense/localhost/api/") {
			http.Error(w, fmt.Sprintf("unexpected path %s", r.URL.Path), http.StatusNotFound)
			return
		}
		if r.URL.Path == "/api/device/pfsense/localhost/api/system/firmware" {
			t.Error("firmware information must not be queried by the AWS acceptance fixture")
			http.Error(w, "firmware unavailable", http.StatusBadRequest)
			return
		}
		if r.URL.Path == "/api/device/pfsense/localhost/api/aliases" {
			_, _ = w.Write(aliases)
		} else {
			_, _ = w.Write(response)
		}
	}))
	defer server.Close()
	runDataSourcesAcceptance(t, acceptanceConfig{
		url: server.URL, username: "test-user", password: strings.Repeat("x", 12), insecure: true,
	})
}
