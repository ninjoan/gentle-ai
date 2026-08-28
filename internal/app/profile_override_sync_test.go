package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v2/internal/components/sdd"
	"github.com/gentleman-programming/gentle-ai/v2/internal/model"
)

// newSyncHomeWithoutSDDComponent builds a HOME whose persisted selection records
// an OpenCode install that does not list the SDD component. That is the shape
// that silently dropped TUI profile and model-assignment writes: sync reported
// success while nothing reached opencode.json (issue #3430).
func newSyncHomeWithoutSDDComponent(t *testing.T, sddMode string) string {
	t.Helper()
	home := t.TempDir()

	settingsDir := filepath.Join(home, ".config", "opencode")
	if err := os.MkdirAll(settingsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(settingsDir, "opencode.json")
	if err := os.WriteFile(settings, []byte(`{"$schema":"https://opencode.ai/config.json"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	stateDir := filepath.Join(home, ".gentle-ai")
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		t.Fatal(err)
	}
	persisted := `{"installed_agents":["opencode"],"selection_configured":true,` +
		`"components":["persona","engram"],"preset":"full-gentleman",` +
		`"sdd_mode":"` + sddMode + `","persona":"gentleman"}`
	if err := os.WriteFile(filepath.Join(stateDir, "state.json"), []byte(persisted), 0o644); err != nil {
		t.Fatal(err)
	}
	return home
}

// A persisted selection that omits ComponentSDD must not disable the profile
// write. loadPersistedAssignments restores Components and SDDMode from
// state.json before applyOverrides runs, so an explicit profile override has to
// re-assert both.
func TestApplyOverridesForcesSDDComponentAndMultiModeForProfiles(t *testing.T) {
	selection := model.Selection{
		Components: []model.ComponentID{model.ComponentPersona, model.ComponentEngram},
		SDDMode:    model.SDDModeSingle,
	}

	applyOverrides(&selection, &model.SyncOverrides{
		TargetAgents: []model.AgentID{model.AgentOpenCode},
		Profiles:     []model.Profile{{Name: "cheap"}},
	})

	if !selection.HasComponent(model.ComponentSDD) {
		t.Fatalf("profile override must enable ComponentSDD, got components %v", selection.Components)
	}
	if selection.SDDMode != model.SDDModeMulti {
		t.Fatalf("profile override must force SDDModeMulti, got %q", selection.SDDMode)
	}
	if !selection.HasComponent(model.ComponentPersona) {
		t.Fatalf("existing components must be preserved, got %v", selection.Components)
	}
	if selection.Components[0] != model.ComponentPersona {
		t.Fatalf("persona must still run before SDD, got %v", selection.Components)
	}
}

// The per-agent model assignment screen sends the same kind of override and is
// written by the same component, so it must re-enable ComponentSDD too. Unlike a
// profile override it carries no multi-mode requirement, so SDDMode is left as
// the user configured it.
func TestApplyOverridesForcesSDDComponentForModelAssignments(t *testing.T) {
	selection := model.Selection{
		Components: []model.ComponentID{model.ComponentPersona, model.ComponentEngram},
		SDDMode:    model.SDDModeSingle,
	}

	applyOverrides(&selection, &model.SyncOverrides{
		TargetAgents: []model.AgentID{model.AgentOpenCode},
		ModelAssignments: map[string]model.ModelAssignment{
			"sdd-apply": {ProviderID: "anthropic", ModelID: "claude-sonnet-4-5"},
		},
	})

	if !selection.HasComponent(model.ComponentSDD) {
		t.Fatalf("model assignment override must enable ComponentSDD, got %v", selection.Components)
	}
	if selection.SDDMode != model.SDDModeSingle {
		t.Fatalf("a model assignment override must not change SDDMode, got %q", selection.SDDMode)
	}
}

// A sync without any SDD-backed override still honours the persisted selection:
// the fix must not re-enable a component the user does not have installed.
func TestApplyOverridesLeavesSelectionAloneWithoutSDDOverrides(t *testing.T) {
	selection := model.Selection{
		Components: []model.ComponentID{model.ComponentEngram},
		SDDMode:    model.SDDModeSingle,
	}

	applyOverrides(&selection, &model.SyncOverrides{
		TargetAgents: []model.AgentID{model.AgentOpenCode},
	})

	if selection.HasComponent(model.ComponentSDD) {
		t.Fatalf("sync without SDD-backed overrides must not enable ComponentSDD, got %v", selection.Components)
	}
	if selection.SDDMode != model.SDDModeSingle {
		t.Fatalf("sync without SDD-backed overrides must preserve SDDMode, got %q", selection.SDDMode)
	}
}

// End-to-end guard over the exact TUI path: creating a profile while state.json
// records a selection without the SDD component used to report success while
// writing nothing to opencode.json.
func TestTUISyncPersistsProfileWhenPersistedSelectionOmitsSDD(t *testing.T) {
	home := newSyncHomeWithoutSDDComponent(t, "single")
	settingsPath := filepath.Join(home, ".config", "opencode", "opencode.json")

	if _, err := tuiSync(home)(&model.SyncOverrides{
		TargetAgents: []model.AgentID{model.AgentOpenCode},
		Profiles: []model.Profile{{
			Name:              "cheap",
			OrchestratorModel: model.ModelAssignment{ProviderID: "anthropic", ModelID: "claude-sonnet-4-5"},
		}},
	}); err != nil {
		t.Fatalf("tuiSync: %v", err)
	}

	profiles, err := sdd.DetectProfiles(settingsPath)
	if err != nil {
		t.Fatalf("DetectProfiles: %v", err)
	}
	if len(profiles) != 1 || profiles[0].Name != "cheap" {
		t.Fatalf("expected profile %q to be persisted, got %+v", "cheap", profiles)
	}
}

// End-to-end guard for the model assignment screen: in multi mode the chosen
// per-phase model must reach opencode.json, not just state.json. (Single mode
// has no per-phase agents to assign to, by design.)
func TestTUISyncAppliesModelAssignmentsWhenPersistedSelectionOmitsSDD(t *testing.T) {
	home := newSyncHomeWithoutSDDComponent(t, "multi")
	settingsPath := filepath.Join(home, ".config", "opencode", "opencode.json")

	if _, err := tuiSync(home)(&model.SyncOverrides{
		TargetAgents: []model.AgentID{model.AgentOpenCode},
		ModelAssignments: map[string]model.ModelAssignment{
			"sdd-apply": {ProviderID: "anthropic", ModelID: "claude-sonnet-4-5"},
		},
	}); err != nil {
		t.Fatalf("tuiSync: %v", err)
	}

	assignments, err := sdd.ReadCurrentModelAssignments(settingsPath)
	if err != nil {
		t.Fatalf("ReadCurrentModelAssignments: %v", err)
	}
	got, ok := assignments["sdd-apply"]
	if !ok {
		t.Fatalf("expected sdd-apply assignment to reach opencode.json, got %+v", assignments)
	}
	if got.ProviderID != "anthropic" || got.ModelID != "claude-sonnet-4-5" {
		t.Fatalf("unexpected assignment applied: %+v", got)
	}
}
