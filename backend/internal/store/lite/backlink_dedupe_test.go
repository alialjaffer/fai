package lite

import (
	"context"
	"fmt"
	"testing"
)

func TestBacklinksListEachTaskOnce(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()
	workspaces, err := st.ListWorkspaces(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.db.ExecContext(ctx, `INSERT INTO workspace_tag_aliases (workspace_id, tag) VALUES (?, ?)`, workspaces[0].ID, "OLD"); err != nil {
		t.Fatal(err)
	}
	board := mustBoard(t, st, "Personal", workspaces[0].ID)
	columnID := columnOf(t, st, board.ID)
	target := mustTask(t, st, board.ID, columnID, "Target", "")
	mustTask(t, st, board.ID, columnID, "Mentions both", fmt.Sprintf("see @%s-%d and @OLD-%d", workspaces[0].Tag, target.RefNum, target.RefNum))

	refs, err := st.ListTaskReferences(ctx, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 1 {
		t.Fatalf("references = %d, want 1 entry per citing task: %#v", len(refs), refs)
	}
}
