package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/geo-gaussian/terraform-provider-pfsense-nexus/internal/client"
)

type setupCase struct {
	name, target, replacement             string
	status                                int
	preinstalled, cancelWait, afterCreate bool
	wantError                             string
}

func setupServer(t *testing.T, tc setupCase) (*httptest.Server, *int) {
	t.Helper()
	data, err := os.ReadFile("_fixtures/responses.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures map[string]json.RawMessage
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	login, err := os.ReadFile("../../tests/terraform/acceptance-data-sources/login.json")
	if err != nil {
		t.Fatal(err)
	}
	reads, writes := 0, 0
	configured := false
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/login" {
			_, _ = w.Write(login)
			return
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("setup request was not authenticated")
		}
		path := strings.TrimPrefix(r.URL.Path, "/api/device/pfsense/localhost/api")
		key := r.Method + " " + path
		responses := map[string]string{
			"GET /ports/haproxy/global":        "global",
			"GET /ports/haproxy/resolvers":     "empty",
			"POST /services/upnp":              "result",
			"GET /services/upnp":               "upnp",
			"POST /system/package/install":     "progress",
			"GET /system/package/progress":     "progress",
			"POST /ports/haproxy/resolvers":    "resolver",
			"POST /ports/haproxy/global":       "enabled",
			"POST /ports/haproxy/apply":        "result",
			"GET /ports/haproxy/resolverstats": "stats",
		}
		name, ok := responses[key]
		if key == "GET /ports/haproxy/resolvers" && configured {
			name = "configured_resolvers"
		}
		if key == "GET /system/package/installed" {
			reads++
			name, ok = "packages", true
			if tc.preinstalled || reads >= 3 {
				name = "installed"
			}
		}
		if !ok {
			t.Errorf("unexpected setup request: %s", key)
			http.Error(w, "unexpected request", http.StatusNotFound)
			return
		}
		if r.Method == http.MethodPost {
			writes++
			checkSetupRequest(t, r, key, fixtures)
			if path == "/ports/haproxy/global" {
				configured = false
			}
			if path == "/ports/haproxy/resolvers" {
				configured = true
			}
		}
		if key == tc.target && (!tc.afterCreate || configured) {
			if tc.status != 0 {
				w.WriteHeader(tc.status)
			}
			if tc.replacement != "" {
				name = tc.replacement
			}
		}
		_, _ = w.Write(fixtures[name])
	}))
	return server, &writes
}

func checkSetupRequest(t *testing.T, r *http.Request, key string, fixtures map[string]json.RawMessage) {
	t.Helper()
	names := map[string]string{
		"POST /services/upnp":           "upnp_request",
		"POST /ports/haproxy/resolvers": "resolver_request",
		"POST /system/package/install":  "install_request",
	}
	name, ok := names[key]
	if !ok {
		return
	}
	var got, want any
	if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(fixtures[name], &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s body = %#v, want %#v", key, got, want)
	}
}

func TestSetup(t *testing.T) {
	cases := []setupCase{
		{name: "install and configure"},
		{name: "already installed package", preinstalled: true},
		{name: "global read failure", target: "GET /ports/haproxy/global", status: 500, wantError: "HTTP 500"},
		{name: "resolver read failure", target: "GET /ports/haproxy/resolvers", status: 400, wantError: "HTTP 400"},
		{name: "existing service", target: "GET /ports/haproxy/global",
			replacement: "enabled", wantError: "refuses existing"},
		{name: "existing resolver", target: "GET /ports/haproxy/resolvers",
			replacement: "resolvers", wantError: "refuses existing"},
		{name: "UPnP write failure", target: "POST /services/upnp", status: 400, wantError: "HTTP 400"},
		{name: "UPnP missing confirmation", target: "POST /services/upnp",
			replacement: "empty", wantError: "confirm success"},
		{name: "UPnP read failure", target: "GET /services/upnp", status: 400, wantError: "HTTP 400"},
		{name: "UPnP missing configuration", target: "GET /services/upnp",
			replacement: "empty", wantError: "must remain disabled"},
		{name: "UPnP enabled unexpectedly", target: "GET /services/upnp",
			replacement: "unsafe_upnp", wantError: "must remain disabled"},
		{name: "package lookup failure", target: "GET /system/package/installed", status: 400, wantError: "HTTP 400"},
		{name: "package list missing", target: "GET /system/package/installed",
			replacement: "empty", wantError: "list is missing"},
		{name: "install failure", target: "POST /system/package/install", status: 400, wantError: "HTTP 400"},
		{name: "missing install progress", target: "POST /system/package/install",
			replacement: "empty", wantError: "progress is missing"},
		{name: "installation error", target: "GET /system/package/progress",
			replacement: "failed_progress", wantError: "installation failed"},
		{name: "progress lookup failure", target: "GET /system/package/progress", status: 400, wantError: "HTTP 400"},
		{name: "installation timeout", cancelWait: true, wantError: "wait for HAProxy"},
		{name: "resolver create failure", target: "POST /ports/haproxy/resolvers", status: 400, wantError: "HTTP 400"},
		{name: "resolver identifier missing", target: "POST /ports/haproxy/resolvers",
			replacement: "empty", wantError: "no identifier"},
		{name: "resolver verification failure", target: "GET /ports/haproxy/resolvers",
			afterCreate: true, status: 400, wantError: "HTTP 400"},
		{name: "resolver not retained", target: "GET /ports/haproxy/resolvers",
			afterCreate: true, replacement: "empty", wantError: "not retained"},
		{name: "enable failure", target: "POST /ports/haproxy/global", status: 400, wantError: "HTTP 400"},
		{name: "enable unconfirmed", target: "POST /ports/haproxy/global",
			replacement: "global", wantError: "not confirmed"},
		{name: "apply failure", target: "POST /ports/haproxy/apply", status: 400, wantError: "HTTP 400"},
		{name: "HTTP 200 apply error", target: "POST /ports/haproxy/apply",
			replacement: "apply_errors", wantError: "could not be applied"},
		{name: "apply result missing", target: "POST /ports/haproxy/apply",
			replacement: "empty", wantError: "could not be applied"},
		{name: "statistics failure", target: "GET /ports/haproxy/resolverstats", status: 400, wantError: "HTTP 400"},
		{name: "statistics missing", target: "GET /ports/haproxy/resolverstats",
			replacement: "empty", wantError: "statistics are missing"},
		{name: "statistics omit resolver", target: "GET /ports/haproxy/resolverstats",
			replacement: "stats_no_resolver", wantError: "omit the acceptance resolver"},
		{name: "null response", target: "GET /ports/haproxy/global", replacement: "null", wantError: "returned null"},
		{name: "invalid response", target: "GET /ports/haproxy/global", replacement: "invalid", wantError: "decode"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server, writes := setupServer(t, tc)
			defer server.Close()
			c, err := client.New(server.URL, "test-user", strings.Repeat("x", 12), true)
			if err != nil {
				t.Fatal(err)
			}
			wait := func(context.Context) error {
				if tc.cancelWait {
					return context.DeadlineExceeded
				}
				return nil
			}
			err = setup(context.Background(), c, server.URL, wait)
			if tc.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantError) {
				t.Fatalf("setup error = %v, want %s", err, tc.wantError)
			}
			if strings.HasPrefix(tc.name, "existing") && *writes != 0 {
				t.Fatal("existing HAProxy configuration was modified")
			}
		})
	}
}
