package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/alialjaffer/fai/backend/internal/store"
)

func TestMeetingOutcomeTaskSkipsDoneFirstColumn(t *testing.T) {
	t.Parallel()
	ts := newAgentTestServer(t)
	ctx := context.Background()
	ws, err := ts.store.CreateWorkspace(ctx, "Meetings", "MTG")
	if err != nil {
		t.Fatal(err)
	}
	board, err := ts.store.CreateBoard(ctx, "Actions", ws.ID)
	if err != nil {
		t.Fatal(err)
	}
	done, err := ts.store.CreateColumn(ctx, board.ID, "Done", 0, true)
	if err != nil {
		t.Fatal(err)
	}
	todo, err := ts.store.CreateColumn(ctx, board.ID, "Todo", 1, false)
	if err != nil {
		t.Fatal(err)
	}
	outcome, err := ts.store.CreateMeetingOutcome(ctx, "2026-01-05", "Weekly", "notes", nil, ws.ID, store.MeetingEvent{})
	if err != nil {
		t.Fatal(err)
	}

	url := ts.server.URL + "/api/meeting-outcomes/" + itoa(outcome.ID) + "/tasks"
	resp := postJSON(t, url, mustJSON(t, map[string]any{"title": "Follow up", "board_id": board.ID}))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	var task store.Task
	if err := json.NewDecoder(resp.Body).Decode(&task); err != nil {
		t.Fatal(err)
	}
	if task.ColumnID == done.ID || task.ColumnID != todo.ID {
		t.Fatalf("column = %d, want todo %d (not done %d)", task.ColumnID, todo.ID, done.ID)
	}
}

func TestMeetingOutcomeTaskWithoutColumnsIsBadRequest(t *testing.T) {
	t.Parallel()
	ts := newAgentTestServer(t)
	ctx := context.Background()
	ws, err := ts.store.CreateWorkspace(ctx, "Meetings", "MTG")
	if err != nil {
		t.Fatal(err)
	}
	board, err := ts.store.CreateBoard(ctx, "Empty", ws.ID)
	if err != nil {
		t.Fatal(err)
	}
	outcome, err := ts.store.CreateMeetingOutcome(ctx, "2026-01-05", "Weekly", "notes", nil, ws.ID, store.MeetingEvent{})
	if err != nil {
		t.Fatal(err)
	}

	url := ts.server.URL + "/api/meeting-outcomes/" + itoa(outcome.ID) + "/tasks"
	resp := postJSON(t, url, mustJSON(t, map[string]any{"title": "Follow up", "board_id": board.ID}))
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}
