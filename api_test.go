package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEpisodeIDPattern(t *testing.T) {
	valid := []string{"GXXXX1", "G-1_2"}
	invalid := []string{"", "../etc", "a b", "x/y", "id?x=1"}
	for _, id := range valid {
		if !episodeIDPattern.MatchString(id) {
			t.Errorf("%q should be valid", id)
		}
	}
	for _, id := range invalid {
		if episodeIDPattern.MatchString(id) {
			t.Errorf("%q should be invalid", id)
		}
	}
}

// These routes return before any network call, so they run offline.
func TestAPIRoutesOffline(t *testing.T) {
	mux := newAPIMux()

	cases := []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/health", http.StatusOK},
		{http.MethodGet, "/episodes/bad%20id/audio", http.StatusBadRequest},
		{http.MethodGet, "/episodes/bad%20id/qualities", http.StatusBadRequest},
		{http.MethodPost, "/episodes/GXXXX1/audio", http.StatusMethodNotAllowed},
		{http.MethodGet, "/download/GXXXX1", http.StatusNotFound},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(c.method, c.path, nil)
		mux.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s %s: got %d, want %d", c.method, c.path, rec.Code, c.want)
		}
	}
}
