package memory

import (
	"testing"

	"github.com/yukumo-group/yukumo-script-core/internal/testutils"
	"github.com/yukumo-group/yukumo-script-core/pkg/task/sample"
)

// TestTaskWorkspaceFunctions tests the function related to workspace
func TestTaskWorkspaceFunctions(t *testing.T) {
	t.Parallel()
	testWorkspace := NewWorkspace()
	testSampleTask := sample.NewTask(
		"test",
	)
	err := testWorkspace.AddTask(
		testSampleTask,
	)
	if err != nil {
		t.Fatal(err)
	}
	testSampleTaskExists := testWorkspace.TaskExists(
		testSampleTask.GetID(),
	)
	if !testSampleTaskExists {
		t.Fatalf(
			"expected task with id %s exists",
			testSampleTask.GetID(),
		)
	}
	taskInfo, err := testWorkspace.GetPreviewInfoByTaskID(
		testSampleTask.GetID(),
	)
	if err != nil {
		t.Fatal(err)
	}
	fetchedTaskInfo := testSampleTask.GetPreviewInfo()
	isTaskSameBeforeAndAfter := taskInfo.Equals(
		fetchedTaskInfo,
	)
	if !isTaskSameBeforeAndAfter {
		originalTaskInfo, err := testutils.DisplayStruct(
			"testSampleTask:",
			taskInfo,
		)
		if err != nil {
			t.Fatal(err)
		}
		fetchedTaskInfo, err := testutils.DisplayStruct(
			"testSampleTask fetched:",
			fetchedTaskInfo,
		)
		if err != nil {
			t.Fatal(err)
		}
		t.Error(originalTaskInfo)
		t.Error(fetchedTaskInfo)
		t.Fatal(
			"the task fetched before and after is not the same",
		)
	}
}
