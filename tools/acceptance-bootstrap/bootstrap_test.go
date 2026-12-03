package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

type mockGUI struct {
	t           *testing.T
	fail        string
	enabled     bool
	ruleSaved   bool
	ruleApplied bool
	source      string
}

func (g *mockGUI) fixture(w http.ResponseWriter, name string) {
	g.t.Helper()
	data, err := os.ReadFile("testdata/" + name + ".html")
	if err != nil {
		g.t.Fatal(err)
	}
	if _, err := w.Write(data); err != nil {
		g.t.Fatal(err)
	}
}

func (g *mockGUI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			g.t.Fatal(err)
		}
		if r.Form.Get("__csrf_magic") != "token" {
			g.t.Error("missing CSRF token")
		}
	}
	switch r.URL.Path {
	case "/":
		if g.fail == "http" {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		if r.Method == http.MethodGet || g.fail == "login" {
			g.fixture(w, "login")
		} else {
			if r.Form.Get("usernamefld") != "admin" || r.Form.Get("passwordfld") != "test-password" {
				g.t.Error("unexpected login credentials")
			}
			g.fixture(w, "home")
		}
	case "/system_advanced_nexus.php":
		if g.fail == "missing token" {
			g.fixture(w, "missing-token")
			return
		}
		if g.fail == "other port" {
			g.fixture(w, "nexus-other-port")
			return
		}
		if r.Method == http.MethodPost {
			g.enabled = r.Form.Get("enable") == "yes" && g.fail != "enable"
		}
		if g.enabled {
			g.fixture(w, "nexus-enabled")
		} else {
			g.fixture(w, "nexus-disabled")
		}
	case "/firewall_rules_edit.php":
		if r.Method == http.MethodGet {
			g.fixture(w, "rule")
			return
		}
		if g.fail == "save rule" {
			g.fixture(w, "rule")
			return
		}
		source := g.source
		if source == "" {
			source = "relay-address"
		}
		if r.Form.Get("src") != source || r.Form.Get("dstbeginport_cust") != "8443" ||
			r.Form.Get("dstendport_cust") != "8443" || r.Form.Get("proto") != "tcp" {
			g.t.Error("unexpected rule")
		}
		g.ruleSaved = true
		http.Redirect(w, r, "/firewall_rules.php?if=wan", http.StatusSeeOther)
	case "/firewall_rules.php":
		if r.Method == http.MethodPost {
			if g.fail == "apply rule" {
				http.Error(w, "unavailable", http.StatusServiceUnavailable)
				return
			}
			g.ruleApplied = r.Form.Get("apply") == "Apply Changes"
		}
		g.fixture(w, "rules")
	default:
		http.Error(w, "not found", http.StatusNotFound)
	}
}

func TestBootstrap(t *testing.T) {
	for _, tt := range []struct {
		fail, want string
	}{
		{"", ""},
		{"http", "HTTP 503"},
		{"login", "login failed"},
		{"missing token", "CSRF token"},
		{"other port", "unexpected Nexus HTTPS port"},
		{"enable", "enablement could not be verified"},
		{"save rule", "rule was not saved"},
		{"apply rule", "HTTP 503"},
	} {
		t.Run(fmt.Sprintf("failure=%s", tt.fail), func(t *testing.T) {
			gui := &mockGUI{t: t, fail: tt.fail}
			server := httptest.NewServer(gui)
			defer server.Close()
			base, err := url.Parse(server.URL)
			if err != nil {
				t.Fatal(err)
			}

			err = bootstrap(server.Client(), base, "test-password", "relay-address")
			if tt.want != "" {
				if err == nil || !strings.Contains(err.Error(), tt.want) {
					t.Fatalf("got %v, want %s", err, tt.want)
				}
				return
			}
			if err != nil || !gui.enabled || !gui.ruleSaved || !gui.ruleApplied {
				t.Fatalf("bootstrap failed: %v, enabled=%t saved=%t applied=%t",
					err, gui.enabled, gui.ruleSaved, gui.ruleApplied)
			}
		})
	}
}

func TestRunRejectsUnsafeEndpoints(t *testing.T) {
	t.Setenv("PFSENSE_GUI_URL", "https://example.invalid")
	t.Setenv("PFSENSE_ACC_PASSWORD", "test-password")
	t.Setenv("PFSENSE_RELAY_IP", "invalid")
	if err := run(); err == nil || !strings.Contains(err.Error(), "loopback") {
		t.Fatalf("unsafe endpoint accepted: %v", err)
	}
	t.Setenv("PFSENSE_GUI_URL", "https://127.0.0.1")
	if err := run(); err == nil || !strings.Contains(err.Error(), "IPv4") {
		t.Fatalf("invalid relay accepted: %v", err)
	}
}
