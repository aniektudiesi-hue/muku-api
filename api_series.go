package main

import (
	"fmt"
	"net/http"
)

// This file exposes the season and episode listings (the -season flag and the
// series page) as read-only JSON routes. They read catalog metadata only.

// apiSeason is one season of a series.
type apiSeason struct {
	ID           string `json:"id"`
	SeasonNumber int    `json:"season_number"`
}

// apiSeasonEpisode is one episode inside a season.
type apiSeasonEpisode struct {
	ID            string   `json:"id"`
	EpisodeNumber int      `json:"episode_number"`
	Title         string   `json:"title"`
	AudioLocales  []string `json:"audio_locales"`
}

// safeFetch runs a metadata call that panics on failure, returning its error.
func safeFetch(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("catalog request failed: %v", r)
		}
	}()
	fn()
	return nil
}

// seriesSeasons lists a series' seasons.
func seriesSeasons(id string) (int, any) {
	if !episodeIDPattern.MatchString(id) {
		return http.StatusBadRequest, map[string]string{"error": "invalid series id"}
	}
	var seasons []Season
	if err := safeFetch(func() { seasons = getSeasons(id, "", "") }); err != nil {
		return http.StatusBadGateway, map[string]string{"error": err.Error()}
	}
	out := make([]apiSeason, 0, len(seasons))
	for _, s := range seasons {
		out = append(out, apiSeason{ID: s.ID, SeasonNumber: s.SeasonNumber})
	}
	return http.StatusOK, map[string]any{"series_id": id, "seasons": out}
}

// seasonEpisodes lists the episodes of one season.
func seasonEpisodes(id string) (int, any) {
	if !episodeIDPattern.MatchString(id) {
		return http.StatusBadRequest, map[string]string{"error": "invalid season id"}
	}
	var episodes []SeasonEpisode
	if err := safeFetch(func() { episodes = getSeasonEpisodes(id, "", "") }); err != nil {
		return http.StatusBadGateway, map[string]string{"error": err.Error()}
	}
	out := make([]apiSeasonEpisode, 0, len(episodes))
	for _, ep := range episodes {
		locales := make([]string, 0, len(ep.Versions))
		for _, v := range ep.Versions {
			if v != nil && v.AudioLocale != "" {
				locales = append(locales, v.AudioLocale)
			}
		}
		out = append(out, apiSeasonEpisode{
			ID:            ep.ID,
			EpisodeNumber: ep.EpisodeNumber,
			Title:         ep.Title,
			AudioLocales:  locales,
		})
	}
	return http.StatusOK, map[string]any{"season_id": id, "episodes": out}
}

func handleSeriesSeasons(w http.ResponseWriter, r *http.Request) {
	status, body := seriesSeasons(r.PathValue("id"))
	writeJSON(w, status, body)
}

func handleSeasonEpisodes(w http.ResponseWriter, r *http.Request) {
	status, body := seasonEpisodes(r.PathValue("id"))
	writeJSON(w, status, body)
}
