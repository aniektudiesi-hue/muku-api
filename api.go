package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"sort"
)

// This file exposes the read-only metadata commands (-list-audio and
// -list-qualities) as a small JSON HTTP API. Nothing here downloads media or
// requests Widevine licenses.

// episodeIDPattern accepts Crunchyroll content IDs (letters, digits, '-' and '_').
var episodeIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

type apiAudioResponse struct {
	EpisodeID    string   `json:"episode_id"`
	Title        string   `json:"title"`
	AudioLocales []string `json:"audio_locales"`
}

type apiVideoQuality struct {
	Height      uint64 `json:"height"`
	BitrateKbps uint64 `json:"bitrate_kbps"`
	ID          string `json:"id"`
}

type apiAudioQuality struct {
	BitrateKbps uint64 `json:"bitrate_kbps"`
	ID          string `json:"id"`
}

type apiDub struct {
	Locale string            `json:"locale"`
	Video  []apiVideoQuality `json:"video"`
	Audio  []apiAudioQuality `json:"audio"`
	Error  string            `json:"error,omitempty"`
}

type apiQualitiesResponse struct {
	EpisodeID string   `json:"episode_id"`
	Title     string   `json:"title"`
	Dubs      []apiDub `json:"dubs"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeAPIError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// fetchEpisodeInfo wraps getEpisodeInfo, which panics on failure, as an error.
func fetchEpisodeInfo(id string) (info EpisodeInfo, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("could not load episode metadata: %v", r)
		}
	}()
	return getEpisodeInfo(id), nil
}

// fetchDubQualities reads one dub's manifest and returns its video and audio
// representations, highest video height first. The playback stream is released
// afterwards. No license is requested.
func fetchDubQualities(guid string) ([]apiVideoQuality, []apiAudioQuality, error) {
	ep, err := getEpisode(guid)
	if err != nil {
		return nil, nil, err
	}
	defer func() {
		if derr := deleteStream(guid, ep.Token); derr != nil {
			log.Printf("failed to release playback stream %s: %v", guid, derr)
		}
	}()

	_, body, err := parseManifest(ep.ManifestURL)
	if err != nil {
		return nil, nil, err
	}
	sets, err := parseOnDemand(body)
	if err != nil {
		return nil, nil, err
	}

	video := make([]apiVideoQuality, 0)
	audio := make([]apiAudioQuality, 0)
	for _, set := range sets {
		for _, rep := range set.Representations {
			if set.IsVideo {
				video = append(video, apiVideoQuality{Height: rep.Height, BitrateKbps: rep.Bandwidth / 1000, ID: rep.ID})
			} else {
				audio = append(audio, apiAudioQuality{BitrateKbps: rep.Bandwidth / 1000, ID: rep.ID})
			}
		}
	}
	sort.SliceStable(video, func(i, j int) bool { return video[i].Height > video[j].Height })
	return video, audio, nil
}

func handleEpisodeAudio(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !episodeIDPattern.MatchString(id) {
		writeAPIError(w, http.StatusBadRequest, "invalid episode id")
		return
	}
	info, err := fetchEpisodeInfo(id)
	if err != nil {
		writeAPIError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, apiAudioResponse{
		EpisodeID:    id,
		Title:        info.Title,
		AudioLocales: listAudioLocales(buildGuidByLocale(info, id)),
	})
}

func handleEpisodeQualities(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !episodeIDPattern.MatchString(id) {
		writeAPIError(w, http.StatusBadRequest, "invalid episode id")
		return
	}
	info, err := fetchEpisodeInfo(id)
	if err != nil {
		writeAPIError(w, http.StatusBadGateway, err.Error())
		return
	}

	guidByLocale := buildGuidByLocale(info, id)
	resp := apiQualitiesResponse{EpisodeID: id, Title: info.Title, Dubs: []apiDub{}}
	for _, locale := range listAudioLocales(guidByLocale) {
		dub := apiDub{Locale: locale}
		video, audio, err := fetchDubQualities(guidByLocale[locale])
		if err != nil {
			dub.Error = err.Error()
		} else {
			dub.Video, dub.Audio = video, audio
		}
		resp.Dubs = append(resp.Dubs, dub)
	}
	writeJSON(w, http.StatusOK, resp)
}

// newAPIMux builds the routes. Only GET is registered; there are no download routes.
func newAPIMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /episodes/{id}/audio", handleEpisodeAudio)
	mux.HandleFunc("GET /episodes/{id}/qualities", handleEpisodeQualities)
	return mux
}

// runAPIServer serves the metadata API on addr until the process stops.
func runAPIServer(addr string) {
	log.Printf("Read-only metadata API on http://%s (no downloads)", addr)
	if err := http.ListenAndServe(addr, newAPIMux()); err != nil {
		log.Fatal(err)
	}
}
