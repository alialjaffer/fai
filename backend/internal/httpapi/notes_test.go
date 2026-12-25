package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestCountNotesByWorkspace(t *testing.T) {
	t.Parallel()
	_, server := newWorkspaceServer(t)

	for _, title := range []string{"One", "Two"} {
		res := postJSON(t, server.URL+"/api/notes", `{"title":"`+title+`","body_md":"body","workspace_id":1}`)
		if res.StatusCode != http.StatusCreated {
			t.Fatalf("create note status = %d", res.StatusCode)
		}
		res.Body.Close()
	}

	cases := map[string]int64{
		"/api/notes/count":                  2,
		"/api/notes/count?workspace_id=1":   2,
		"/api/notes/count?workspace_id=999": 0,
	}
	for path, want := range cases {
		got := decodeInto[map[string]int64](t, httpGet(t, server.URL+path))
		if got["count"] != want {
			t.Fatalf("%s count = %d, want %d", path, got["count"], want)
		}
	}
}

func TestListNotesReturnsBodyExcerptAndGetReturnsFullBody(t *testing.T) {
	t.Parallel()
	st, server := newWorkspaceServer(t)
	body := strings.Repeat("a", 1000)
	note, err := st.CreateNote(context.Background(), "Long", body, nil, 1)
	if err != nil {
		t.Fatal(err)
	}

	type noteBodyOnly struct {
		BodyMd string `json:"body_md"`
	}
	list := decodeInto[[]noteBodyOnly](t, httpGet(t, server.URL+"/api/notes?workspace_id=1"))
	if len(list) != 1 || len(list[0].BodyMd) != 300 {
		t.Fatalf("list bodies = %#v", list)
	}
	full := decodeInto[struct {
		Note noteBodyOnly `json:"note"`
	}](t, httpGet(t, fmt.Sprintf("%s/api/notes/%d", server.URL, note.ID)))
	if full.Note.BodyMd != body {
		t.Fatalf("single note body length = %d, want %d", len(full.Note.BodyMd), len(body))
	}
}
