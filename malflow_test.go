package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestResolveCrURLReadsWatchURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/cr-url/59741/3" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"mal_id":59741,"episode":3,"our_title":"The Raid Quest","url":"https://www.crunchyroll.com/watch/GE00378022JAJP","cr_episode_id":"GE00378022JAJP"}`))
	}))
	defer srv.Close()

	got, err := resolveCrURL(srv.URL+"/", 59741, 3)
	if err != nil {
		t.Fatalf("resolveCrURL: %v", err)
	}
	if got.URL != "https://www.crunchyroll.com/watch/GE00378022JAJP" {
		t.Errorf("URL = %q", got.URL)
	}
}

func TestResolveCrURLRejectsErrorsAndNonWatchURLs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/1") {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"not found"}`))
			return
		}
		_, _ = w.Write([]byte(`{"url":"https://example.com/other"}`))
	}))
	defer srv.Close()

	if _, err := resolveCrURL(srv.URL, 1, 1); err == nil {
		t.Error("expected an error for a 404 reply")
	}
	if _, err := resolveCrURL(srv.URL, 2, 2); err == nil {
		t.Error("expected an error when the URL is not a watch URL")
	}
}
