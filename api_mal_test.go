package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Invalid MAL inputs are rejected before any network call, so these run offline.
func TestMalRoutesRejectBadInputOffline(t *testing.T) {
	mux := newAPIMux()

	cases := []struct {
		path string
		want int
	}{
		{"/mal/abc/3/cr-url", http.StatusBadRequest},
		{"/mal/59741/x/audio", http.StatusBadRequest},
		{"/mal/0/3/qualities", http.StatusBadRequest},
		{"/mal/59741/-1/cr-url", http.StatusBadRequest},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, c.path, nil))
		if rec.Code != c.want {
			t.Errorf("GET %s: got %d, want %d", c.path, rec.Code, c.want)
		}
	}
}
