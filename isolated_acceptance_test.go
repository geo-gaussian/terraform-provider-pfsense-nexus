package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

type isolatedLifecycle struct {
	kind, ownerKey, listKey, itemKey     string
	endpoint, createMethod, updateMethod string
	replacement                          bool
}

var isolatedLifecycles = []isolatedLifecycle{
	{kind: "haproxy_resolver", ownerKey: "name", listKey: "resolvers",
		endpoint: "/ports/haproxy/resolvers", createMethod: "POST", updateMethod: "POST"},
	{kind: "firewall_pflow_exporter", ownerKey: "descr", listKey: "exporters",
		endpoint: "/firewall/pflow/exporters", createMethod: "POST", updateMethod: "PUT"},
	{kind: "firewall_virtual_ip", ownerKey: "descr", listKey: "virtualips",
		endpoint: "/firewall/virtualip", createMethod: "POST", updateMethod: "PUT"},
	{kind: "firewall_nat_npt", ownerKey: "descr", listKey: "rules",
		endpoint: "/firewall/nat/npt", createMethod: "PUT", replacement: true},
	{kind: "firewall_nat_one_to_one", ownerKey: "descr", listKey: "rules",
		endpoint: "/firewall/nat/onetoone", createMethod: "PUT", replacement: true},
	{kind: "firewall_nat_port_forward", ownerKey: "descr", listKey: "rules", itemKey: "rule",
		endpoint: "/firewall/nat/port-forward", createMethod: "PUT", updateMethod: "POST"},
}

func TestAccIsolatedLifecycles(t *testing.T) {
	config := acceptanceConfigFromEnvironment(t)
	for _, spec := range isolatedLifecycles {
		t.Run(spec.kind, func(t *testing.T) {
			var suffix [8]byte
			if _, err := rand.Read(suffix[:]); err != nil {
				t.Fatal(err)
			}
			config.name = "tf_acceptance_" + hex.EncodeToString(suffix[:])
			runIsolatedLifecycle(t, config, spec)
		})
	}
}

func runIsolatedLifecycle(t *testing.T, config acceptanceConfig, spec isolatedLifecycle) {
	t.Helper()
	h := newAcceptanceHarness(t, config)
	h.cliConfig = prepareTerraformFixture(t, h.dir, "acceptance-"+spec.kind)
	address := "pfsense_" + spec.kind + ".test"
	h.extraEnv = []string{"TF_VAR_object_name=" + config.name}
	if h.isolatedID(t, spec) != "" {
		t.Fatal("refusing to modify an existing acceptance object")
	}
	t.Cleanup(func() { h.cleanupIsolated(t, spec, address) })
	h.requireRun(t, "apply", "-auto-approve", "-input=false", "-no-color")
	id := h.requireIsolatedState(t, spec, config.name)
	h.requireRun(t, "plan", "-detailed-exitcode", "-input=false", "-no-color")
	h.extraEnv = []string{"TF_VAR_object_name=" + config.name + "_updated"}
	h.requireIsolatedChange(t, spec, address)
	h.requireRun(t, "apply", "-auto-approve", "-input=false", "-no-color", "change.tfplan")
	updatedID := h.requireIsolatedState(t, spec, config.name+"_updated")
	if !spec.replacement && spec.kind != "haproxy_resolver" && id != updatedID {
		t.Fatal("resource ID changed during an in-place update")
	}
	h.requireRun(t, "state", "rm", address)
	h.requireRun(t, "import", "-input=false", "-no-color", address, updatedID)
	h.requireIsolatedState(t, spec, config.name+"_updated")
	h.requireRun(t, "plan", "-detailed-exitcode", "-input=false", "-no-color")
	h.deleteIsolated(t, spec, updatedID)
	if h.isolatedID(t, spec) != "" {
		t.Fatal("out-of-band deletion did not remove the acceptance object")
	}
	h.requireRun(t, "apply", "-refresh-only", "-auto-approve", "-input=false", "-no-color")
	if tracked, err := h.resourceTracked(address); err != nil || tracked {
		t.Fatalf("out-of-band deletion remains in Terraform state: tracked=%t, error=%v", tracked, err)
	}
	h.requireRun(t, "apply", "-auto-approve", "-input=false", "-no-color")
	h.requireIsolatedState(t, spec, config.name+"_updated")
	h.requireRun(t, "destroy", "-auto-approve", "-input=false", "-no-color")
	if h.isolatedID(t, spec) != "" {
		t.Fatal("acceptance object remains after destruction")
	}
}

func (h *acceptanceHarness) cleanupIsolated(t *testing.T, spec isolatedLifecycle, address string) {
	t.Helper()
	if id := h.isolatedID(t, spec); id != "" {
		tracked, err := h.resourceTracked(address)
		if err != nil {
			t.Errorf("inspect cleanup state: %v; dispose of the appliance", err)
			return
		}
		if !tracked {
			if _, err := h.run("import", "-input=false", "-no-color", address, id); err != nil {
				t.Errorf("cleanup import failed: %v; dispose of the appliance", err)
				return
			}
		}
	}
	if _, err := h.run("destroy", "-auto-approve", "-input=false", "-no-color"); err != nil {
		t.Errorf("cleanup failed: %v; dispose of the appliance", err)
	}
	if h.isolatedID(t, spec) != "" {
		t.Error("cleanup left an acceptance object; dispose of the appliance")
	}
}

func (h *acceptanceHarness) requireIsolatedChange(t *testing.T, spec isolatedLifecycle, address string) {
	t.Helper()
	h.requireRun(t, "plan", "-out=change.tfplan", "-input=false", "-no-color")
	var plan struct {
		Changes []struct {
			Address string `json:"address"`
			Change  struct {
				Actions      []string `json:"actions"`
				ReplacePaths [][]any  `json:"replace_paths"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal(h.requireRun(t, "show", "-json", "change.tfplan"), &plan); err != nil {
		t.Fatal(err)
	}
	want := []string{"update"}
	if spec.replacement {
		want = []string{"delete", "create"}
	}
	for _, change := range plan.Changes {
		if change.Address == address {
			if !reflect.DeepEqual(change.Change.Actions, want) {
				t.Fatalf("expected %v, got %v for %s; replacement paths: %v",
					want, change.Change.Actions, address, change.Change.ReplacePaths)
			}
			return
		}
	}
	t.Fatalf("missing expected %v lifecycle change for %s", want, address)
}

func (h *acceptanceHarness) requireIsolatedState(t *testing.T, spec isolatedLifecycle, owner string) string {
	t.Helper()
	values := h.acceptanceResourceValues(t, "pfsense_"+spec.kind+".test")
	expected := isolatedExpected(t, spec)
	expected[spec.ownerKey] = owner
	for key, value := range expected {
		if !containsAcceptanceValue(values[key], value) {
			t.Fatalf("unexpected %s state attribute %s", spec.kind, key)
		}
	}
	id, ok := values["id"].(string)
	if !ok || strings.TrimSpace(id) == "" || id != h.isolatedID(t, spec) {
		t.Fatal("Terraform state ID does not match the appliance")
	}
	return id
}

func (h *acceptanceHarness) acceptanceResourceValues(t *testing.T, address string) map[string]any {
	t.Helper()
	var state struct {
		Values struct {
			Root struct {
				Resources []struct {
					Address string         `json:"address"`
					Values  map[string]any `json:"values"`
				} `json:"resources"`
			} `json:"root_module"`
		} `json:"values"`
	}
	if err := json.Unmarshal(h.requireRun(t, "show", "-json"), &state); err != nil {
		t.Fatal(err)
	}
	for _, item := range state.Values.Root.Resources {
		if item.Address == address {
			return item.Values
		}
	}
	t.Fatal("acceptance resource missing from Terraform state")
	return nil
}

func containsAcceptanceValue(actual, expected any) bool {
	if object, ok := expected.(map[string]any); ok {
		got, ok := actual.(map[string]any)
		if !ok {
			return false
		}
		for key, value := range object {
			if !containsAcceptanceValue(got[key], value) {
				return false
			}
		}
		return true
	}
	return reflect.DeepEqual(actual, expected)
}

func isolatedExpected(t *testing.T, spec isolatedLifecycle) map[string]any {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("tests", "terraform", "acceptance-"+spec.kind, "expected.json"))
	if err != nil {
		t.Fatal(err)
	}
	var expected map[string]any
	if err := json.Unmarshal(data, &expected); err != nil || expected == nil {
		t.Fatalf("invalid acceptance expectations: %v", err)
	}
	return expected
}

type acceptanceAPIResponse interface {
	StatusCode() int
	GetBody() []byte
}

func (h *acceptanceHarness) isolatedID(t *testing.T, spec isolatedLifecycle) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var result acceptanceAPIResponse
	var err error
	switch spec.kind {
	case "haproxy_resolver":
		result, err = h.api.GetHaproxyResolversWithResponse(ctx)
	case "firewall_pflow_exporter":
		result, err = h.api.FirewallGetPFlowWithResponse(ctx)
	case "firewall_virtual_ip":
		result, err = h.api.FirewallGetVirtualIPsWithResponse(ctx)
	case "firewall_nat_npt":
		result, err = h.api.FirewallGetNATNptWithResponse(ctx)
	case "firewall_nat_one_to_one":
		result, err = h.api.FirewallGetNAT1To1RulesWithResponse(ctx)
	case "firewall_nat_port_forward":
		result, err = h.api.FirewallGetNATWithResponse(ctx)
	default:
		t.Fatalf("unsupported acceptance resource %s", spec.kind)
	}
	if err != nil {
		t.Fatalf("read acceptance objects: %v", err)
	}
	if result.StatusCode() != http.StatusOK {
		t.Fatalf("read acceptance objects: HTTP %d", result.StatusCode())
	}
	var root map[string]json.RawMessage
	var items []map[string]any
	if err := json.Unmarshal(result.GetBody(), &root); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(root[spec.listKey], &items); err != nil || items == nil {
		t.Fatalf("missing or invalid acceptance object list: %v", err)
	}
	id := ""
	for _, item := range items {
		if spec.itemKey != "" {
			nested, ok := item[spec.itemKey].(map[string]any)
			if !ok {
				continue
			}
			item = nested
		}
		if item[spec.ownerKey] != h.config.name && item[spec.ownerKey] != h.config.name+"_updated" {
			continue
		}
		value, ok := item["id"].(string)
		if !ok || strings.TrimSpace(value) == "" || id != "" {
			t.Fatal("missing or ambiguous acceptance object ID")
		}
		id = value
	}
	return id
}

func (h *acceptanceHarness) deleteIsolated(t *testing.T, spec isolatedLifecycle, id string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	var result acceptanceAPIResponse
	var err error
	switch spec.kind {
	case "haproxy_resolver":
		result, err = h.api.DeleteHaproxyResolverWithResponse(ctx, id)
	case "firewall_pflow_exporter":
		result, err = h.api.FirewallDeletePFlowExporterWithResponse(ctx, id)
	case "firewall_virtual_ip":
		result, err = h.api.FirewallDeleteVirtualIPWithResponse(ctx, id)
	case "firewall_nat_npt":
		result, err = h.api.FirewallDeleteNATNptRulesWithResponse(ctx, id)
	case "firewall_nat_one_to_one":
		result, err = h.api.FirewallDeleteNAT1To1RulesWithResponse(ctx, id)
	case "firewall_nat_port_forward":
		result, err = h.api.FirewallDeleteNATWithResponse(ctx, id)
	case "firewall_altq":
		result, err = h.api.FirewallDeleteALTQWithResponse(ctx, id)
	default:
		t.Fatalf("unsupported acceptance resource %s", spec.kind)
	}
	if err != nil || result.StatusCode() != http.StatusOK {
		t.Fatalf("out-of-band deletion failed: %v; dispose of the appliance", err)
	}
	if spec.kind == "haproxy_resolver" {
		applied, applyErr := h.api.ApplyHaproxyConfigWithResponse(ctx)
		if applyErr != nil {
			t.Fatal(applyErr)
		}
		if applied.StatusCode() != http.StatusOK || applied.JSON200 == nil ||
			applied.JSON200.Result == nil || strings.TrimSpace(*applied.JSON200.Result) == "" ||
			(applied.JSON200.Errors != nil && strings.TrimSpace(*applied.JSON200.Errors) != "") {
			t.Fatal("HAProxy apply did not confirm successful out-of-band deletion")
		}
		switch strings.ToLower(strings.TrimSpace(*applied.JSON200.Result)) {
		case "error", "failed", "failure":
			t.Fatal("HAProxy apply reported failed out-of-band deletion")
		}
	} else {
		reloaded, reloadErr := h.api.DoFilterReloadWithResponse(ctx)
		if reloadErr != nil {
			t.Fatal(reloadErr)
		}
		if reloaded.StatusCode() != http.StatusOK || reloaded.JSON200 == nil ||
			reloaded.JSON200.Result == nil || strings.TrimSpace(*reloaded.JSON200.Result) == "" {
			t.Fatal("filter reload did not confirm out-of-band deletion")
		}
	}
}
