package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestAccListResources(t *testing.T) {
	if os.Getenv("TF_ACC") != "1" {
		t.Skip("set TF_ACC=1 to run live acceptance tests")
	}
	if os.Getenv("PFSENSE_ACC_DISPOSABLE") != "1" {
		t.Fatal("set PFSENSE_ACC_DISPOSABLE=1 only for an isolated, disposable appliance")
	}
	url, username, password := os.Getenv("PFSENSE_ACC_URL"), os.Getenv("PFSENSE_ACC_USERNAME"),
		os.Getenv("PFSENSE_ACC_PASSWORD")
	if url == "" || username == "" || password == "" {
		t.Fatal("PFSENSE_ACC_URL, PFSENSE_ACC_USERNAME and PFSENSE_ACC_PASSWORD are required")
	}
	insecure := os.Getenv("PFSENSE_ACC_INSECURE")
	if insecure == "" {
		insecure = "false"
	}
	if insecure != "true" && insecure != "false" {
		t.Fatal("PFSENSE_ACC_INSECURE must be true or false")
	}
	if _, err := exec.LookPath("terraform"); err != nil {
		t.Fatal("Terraform CLI is required for acceptance tests")
	}
	runListAcceptance(t, url, username, password, insecure, true)
}

func TestTerraformListAcceptanceMock(t *testing.T) {
	var unexpected atomic.Bool
	var aliasDetails atomic.Int32
	server := httptest.NewTLSServer(queryFixtureHandler(t, &unexpected, &aliasDetails))
	defer server.Close()
	runListAcceptance(t, server.URL, "test-user", strings.Repeat("x", 12), "true", false)
	if unexpected.Load() || aliasDetails.Load() != 0 {
		t.Fatal("identity-only query sent an unexpected request")
	}
}

func TestTerraformListAcceptanceLiveFixtureMock(t *testing.T) {
	var unexpected atomic.Bool
	var aliasDetails atomic.Int32
	server := httptest.NewTLSServer(queryFixtureHandler(t, &unexpected, &aliasDetails))
	defer server.Close()
	runListAcceptance(t, server.URL, "test-user", strings.Repeat("x", 12), "true", true)
	if unexpected.Load() || aliasDetails.Load() != 0 {
		t.Fatal("identity-only query sent an unexpected request")
	}
}

func runListAcceptance(t *testing.T, url, username, password, insecure string, live bool) {
	t.Helper()
	queryFile := "examples/discovery/discover.tfquery.hcl"
	if live {
		queryFile = "tests/terraform/list/acceptance.tfquery.hcl"
	}
	terraform, dir := prepareTerraformQueryFixture(t, queryFile)
	query, err := os.ReadFile(filepath.Join(dir, "discover.tfquery.hcl"))
	if err != nil {
		t.Fatal(err)
	}
	expected := make(map[string]bool)
	for _, factory := range New("acceptance")().Resources(context.Background()) {
		var metadata resource.MetadataResponse
		factory().Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "pfsense"}, &metadata)
		if live && (metadata.TypeName == "pfsense_firewall_rule" || metadata.TypeName == "pfsense_haproxy_resolver") {
			continue
		}
		if !strings.Contains(string(query), `list "`+metadata.TypeName+`"`) {
			t.Errorf("discovery fixture omits %s", metadata.TypeName)
		}
		expected[metadata.TypeName] = false
	}
	run := func(args ...string) []byte {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		cmd := exec.CommandContext(ctx, terraform, args...)
		cmd.Dir = dir
		for _, entry := range os.Environ() {
			key, _, _ := strings.Cut(entry, "=")
			if !strings.HasPrefix(key, "TF_") {
				cmd.Env = append(cmd.Env, entry)
			}
		}
		cmd.Env = append(cmd.Env,
			"TF_CLI_CONFIG_FILE="+filepath.Join(dir, "terraform.tfrc"),
			"TF_IN_AUTOMATION=1", "TF_INPUT=0", "TF_VAR_nexus_url="+url, "TF_VAR_nexus_username="+username,
			"TF_VAR_nexus_password="+password, "TF_VAR_nexus_insecure="+insecure,
		)
		output, err := cmd.CombinedOutput()
		if err != nil {
			if args[0] == "query" {
				t.Fatalf("terraform query: %v; diagnostics: %s", err, queryDiagnostics(output))
			}
			t.Fatalf("terraform %s: %v\n%s", strings.Join(args, " "), err,
				strings.ReplaceAll(string(output), password, "[redacted]"))
		}
		return output
	}
	run("init", "-input=false", "-no-color")
	checkListResults(t, run("query", "-json"), expected)
}

func queryDiagnostics(output []byte) string {
	decoder := json.NewDecoder(bytes.NewReader(output))
	var summaries []string
	for {
		var event struct {
			Type       string `json:"type"`
			Diagnostic struct {
				Summary string `json:"summary"`
			} `json:"diagnostic"`
		}
		err := decoder.Decode(&event)
		if err == io.EOF {
			break
		}
		if err != nil {
			return "invalid output withheld because it may contain resource identifiers"
		}
		if event.Type == "diagnostic" && event.Diagnostic.Summary != "" {
			summaries = append(summaries, event.Diagnostic.Summary)
		}
	}
	if len(summaries) == 0 {
		return "no diagnostic summary; output withheld because it may contain resource identifiers"
	}
	return strings.Join(summaries, "; ")
}

func TestQueryDiagnosticsWithholdsResults(t *testing.T) {
	var output bytes.Buffer
	encoder := json.NewEncoder(&output)
	for _, event := range []map[string]any{
		{"type": "list_resource_found", "identity": "private-result"},
		{"type": "diagnostic", "diagnostic": map[string]string{"summary": "query failed", "detail": "private-detail"}},
	} {
		if err := encoder.Encode(event); err != nil {
			t.Fatal(err)
		}
	}
	if got := queryDiagnostics(output.Bytes()); got != "query failed" {
		t.Fatalf("unexpected query diagnostics: %q", got)
	}
	if got := queryDiagnostics([]byte("private-output")); strings.Contains(got, "private-output") {
		t.Fatal("malformed query output was not withheld")
	}
}

func checkListResults(t *testing.T, output []byte, expected map[string]bool) {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(output))
	found := map[string]bool{"pfsense_mdns": false, "pfsense_wireguard_settings": false}
	for {
		var event struct {
			Type     string `json:"type"`
			Complete struct {
				ResourceType string `json:"resource_type"`
			} `json:"list_complete"`
			Found struct {
				ResourceType string            `json:"resource_type"`
				Identity     map[string]string `json:"identity"`
			} `json:"list_resource_found"`
		}
		err := decoder.Decode(&event)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("parse Terraform query output: %v", err)
		}
		switch event.Type {
		case "list_complete":
			if _, ok := expected[event.Complete.ResourceType]; !ok {
				t.Errorf("unexpected list result for %s", event.Complete.ResourceType)
			} else {
				expected[event.Complete.ResourceType] = true
			}
		case "list_resource_found":
			if event.Found.ResourceType == "pfsense_mdns" && event.Found.Identity["id"] == "mdns" {
				found[event.Found.ResourceType] = true
			}
			if event.Found.ResourceType == "pfsense_wireguard_settings" && event.Found.Identity["id"] == "wireguard" {
				found[event.Found.ResourceType] = true
			}
		}
	}
	for name, completed := range expected {
		if !completed {
			t.Errorf("query did not complete for %s", name)
		}
	}
	for name, present := range found {
		if !present {
			t.Errorf("query did not find the %s singleton", name)
		}
	}
}
