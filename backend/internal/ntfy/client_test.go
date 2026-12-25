package ntfy

import "testing"

func TestNewClientHasRequestTimeout(t *testing.T) {
	c := New("http://ntfy.example", "fai", "", "")
	if c.http.Timeout <= 0 {
		t.Fatalf("http timeout = %v, want a positive timeout so a hung server cannot block Publish", c.http.Timeout)
	}
}
