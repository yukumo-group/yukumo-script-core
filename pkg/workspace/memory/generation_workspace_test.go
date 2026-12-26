package memory

import (
	"testing"

	"github.com/yukumo-group/yukumo-script-core/internal/ids"
	"github.com/yukumo-group/yukumo-script-core/pkg/workspace"
)

// TestImplement tests whether memory generation workspace implements generation workspace
func TestImplement(t *testing.T) {
	t.Parallel()
	var w any = NewGenerationWorkspace()
	_, ok := w.(workspace.GenerationWorkspace)
	if !ok {
		t.Fatal(
			"memory generation workspace does not implements generation workspace",
		)
	}
}

// TestGenerationTaskCRUD tests CRUD for generation tasks
func TestGenerationTaskCRUD(t *testing.T) {
	t.Parallel()
	// prepare datas
	id1 := ids.GenerateGenerationTaskID()
	testWorkspace := NewGenerationWorkspace()
	err := testWorkspace.AddTask(
		id1,
	)
	if err != nil {
		t.Fatal(err)
	}
	taskExists := testWorkspace.generationTaskExists(
		id1,
	)
	if !taskExists {
		t.Fatalf(
			"expected task with id %s to exist",
			id1,
		)
	}
}
