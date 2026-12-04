package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestRunSafetyAndConfiguration(t *testing.T) {
	for _, tc := range []struct {
		name, disposable, url, username string
	}{
		{name: "disposable acknowledgement missing", url: "https://127.0.0.1"},
		{name: "non-loopback appliance", disposable: "1", url: "https://example.invalid"},
		{name: "insecure tunnel", disposable: "1", url: "http://127.0.0.1"},
		{name: "malformed URL", disposable: "1", url: "https://["},
		{name: "missing credentials", disposable: "1", url: "https://127.0.0.1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PFSENSE_ACC_DISPOSABLE", tc.disposable)
			t.Setenv("PFSENSE_ACC_URL", tc.url)
			t.Setenv("PFSENSE_ACC_USERNAME", tc.username)
			t.Setenv("PFSENSE_ACC_PASSWORD", "")
			if err := run(); err == nil {
				t.Fatal("unsafe or invalid setup configuration was accepted")
			}
		})
	}
}

func TestMainSuccess(t *testing.T) {
	server, _ := setupServer(t, setupCase{preinstalled: true})
	defer server.Close()
	t.Setenv("PFSENSE_ACC_DISPOSABLE", "1")
	t.Setenv("PFSENSE_ACC_URL", server.URL)
	t.Setenv("PFSENSE_ACC_USERNAME", "test-user")
	t.Setenv("PFSENSE_ACC_PASSWORD", strings.Repeat("x", 12))
	main()
}

func TestMainProcess(t *testing.T) {
	if os.Getenv("ACCEPTANCE_SETUP_SUBPROCESS") == "1" {
		main()
		return
	}
	server, _ := setupServer(t, setupCase{preinstalled: true})
	defer server.Close()
	for _, valid := range []bool{false, true} {
		cmd := exec.Command(os.Args[0], "-test.run=^TestMainProcess$")
		cmd.Env = append(os.Environ(),
			"ACCEPTANCE_SETUP_SUBPROCESS=1", "PFSENSE_ACC_USERNAME=test-user",
			"PFSENSE_ACC_PASSWORD="+strings.Repeat("x", 12), "PFSENSE_ACC_URL="+server.URL,
			"PFSENSE_ACC_DISPOSABLE=1",
		)
		if !valid {
			cmd.Env = append(cmd.Env, "PFSENSE_ACC_DISPOSABLE=0")
		}
		output, err := cmd.CombinedOutput()
		if valid && err != nil {
			t.Fatalf("setup process: %v\n%s", err, output)
		}
		if !valid && (err == nil || !strings.Contains(string(output), "disposable appliance")) {
			t.Fatalf("unsafe setup process: %v\n%s", err, output)
		}
	}
}

func TestPause(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := pause(ctx); err == nil {
		t.Fatal("installation cancellation was ignored")
	}
	ctx, cancel = context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	if err := pause(ctx); err != nil {
		t.Fatal(err)
	}
}
