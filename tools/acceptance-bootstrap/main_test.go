package main

import (
	"errors"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func setBootstrapEnvironment(t *testing.T, address string) {
	t.Helper()
	t.Setenv("PFSENSE_GUI_URL", address)
	t.Setenv("PFSENSE_ACC_PASSWORD", "test-password")
	t.Setenv("PFSENSE_RELAY_IP", "127.0.0.1")
}

func TestMainCommandSuccess(t *testing.T) {
	gui := &mockGUI{t: t, source: "127.0.0.1"}
	server := httptest.NewTLSServer(gui)
	defer server.Close()
	setBootstrapEnvironment(t, server.URL)
	main()
	if !gui.enabled || !gui.ruleSaved || !gui.ruleApplied {
		t.Fatal("command did not enable Nexus and apply the private rule")
	}
}

func TestMainCommandFailure(t *testing.T) {
	if os.Getenv("BOOTSTRAP_TEST_CHILD") == "1" {
		main()
		return
	}
	t.Setenv("BOOTSTRAP_TEST_CHILD", "1")
	setBootstrapEnvironment(t, "https://example.invalid")
	cmd := exec.Command(os.Args[0], "-test.run=^TestMainCommandFailure$")
	output, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 ||
		!strings.Contains(string(output), "must be an HTTPS loopback URL") {
		t.Fatalf("expected command error and exit status 1, got %v: %s", err, output)
	}
}

func TestRunRejectsUnsafeRedirects(t *testing.T) {
	for _, name := range []string{"different host", "HTTP downgrade", "redirect loop"} {
		t.Run(name, func(t *testing.T) {
			other := httptest.NewTLSServer(http.NotFoundHandler())
			defer other.Close()
			destination := other.URL
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, destination, http.StatusFound)
			}))
			defer server.Close()
			switch name {
			case "HTTP downgrade":
				destination = strings.Replace(server.URL, "https://", "http://", 1)
			case "redirect loop":
				destination = "/"
			}
			setBootstrapEnvironment(t, server.URL)
			if err := run(); err == nil || !strings.Contains(err.Error(), "redirected outside") {
				t.Fatalf("unsafe redirect accepted: %v", err)
			}
		})
	}
}

func TestRunReportsCookieJarFailure(t *testing.T) {
	setBootstrapEnvironment(t, "https://127.0.0.1")
	failure := errors.New("cookie jar unavailable")
	err := runWithCookieJar(func(*cookiejar.Options) (*cookiejar.Jar, error) {
		return nil, failure
	})
	if !errors.Is(err, failure) || !strings.Contains(err.Error(), "create cookie jar") {
		t.Fatalf("cookie jar failure not reported: %v", err)
	}
}
