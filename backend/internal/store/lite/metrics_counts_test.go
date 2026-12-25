package lite

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/alialjaffer/fai/backend/internal/store"
)

func TestCountTasksForMetrics(t *testing.T) {
	st, err := New(filepath.Join(t.TempDir(), "fai.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	ctx := t.Context()
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	today := time.Now().Format("2006-01-02")
	create := func(p store.CreateTaskParams) store.Task {
		task, err := st.CreateTask(ctx, p)
		if err != nil {
			t.Fatal(err)
		}
		return task
	}
	create(store.CreateTaskParams{BoardID: 1, ColumnID: 1, Title: "overdue", Priority: "high", DueDate: &yesterday})
	create(store.CreateTaskParams{BoardID: 1, ColumnID: 1, Title: "due today", Priority: "low", DueDate: &today})
	done := create(store.CreateTaskParams{BoardID: 1, ColumnID: 1, Title: "done", Priority: "low", DueDate: &yesterday})
	if err := st.SetTaskCompletedAt(ctx, done.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	archived := create(store.CreateTaskParams{BoardID: 1, ColumnID: 1, Title: "archived", Priority: "high", DueDate: &yesterday})
	if err := st.ArchiveTask(ctx, archived.ID); err != nil {
		t.Fatal(err)
	}

	rows, err := st.CountTasksForMetrics(ctx, today)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int64{}
	for _, r := range rows {
		got[fmt.Sprintf("%t/%s/%t", r.Completed, r.Priority, r.Overdue)] += r.Count
	}
	want := map[string]int64{"false/high/true": 1, "false/low/false": 1, "true/low/false": 1}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("counts = %v, want %v", got, want)
	}
}
