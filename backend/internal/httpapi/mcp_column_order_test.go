package httpapi

import (
	"context"
	"reflect"
	"testing"
)

func TestMCPBoardColumnsFollowPosition(t *testing.T) {
	t.Parallel()
	ts := newAgentTestServer(t)
	session := ts.client(t, testAgentSecret)
	ctx := context.Background()

	workspaces, err := ts.store.ListWorkspaces(ctx)
	if err != nil {
		t.Fatal(err)
	}
	board, err := ts.store.CreateBoard(ctx, "Ordering", workspaces[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	// The column created first has the lower ID but the higher position.
	if _, err := ts.store.CreateColumn(ctx, board.ID, "Second", 2, false); err != nil {
		t.Fatal(err)
	}
	if _, err := ts.store.CreateColumn(ctx, board.ID, "First", 1, false); err != nil {
		t.Fatal(err)
	}

	out := decodeStructured[boardListOut](t, callTool(t, session, "list_boards", map[string]any{}))
	for _, b := range out.Boards {
		if b.ID != board.ID {
			continue
		}
		var names []string
		for _, c := range b.Columns {
			names = append(names, c.Name)
		}
		if want := []string{"First", "Second"}; !reflect.DeepEqual(names, want) {
			t.Fatalf("columns = %v, want %v", names, want)
		}
		return
	}
	t.Fatal("board missing from list_boards")
}
