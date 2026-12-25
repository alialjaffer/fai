package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/alialjaffer/fai/backend/internal/store"
	"github.com/alialjaffer/fai/backend/internal/store/lite"
)

func TestMoveTaskBetweenCollapsedNeighborsKeepsOrder(t *testing.T) {
	t.Parallel()
	st, err := lite.New(filepath.Join(t.TempDir(), "fai.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	first := chatTask(t, st, "First", "task", nil)
	second := chatTask(t, st, "Second", "task", nil)
	moved := chatTask(t, st, "Moved", "task", nil)
	if err := st.SetTaskPosition(ctx, first.ID, 1024); err != nil {
		t.Fatal(err)
	}
	if err := st.SetTaskPosition(ctx, second.ID, 1024+1e-7); err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(NewRouter(&Server{Store: st}))
	defer server.Close()
	body := fmt.Sprintf(`{"column_id":1,"after_task_id":%d,"before_task_id":%d}`, first.ID, second.ID)
	res := postJSON(t, idURL(server.URL+"/api/tasks", moved.ID)+"/move", body)
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("move = %d", res.StatusCode)
	}

	got := map[int64]store.Task{}
	for _, task := range []store.Task{first, second, moved} {
		current, err := st.GetTask(ctx, task.ID)
		if err != nil {
			t.Fatal(err)
		}
		got[task.ID] = current
	}
	var placed store.Task
	if err := json.NewDecoder(res.Body).Decode(&placed); err != nil {
		t.Fatal(err)
	}
	lo, hi := got[first.ID].Position, got[second.ID].Position
	if !(lo < placed.Position && placed.Position < hi) {
		t.Fatalf("moved position %v not between neighbors %v and %v", placed.Position, lo, hi)
	}
}
