package httpapi

import (
	"net/http"
	"testing"
)

func TestMCPPathsShareOneRateLimit(t *testing.T) {
	t.Parallel()
	ts := newAgentTestServer(t)
	limited := 0
	for i := 0; i < 240; i++ {
		path := "/mcp"
		if i%2 == 1 {
			path = "/mcp/extra"
		}
		req, err := http.NewRequest(http.MethodPost, ts.server.URL+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+testAgentSecret)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode == http.StatusTooManyRequests {
			limited++
		}
	}
	if limited < 100 {
		t.Fatalf("rate limited = %d of 240 alternating requests, want the shared bucket to limit them", limited)
	}
}
