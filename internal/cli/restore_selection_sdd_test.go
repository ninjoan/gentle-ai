package cli

import (
	"testing"

	"github.com/gentleman-programming/gentle-ai/v2/internal/model"
	"github.com/gentleman-programming/gentle-ai/v2/internal/state"
)

// `sync --profile ...` used to report success while writing nothing: the
// persisted component list replaced the built selection and dropped
// ComponentSDD, so the stage that writes profiles never ran (issue #3430).
func TestRestorePersistedSelectionKeepsSDDComponentForExplicitProfiles(t *testing.T) {
	selection := BuildSyncSelection(SyncFlags{
		Profiles: []model.Profile{{Name: "demo"}},
	}, []model.AgentID{model.AgentOpenCode})

	RestorePersistedSelection(&selection, state.InstallState{
		SelectionConfigured: true,
		Components:          []model.ComponentID{model.ComponentEngram},
	}, SyncFlags{})

	if !selection.HasComponent(model.ComponentSDD) {
		t.Fatalf("explicit --profile must keep ComponentSDD enabled, got %v", selection.Components)
	}
	if !selection.HasComponent(model.ComponentEngram) {
		t.Fatalf("persisted components must still be restored, got %v", selection.Components)
	}
	if len(selection.Profiles) != 1 {
		t.Fatalf("profiles must survive the restore, got %+v", selection.Profiles)
	}
}

// A plain sync carries no SDD-backed request, so it must keep honouring the
// persisted component list exactly.
func TestRestorePersistedSelectionHonoursPersistedComponentsWithoutSDDWork(t *testing.T) {
	selection := BuildSyncSelection(SyncFlags{}, []model.AgentID{model.AgentOpenCode})

	RestorePersistedSelection(&selection, state.InstallState{
		SelectionConfigured: true,
		Components:          []model.ComponentID{model.ComponentEngram},
	}, SyncFlags{})

	if selection.HasComponent(model.ComponentSDD) {
		t.Fatalf("a plain sync must not re-enable ComponentSDD, got %v", selection.Components)
	}
}
