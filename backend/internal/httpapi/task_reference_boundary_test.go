package httpapi

import (
	"context"
	"fmt"
	"testing"

	"github.com/alialjaffer/fai/backend/internal/store"
)

func TestTaskReferencesMatchWholeRefOnly(t *testing.T) {
	t.Parallel()
	st := testStore(t)
	ctx := context.Background()
	ws, err := st.CreateWorkspace(ctx, "Work", "BND")
	if err != nil {
		t.Fatal(err)
	}
	board, err := st.CreateBoard(ctx, "Board", ws.ID)
	if err != nil {
		t.Fatal(err)
	}
	col, err := st.CreateColumn(ctx, board.ID, "To Do", 0, false)
	if err != nil {
		t.Fatal(err)
	}
	create := func(title, body string) store.Task {
		t.Helper()
		task, err := st.CreateTask(ctx, store.CreateTaskParams{
			BoardID: board.ID, ColumnID: col.ID, Title: title, DescriptionMd: body, Priority: "medium", Position: 1024,
		})
		if err != nil {
			t.Fatal(err)
		}
		return task
	}
	target := create("Target", "")
	exact := create("Exact", fmt.Sprintf("see @BND-%d", target.RefNum))
	longer := create("Longer", fmt.Sprintf("see @BND-%d2", target.RefNum))

	refs, err := st.ListTaskReferences(ctx, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	found := map[int64]int{}
	for _, ref := range refs {
		found[ref.ID]++
	}
	if found[exact.ID] != 1 {
		t.Errorf("exact mention count = %d, want 1", found[exact.ID])
	}
	if found[longer.ID] != 0 {
		t.Errorf("longer ref %q matched the target as a backlink", longer.Title)
	}
}
