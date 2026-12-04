package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/geo-gaussian/terraform-provider-pfsense-nexus/internal/api"
)

func TestAccFirewallScheduleLifecycle(t *testing.T) {
	config := acceptanceConfigFromEnvironment(t)
	var suffix [8]byte
	if _, err := rand.Read(suffix[:]); err != nil {
		t.Fatal(err)
	}
	config.name = "tf_acceptance_" + hex.EncodeToString(suffix[:])
	runScheduleAcceptance(t, config)
}

func runScheduleAcceptance(t *testing.T, config acceptanceConfig) {
	t.Helper()
	h := newAcceptanceHarness(t, config)
	h.cliConfig = prepareTerraformFixture(t, h.dir, "acceptance-schedule")
	if id := h.scheduleID(t); id != "" {
		t.Fatal("refusing to modify an existing schedule")
	}
	t.Cleanup(func() {
		if _, err := h.run("destroy", "-auto-approve", "-input=false", "-no-color"); err != nil {
			t.Errorf("schedule cleanup failed; dispose of the appliance: %v", err)
		}
		if h.scheduleID(t) != "" {
			t.Error("schedule cleanup did not remove the schedule; dispose of the appliance")
		}
	})
	h.extraEnv = []string{"TF_VAR_schedule_name=" + config.name, "TF_VAR_schedule_description=" + h.description}
	h.requireRun(t, "apply", "-auto-approve", "-input=false", "-no-color")
	id := h.requireScheduleState(t)
	h.requireRun(t, "plan", "-detailed-exitcode", "-input=false", "-no-color")
	h.description = "acceptance updated"
	h.extraEnv = []string{"TF_VAR_schedule_name=" + config.name, "TF_VAR_schedule_description=" + h.description}
	h.requireRun(t, "apply", "-auto-approve", "-input=false", "-no-color")
	if h.requireScheduleState(t) != id {
		t.Fatal("schedule ID changed during update")
	}
	h.requireRun(t, "state", "rm", "pfsense_firewall_schedule.test")
	h.requireRun(t, "import", "-input=false", "-no-color", "pfsense_firewall_schedule.test", id)
	if h.requireScheduleState(t) != id {
		t.Fatal("schedule ID changed during import")
	}
	h.requireRun(t, "plan", "-detailed-exitcode", "-input=false", "-no-color")
	h.requireRun(t, "destroy", "-auto-approve", "-input=false", "-no-color")
	if h.scheduleID(t) != "" {
		t.Fatal("schedule remains after destruction")
	}
}

func (h *acceptanceHarness) scheduleID(t *testing.T) string {
	t.Helper()
	result, err := h.api.FirewallGetSchedulesWithResponse(context.Background())
	if err != nil {
		t.Fatalf("read firewall schedules: %v", err)
	}
	if result.StatusCode() != http.StatusOK || result.JSON200 == nil || result.JSON200.Schedules == nil {
		t.Fatalf("read firewall schedules: HTTP %d or missing list", result.StatusCode())
	}
	for _, item := range *result.JSON200.Schedules {
		if item.Name != nil && strings.EqualFold(*item.Name, h.config.name) {
			if item.Id == nil || *item.Id == "" {
				t.Fatal("schedule has no ID")
			}
			return *item.Id
		}
	}
	return ""
}

func (h *acceptanceHarness) requireScheduleState(t *testing.T) string {
	t.Helper()
	var state struct {
		Values struct {
			Root struct {
				Resources []struct {
					Address string `json:"address"`
					Values  struct {
						ID        string `json:"id"`
						Name      string `json:"name"`
						Descr     string `json:"descr"`
						Timerange []struct {
							Position   string `json:"position"`
							Hour       string `json:"hour"`
							Rangedescr string `json:"rangedescr"`
						} `json:"timerange"`
					} `json:"values"`
				} `json:"resources"`
			} `json:"root_module"`
		} `json:"values"`
	}
	if err := json.Unmarshal(h.requireRun(t, "show", "-json"), &state); err != nil {
		t.Fatalf("parse schedule Terraform state: %v", err)
	}
	for _, item := range state.Values.Root.Resources {
		if item.Address == "pfsense_firewall_schedule.test" && item.Values.ID != "" &&
			item.Values.Name == h.config.name && item.Values.Descr == h.description &&
			len(item.Values.Timerange) == 1 && item.Values.Timerange[0].Position == "1" &&
			item.Values.Timerange[0].Hour == "09:00-17:00" && item.Values.Timerange[0].Rangedescr == "acceptance" {
			return item.Values.ID
		}
	}
	t.Fatal("missing or unexpected firewall schedule state")
	return ""
}

func TestTerraformScheduleAcceptanceMock(t *testing.T) {
	terraformExecutable(t)
	var mu sync.Mutex
	var current *api.FWSchedule
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		path := strings.TrimPrefix(req.URL.Path, "/api/device/pfsense/localhost/api")
		switch {
		case req.URL.Path == "/api/login" && req.Method == http.MethodPost:
			token := "test-token"
			writeAcceptanceMock(t, w, api.LoginResponse{Token: &token})
		case req.Header.Get("Authorization") != "Bearer test-token":
			w.WriteHeader(http.StatusUnauthorized)
		case path == "/firewall/schedules" && req.Method == http.MethodGet:
			items := []api.FWSchedule{}
			if current != nil {
				items = append(items, *current)
			}
			writeAcceptanceMock(t, w, api.FWSchedules{Schedules: &items})
		case (path == "/firewall/schedules" && req.Method == http.MethodPost) ||
			(path == "/firewall/schedules/schedule-1" && req.Method == http.MethodPut):
			var value api.FWSchedule
			if err := json.NewDecoder(req.Body).Decode(&value); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			if req.Method == http.MethodPut && (value.Schedlabel == nil || *value.Schedlabel != "label-1") {
				t.Error("schedule update omitted the API-assigned schedule label")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			id := "schedule-1"
			value.Id = &id
			label := "label-1"
			value.Schedlabel = &label
			current = &value
			writeAcceptanceMock(t, w, api.PfsenseResult{Msg: "ok"})
		case path == "/firewall/schedules/schedule-1" && req.Method == http.MethodDelete:
			current = nil
			writeAcceptanceMock(t, w, api.PfsenseResult{Msg: "ok"})
		case path == "/system/filterreload/reload" && req.Method == http.MethodPost:
			result := "started"
			writeAcceptanceMock(t, w, api.Result{Result: &result})
		default:
			t.Errorf("unexpected request %s %s", req.Method, req.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(server.Close)
	runScheduleAcceptance(t, acceptanceConfig{
		url: server.URL, username: "test-user", password: strings.Repeat("x", 12), insecure: true, name: "test-schedule",
	})
	mu.Lock()
	defer mu.Unlock()
	if current != nil {
		t.Fatal("schedule acceptance cleanup left a schedule")
	}
}
