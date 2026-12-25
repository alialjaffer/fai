package lite

import (
	"path/filepath"
	"testing"

	"github.com/alialjaffer/fai/backend/internal/store"
)

func TestSearchTreatsLikeWildcardsAsLiterals(t *testing.T) {
	ctx := t.Context()
	st, err := New(filepath.Join(t.TempDir(), "fai.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)

	for _, title := range []string{"axb", "a_b"} {
		if _, err := st.CreateTask(ctx, store.CreateTaskParams{BoardID: 1, ColumnID: 1, Title: title, Priority: "medium", Position: 1}); err != nil {
			t.Fatal(err)
		}
	}
	q := "a_b"
	tasks, err := st.ListTasks(ctx, store.ListTasksParams{Q: &q})
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].Title != "a_b" {
		t.Fatalf("search for a_b returned %d tasks, want only a_b", len(tasks))
	}
}

func TestBacklinksTreatLikeWildcardsAsLiterals(t *testing.T) {
	ctx := t.Context()
	st, err := New(filepath.Join(t.TempDir(), "fai.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)

	target, err := st.CreateNote(ctx, "a_b", "target", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateNote(ctx, "other", "see [[axb]]", nil, 0); err != nil {
		t.Fatal(err)
	}
	backlinks, err := st.ListBacklinks(ctx, target.ID, target.Title)
	if err != nil {
		t.Fatal(err)
	}
	if len(backlinks) != 0 {
		t.Fatalf("backlinks to a_b = %d notes, want 0", len(backlinks))
	}
}
