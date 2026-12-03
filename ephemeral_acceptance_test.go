package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/geo-gaussian/terraform-provider-pfsense-nexus/internal/api"
)

func TestAccEphemeralKeyPair(t *testing.T) {
	runEphemeralAcceptance(t, acceptanceConfigFromEnvironment(t))
}

func runEphemeralAcceptance(t *testing.T, config acceptanceConfig) {
	t.Helper()
	h := newAcceptanceHarness(t, config)
	h.cliConfig = prepareTerraformFixture(t, h.dir, "acceptance-ephemeral")
	checker, err := os.ReadFile("tests/terraform/acceptance-ephemeral/check-key.sh")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.dir, "check-key.sh"), checker, 0o700); err != nil {
		t.Fatal(err)
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	h.extraEnv = []string{"PFSENSE_EPHEMERAL_TEST_BINARY=" + binary, "PFSENSE_EPHEMERAL_CHECK=1"}
	h.requireRun(t, "apply", "-auto-approve", "-input=false", "-no-color")
	state := h.requireRun(t, "state", "list")
	if strings.TrimSpace(string(state)) != "terraform_data.verify" {
		t.Fatal("ephemeral key pair was unexpectedly persisted in Terraform state")
	}
}

func TestEphemeralKeyHelper(t *testing.T) {
	if os.Getenv("PFSENSE_EPHEMERAL_CHECK") != "1" {
		t.Skip("only used by the Terraform ephemeral acceptance fixture")
	}
	if err := verifyEphemeralKeys(os.Getenv("PFSENSE_EPHEMERAL_PRIVATE_KEY"),
		os.Getenv("PFSENSE_EPHEMERAL_PUBLIC_KEY")); err != nil {
		t.Fatal(err)
	}
}

func verifyEphemeralKeys(private, public string) error {
	privateBytes, err := base64.StdEncoding.DecodeString(private)
	if err != nil {
		return errors.New("private key is not valid base64")
	}
	publicBytes, err := base64.StdEncoding.DecodeString(public)
	if err != nil {
		return errors.New("public key is not valid base64")
	}
	key, err := ecdh.X25519().NewPrivateKey(privateBytes)
	if err != nil {
		return errors.New("private key has an invalid length")
	}
	if !bytes.Equal(key.PublicKey().Bytes(), publicBytes) {
		return errors.New("generated public key does not match the private key")
	}
	return nil
}

func TestVerifyEphemeralKeys(t *testing.T) {
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	private := base64.StdEncoding.EncodeToString(key.Bytes())
	public := base64.StdEncoding.EncodeToString(key.PublicKey().Bytes())
	if err := verifyEphemeralKeys(private, public); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range [][2]string{{"!", public}, {private, "!"}, {"", public}, {private, private}} {
		if err := verifyEphemeralKeys(invalid[0], invalid[1]); err == nil {
			t.Error("accepted invalid or mismatched WireGuard keys")
		}
	}
}

func TestTerraformEphemeralAcceptanceMock(t *testing.T) {
	terraformExecutable(t)
	login, err := os.ReadFile("tests/terraform/acceptance-data-sources/login.json")
	if err != nil {
		t.Fatal(err)
	}
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	private, public := key.Bytes(), key.PublicKey().Bytes()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/login" && r.Method == http.MethodPost:
			_, _ = w.Write(login)
		case r.URL.Path == "/api/device/pfsense/localhost/api/vpn/wg/genkeys" && r.Method == http.MethodGet &&
			r.Header.Get("Authorization") == "Bearer test-token":
			if err := json.NewEncoder(w).Encode(api.WireGuardKeys{Privkey: &private, Pubkey: &public}); err != nil {
				t.Error(err)
			}
		default:
			http.Error(w, "unexpected request", http.StatusNotFound)
		}
	}))
	defer server.Close()
	runEphemeralAcceptance(t, acceptanceConfig{
		url: server.URL, username: "test-user", password: strings.Repeat("x", 12), insecure: true,
	})
}
