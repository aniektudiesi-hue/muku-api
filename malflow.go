package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// catalogCrURL is the reply of GET {catalog}/api/cr-url/{malId}/{episode}.
type catalogCrURL struct {
	URL         string `json:"url"`
	CrEpisodeID string `json:"cr_episode_id"`
	OurTitle    string `json:"our_title"`
	CrTitle     string `json:"cr_title"`
	MalID       int    `json:"mal_id"`
	Episode     int    `json:"episode"`
}

// resolveCrURL asks the catalog service for the Crunchyroll watch URL of a MAL
// anime's episode. It only reads JSON; no media is fetched.
func resolveCrURL(base string, malID, episode int) (catalogCrURL, error) {
	endpoint := fmt.Sprintf("%s/api/cr-url/%d/%d", strings.TrimRight(base, "/"), malID, episode)
	client := &http.Client{Timeout: 30 * time.Second}

	resp, err := client.Get(endpoint)
	if err != nil {
		return catalogCrURL{}, fmt.Errorf("catalog request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return catalogCrURL{}, fmt.Errorf("reading catalog reply: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return catalogCrURL{}, fmt.Errorf("catalog returned %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}

	var out catalogCrURL
	if err := json.Unmarshal(body, &out); err != nil {
		return catalogCrURL{}, fmt.Errorf("catalog reply is not valid JSON: %w", err)
	}
	if !strings.Contains(out.URL, "/watch/") {
		return catalogCrURL{}, fmt.Errorf("catalog gave no Crunchyroll watch URL for MAL %d episode %d", malID, episode)
	}
	return out, nil
}
