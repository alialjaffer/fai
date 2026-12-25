package lite

import (
	"path/filepath"
	"testing"

	"github.com/alialjaffer/fai/backend/internal/store"
)

func TestListTasksTagFilterReturnsEachMatchingTaskOnce(t *testing.T) {
	ctx := t.Context()
	st, err := New(filepath.Join(t.TempDir(), "fai.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)

	red, err := st.CreateTag(ctx, 1, "red", "#ff0000")
	if err != nil {
		t.Fatal(err)
	}
	blue, err := st.CreateTag(ctx, 1, "blue", "#0000ff")
	if err != nil {
		t.Fatal(err)
	}
	both, err := st.CreateTask(ctx, store.CreateTaskParams{BoardID: 1, ColumnID: 1, Title: "both", Priority: "medium", Position: 1})
	if err != nil {
		t.Fatal(err)
	}
	for _, tagID := range []int64{red.ID, blue.ID} {
		if err := st.AddTaskTag(ctx, both.ID, tagID); err != nil {
			t.Fatal(err)
		}
	}
	other, err := st.CreateTask(ctx, store.CreateTaskParams{BoardID: 1, ColumnID: 1, Title: "blue only", Priority: "medium", Position: 2})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.AddTaskTag(ctx, other.ID, blue.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateTask(ctx, store.CreateTaskParams{BoardID: 1, ColumnID: 1, Title: "untagged", Priority: "medium", Position: 3}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		tag  string
		want []int64
	}{
		{"tag on two tasks", "blue", []int64{both.ID, other.ID}},
		{"tag on one task", "red", []int64{both.ID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tasks, err := st.ListTasks(ctx, store.ListTasksParams{Tag: &tt.tag})
			if err != nil {
				t.Fatal(err)
			}
			if len(tasks) != len(tt.want) {
				t.Fatalf("got %d tasks, want %d", len(tasks), len(tt.want))
			}
			for i, task := range tasks {
				if task.ID != tt.want[i] {
					t.Fatalf("task %d = %d, want %d", i, task.ID, tt.want[i])
				}
			}
		})
	}
}
