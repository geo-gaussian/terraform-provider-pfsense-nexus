package main

import (
	"os"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestAcceptanceWorkflowGate(t *testing.T) {
	content, err := os.ReadFile(".github/workflows/build-and-deploy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		On struct {
			Dispatch struct {
				Inputs map[string]struct {
					Type    string    `yaml:"type"`
					Default yaml.Node `yaml:"default"`
				} `yaml:"inputs"`
			} `yaml:"workflow_dispatch"`
		} `yaml:"on"`
		Jobs map[string]struct {
			If          string            `yaml:"if"`
			Permissions map[string]string `yaml:"permissions"`
			Environment yaml.Node         `yaml:"environment"`
			Needs       yaml.Node         `yaml:"needs"`
			Steps       []struct {
				Run  string            `yaml:"run"`
				With map[string]string `yaml:"with"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(content, &workflow); err != nil {
		t.Fatal(err)
	}
	input, ok := workflow.On.Dispatch.Inputs["run-acceptance"]
	if !ok || input.Type != "boolean" || input.Default.Tag != "!!bool" || input.Default.Value != "false" {
		t.Fatal("manual acceptance input must be an opt-in boolean")
	}
	job, ok := workflow.Jobs["acceptance"]
	if !ok || job.Permissions["id-token"] != "write" {
		t.Fatal("acceptance job is missing its OIDC permission")
	}
	if strings.Join(strings.Fields(job.If), " ") != "github.ref == 'refs/heads/main' && github.event_name == 'push'" ||
		job.Environment.Value != "acceptance-provision" {
		t.Fatal("automatic acceptance must use the protected provisioning environment on main pushes")
	}
	provision := workflow.Jobs["acceptance-provision"]
	want := "github.ref == 'refs/heads/main' && github.event_name == 'workflow_dispatch' && inputs.run-acceptance"
	if strings.Join(strings.Fields(provision.If), " ") != want ||
		provision.Environment.Value != "acceptance-provision" {
		t.Fatal("manual provisioning must use the trusted main workflow and protected environment")
	}
	branch := workflow.Jobs["acceptance-branch"]
	if branch.Permissions["id-token"] != "write" || branch.Environment.Value != "" {
		t.Fatal("branch tests must run without the privileged environment")
	}
	guard, checkout := -1, -1
	for i, step := range branch.Steps {
		if step.Run == "scripts/acceptance-oidc-subject.sh" {
			guard = i
		}
		if step.With["path"] == "target" {
			checkout = i
			if step.With["ref"] != "${{ inputs.target-branch || 'main' }}" ||
				step.With["repository"] != "${{ inputs.target-repository || github.repository }}" ||
				step.With["persist-credentials"] != "false" {
				t.Fatal("branch checkout must use the requested repository and ref without persisted credentials")
			}
		}
	}
	if guard < 0 || checkout <= guard {
		t.Fatal("the OIDC subject must be verified before checking out branch code")
	}
	cleanup := workflow.Jobs["acceptance-cleanup"]
	if cleanup.Environment.Value != "acceptance-provision" || !strings.Contains(cleanup.If, "always()") ||
		len(cleanup.Needs.Content) != 2 {
		t.Fatal("independent cleanup must run after both manual acceptance jobs")
	}
}
