package cmd

import "testing"

func TestReviewURL(t *testing.T) {
	if got := reviewURL("http://localhost:52811", false); got != "http://localhost:52811" {
		t.Errorf("reviewURL without the flag = %q", got)
	}
	if got := reviewURL("http://localhost:52811", true); got != "http://localhost:52811/?w=1" {
		t.Errorf("reviewURL with the flag = %q", got)
	}
}
