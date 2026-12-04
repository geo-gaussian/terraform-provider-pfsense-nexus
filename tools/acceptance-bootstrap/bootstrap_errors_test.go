package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type guiFailure struct {
	name, method, path, fixture, redirect, want string
	visit                                       int
}

func failureServer(t *testing.T, failure guiFailure) (*httptest.Server, *mockGUI) {
	t.Helper()
	gui := &mockGUI{t: t}
	visits := 0
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/unexpected" {
			gui.fixture(w, "home")
			return
		}
		if r.URL.Path == failure.path && r.Method == failure.method {
			visits++
			if visits == failure.visit {
				switch {
				case failure.fixture != "":
					gui.fixture(w, failure.fixture)
				case failure.redirect != "":
					http.Redirect(w, r, failure.redirect, http.StatusSeeOther)
				default:
					http.Error(w, "unavailable", http.StatusServiceUnavailable)
				}
				return
			}
		}
		gui.ServeHTTP(w, r)
	})
	return httptest.NewServer(handler), gui
}

func TestBootstrapStopsOnGUIFailures(t *testing.T) {
	for _, tt := range []guiFailure{
		{"login page", "GET", "/", "", "", "HTTP 503", 1},
		{"login token", "GET", "/", "missing-token", "", "CSRF token", 1},
		{"login submit", "POST", "/", "", "", "HTTP 503", 1},
		{"settings fetch", "GET", "/system_advanced_nexus.php", "", "", "HTTP 503", 1},
		{"settings redirect", "GET", "/system_advanced_nexus.php", "", "/unexpected", "redirected", 1},
		{"incomplete settings", "GET", "/system_advanced_nexus.php", "nexus-incomplete", "", "missing required fields", 1},
		{"settings save", "POST", "/system_advanced_nexus.php", "", "", "HTTP 503", 1},
		{"settings verify", "GET", "/system_advanced_nexus.php", "", "", "HTTP 503", 2},
		{"settings verify token", "GET", "/system_advanced_nexus.php", "missing-token", "", "CSRF token", 2},
		{"rule fetch", "GET", "/firewall_rules_edit.php", "", "", "HTTP 503", 1},
		{"rule redirect", "GET", "/firewall_rules_edit.php", "", "/unexpected", "redirected", 1},
		{"rule token", "GET", "/firewall_rules_edit.php", "missing-token", "", "CSRF token", 1},
		{"rule submit", "POST", "/firewall_rules_edit.php", "", "", "HTTP 503", 1},
		{"saved rule token", "GET", "/firewall_rules.php", "missing-token", "", "CSRF token", 1},
		{"apply redirect", "POST", "/firewall_rules.php", "", "/unexpected", "redirected", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			server, gui := failureServer(t, tt)
			defer server.Close()
			base, err := url.Parse(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			err = bootstrap(server.Client(), base, "test-password", "relay-address")
			if err == nil || !strings.Contains(err.Error(), tt.want) || strings.Contains(err.Error(), "test-password") {
				t.Fatalf("got %v, want a secret-free error containing %q", err, tt.want)
			}
			if gui.ruleApplied {
				t.Fatal("applied firewall rule after a bootstrap failure")
			}
		})
	}
}

func TestBootstrapWithNexusAlreadyEnabled(t *testing.T) {
	gui := &mockGUI{t: t, enabled: true}
	server := httptest.NewServer(gui)
	defer server.Close()
	base, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if err := bootstrap(server.Client(), base, "test-password", "relay-address"); err != nil {
		t.Fatal(err)
	}
	if !gui.ruleSaved || !gui.ruleApplied {
		t.Fatal("bootstrap did not apply the firewall rule")
	}
}

func TestBootstrapReportsMalformedPath(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	base, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	_, err = request(server.Client(), base, "/settings%invalid?value=1", nil)
	if err == nil || !strings.Contains(err.Error(), "invalid URL escape") {
		t.Fatalf("expected invalid path error, got %v", err)
	}
}

func TestBootstrapRetriesOnlyRejectedLogin(t *testing.T) {
	for _, tt := range []struct {
		name       string
		rejections int
		httpError  bool
		wantLogins int
		wantWaits  int
		wantError  bool
	}{
		{"eventual success", 1, false, 2, 1, false},
		{"persistent rejection", 3, false, 3, 2, true},
		{"other failure", 0, true, 0, 0, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			gui := &mockGUI{t: t}
			logins, waits := 0, 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.httpError {
					http.Error(w, "unavailable", http.StatusServiceUnavailable)
					return
				}
				if r.URL.Path == "/" && r.Method == http.MethodPost {
					logins++
					if logins <= tt.rejections {
						gui.fixture(w, "login")
						return
					}
				}
				gui.ServeHTTP(w, r)
			}))
			defer server.Close()
			base, err := url.Parse(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			err = bootstrapWithRetry(server.Client(), base, "test-password", "relay-address", func(delay time.Duration) {
				if delay != 45*time.Second {
					t.Errorf("unexpected retry delay: %s", delay)
				}
				waits++
			})
			if (err != nil) != tt.wantError || logins != tt.wantLogins || waits != tt.wantWaits {
				t.Fatalf("error=%v logins=%d waits=%d", err, logins, waits)
			}
			if gui.ruleApplied == tt.wantError {
				t.Fatalf("unexpected firewall rule apply state: %t", gui.ruleApplied)
			}
		})
	}
}
