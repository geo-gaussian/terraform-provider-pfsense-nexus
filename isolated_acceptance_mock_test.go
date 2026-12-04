package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestTerraformIsolatedLifecyclesMock(t *testing.T) {
	terraformExecutable(t)
	for _, spec := range isolatedLifecycles {
		t.Run(spec.kind, func(t *testing.T) {
			runIsolatedLifecycleMock(t, spec)
		})
	}
}

func runIsolatedLifecycleMock(t *testing.T, spec isolatedLifecycle) {
	t.Helper()
	var mu sync.Mutex
	var current map[string]any
	ownedID := "owned"
	creates, updates, deletes, reloads := 0, 0, 0, 0
	listPath := spec.endpoint
	if spec.kind == "firewall_pflow_exporter" {
		listPath = "/firewall/pflow"
	}
	foreign := map[string]any{"id": "foreign", spec.ownerKey: "unrelated"}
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
		case path == listPath && req.Method == http.MethodGet:
			items := []map[string]any{foreign}
			if current != nil {
				items = append(items, current)
			}
			if spec.itemKey != "" {
				for i, item := range items {
					items[i] = map[string]any{spec.itemKey: item}
				}
			}
			writeAcceptanceMock(t, w, map[string]any{spec.listKey: items})
		case path == spec.endpoint && req.Method == spec.createMethod:
			if current != nil {
				t.Error("create attempted while the acceptance object still existed")
				w.WriteHeader(http.StatusConflict)
				return
			}
			current = decodeIsolatedMock(t, w, req)
			if current == nil {
				return
			}
			ownedID = "owned"
			current["id"] = ownedID
			creates++
			writeIsolatedMutation(t, w, spec, current)
		case path == spec.endpoint+"/"+ownedID && req.Method == spec.updateMethod:
			if current == nil {
				t.Error("update attempted after deletion")
				w.WriteHeader(http.StatusNotFound)
				return
			}
			current = decodeIsolatedMock(t, w, req)
			if current == nil {
				return
			}
			if spec.kind == "haproxy_resolver" {
				ownedID = "owned_updated"
			}
			current["id"] = ownedID
			updates++
			writeIsolatedMutation(t, w, spec, current)
		case path == spec.endpoint+"/"+ownedID && req.Method == http.MethodDelete:
			if current == nil {
				t.Error("delete attempted after deletion")
				w.WriteHeader(http.StatusNotFound)
				return
			}
			current = nil
			deletes++
			writeAcceptanceMock(t, w, map[string]string{"result": "ok"})
		case (path == "/system/filterreload/reload" || path == "/ports/haproxy/apply") &&
			req.Method == http.MethodPost:
			reloads++
			writeAcceptanceMock(t, w, map[string]string{"result": "ok"})
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	runIsolatedLifecycle(t, acceptanceConfig{
		url: server.URL, username: "test-user", password: strings.Repeat("x", 12),
		insecure: true, name: "test_owned",
	}, spec)
	mu.Lock()
	defer mu.Unlock()
	wantCreates, wantUpdates := 2, 1
	if spec.replacement {
		wantCreates, wantUpdates = 3, 0
	}
	if current != nil || creates != wantCreates || updates != wantUpdates || deletes != wantCreates ||
		reloads != creates+updates+deletes {
		t.Fatalf("unexpected lifecycle: object=%v creates=%d updates=%d deletes=%d reloads=%d",
			current != nil, creates, updates, deletes, reloads)
	}
}

func writeIsolatedMutation(t *testing.T, w http.ResponseWriter, spec isolatedLifecycle, current map[string]any) {
	t.Helper()
	switch spec.kind {
	case "firewall_pflow_exporter":
		writeAcceptanceMock(t, w, map[string]string{"msg": "ok"})
	case "firewall_nat_npt", "firewall_nat_one_to_one":
		writeAcceptanceMock(t, w, map[string]any{"rules": []map[string]any{current}})
	case "firewall_nat_port_forward":
		writeAcceptanceMock(t, w, map[string]any{"rules": []map[string]any{{"rule": current}}})
	default:
		writeAcceptanceMock(t, w, current)
	}
}

func decodeIsolatedMock(t *testing.T, w http.ResponseWriter, req *http.Request) map[string]any {
	t.Helper()
	var value map[string]any
	if err := json.NewDecoder(req.Body).Decode(&value); err != nil || value == nil {
		t.Errorf("invalid lifecycle request: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return nil
	}
	return value
}
