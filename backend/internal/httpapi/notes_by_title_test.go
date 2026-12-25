package httpapi

import (
	"net/http"
	"net/url"
	"testing"
)

func TestGetNoteByTitleAcceptsEscapedTitles(t *testing.T) {
	t.Parallel()
	_, server := newWorkspaceServer(t)

	for _, title := range []string{"50% off", "a/b"} {
		res := postJSON(t, server.URL+"/api/notes", mustJSON(t, map[string]any{"title": title, "body_md": "body", "workspace_id": 1}))
		if res.StatusCode != http.StatusCreated {
			t.Fatalf("create %q status = %d", title, res.StatusCode)
		}
		res.Body.Close()

		res = httpGet(t, server.URL+"/api/notes/by-title/"+url.PathEscape(title))
		if res.StatusCode != http.StatusOK {
			t.Fatalf("get %q status = %d", title, res.StatusCode)
		}
		res.Body.Close()
	}
}
