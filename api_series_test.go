package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Invalid IDs are rejected before any network call, so these run offline.
func TestSeriesRoutesRejectBadIDsOffline(t *testing.T) {
	mux := newAPIMux()
	cases := []struct {
		path string
		want int
	}{
		{"/series/bad%20id/seasons", http.StatusBadRequest},
		{"/seasons/bad%20id/episodes", http.StatusBadRequest},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, c.path, nil))
		if rec.Code != c.want {
			t.Errorf("GET %s: got %d, want %d", c.path, rec.Code, c.want)
		}
	}
}
