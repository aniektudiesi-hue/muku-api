package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"sort"
	"strconv"
)

// This file exposes the read-only metadata commands (-list-audio, -list-qualities
// and the -mal/-episode lookup) as a small JSON HTTP API. Nothing here downloads
// media or requests Widevine licenses.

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

type apiMalEpisodeResponse struct {
	MalID     int    `json:"mal_id"`
	Episode   int    `json:"episode"`
	WatchURL  string `json:"watch_url"`
	EpisodeID string `json:"episode_id"`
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

// episodeAudio returns the dub list for a Crunchyroll episode ID, with an HTTP status.
func episodeAudio(id string) (int, any) {
	if !episodeIDPattern.MatchString(id) {
		return http.StatusBadRequest, map[string]string{"error": "invalid episode id"}
	}
	info, err := fetchEpisodeInfo(id)
	if err != nil {
		return http.StatusBadGateway, map[string]string{"error": err.Error()}
	}
	return http.StatusOK, apiAudioResponse{
		EpisodeID:    id,
		Title:        info.Title,
		AudioLocales: listAudioLocales(buildGuidByLocale(info, id)),
	}
}

// episodeQualities returns every dub's video and audio qualities for a Crunchyroll episode ID.
func episodeQualities(id string) (int, any) {
	if !episodeIDPattern.MatchString(id) {
		return http.StatusBadRequest, map[string]string{"error": "invalid episode id"}
	}
	info, err := fetchEpisodeInfo(id)
	if err != nil {
		return http.StatusBadGateway, map[string]string{"error": err.Error()}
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
	return http.StatusOK, resp
}

// malEpisode resolves a MAL anime ID and episode number to a Crunchyroll watch
// URL through the catalog service, and returns the Crunchyroll episode ID.
func malEpisode(malID, episode int) (apiMalEpisodeResponse, int, error) {
	if malID <= 0 || episode <= 0 {
		return apiMalEpisodeResponse{}, http.StatusBadRequest, fmt.Errorf("mal id and episode must be positive numbers")
	}
	resolved, err := resolveCrURL(*catalogURL, malID, episode)
	if err != nil {
		return apiMalEpisodeResponse{}, http.StatusBadGateway, err
	}
	contentType, contentID := parseUrl(resolved.URL)
	if contentType != "watch" || !episodeIDPattern.MatchString(contentID) {
		return apiMalEpisodeResponse{}, http.StatusBadGateway, fmt.Errorf("catalog returned an unusable watch URL")
	}
	return apiMalEpisodeResponse{MalID: malID, Episode: episode, WatchURL: resolved.URL, EpisodeID: contentID}, http.StatusOK, nil
}

// malIDs parses the {mal} and {episode} path values.
func malIDs(r *http.Request) (int, int, error) {
	malID, err := strconv.Atoi(r.PathValue("mal"))
	if err != nil {
		return 0, 0, fmt.Errorf("mal id must be a number")
	}
	episode, err := strconv.Atoi(r.PathValue("episode"))
	if err != nil {
		return 0, 0, fmt.Errorf("episode must be a number")
	}
	return malID, episode, nil
}

func handleEpisodeAudio(w http.ResponseWriter, r *http.Request) {
	status, body := episodeAudio(r.PathValue("id"))
	writeJSON(w, status, body)
}

func handleEpisodeQualities(w http.ResponseWriter, r *http.Request) {
	status, body := episodeQualities(r.PathValue("id"))
	writeJSON(w, status, body)
}

func handleCrURL(w http.ResponseWriter, r *http.Request) {
	malID, episode, err := malIDs(r)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	resp, status, err := malEpisode(malID, episode)
	if err != nil {
		writeAPIError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func handleMalAudio(w http.ResponseWriter, r *http.Request) {
	malID, episode, err := malIDs(r)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	resp, status, err := malEpisode(malID, episode)
	if err != nil {
		writeAPIError(w, status, err.Error())
		return
	}
	status, body := episodeAudio(resp.EpisodeID)
	writeJSON(w, status, body)
}

func handleMalQualities(w http.ResponseWriter, r *http.Request) {
	malID, episode, err := malIDs(r)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, err.Error())
		return
	}
	resp, status, err := malEpisode(malID, episode)
	if err != nil {
		writeAPIError(w, status, err.Error())
		return
	}
	status, body := episodeQualities(resp.EpisodeID)
	writeJSON(w, status, body)
}

// newAPIMux builds the routes. Only GET is registered; there are no download routes.
func newAPIMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /episodes/{id}/audio", handleEpisodeAudio)
	mux.HandleFunc("GET /episodes/{id}/qualities", handleEpisodeQualities)
	mux.HandleFunc("GET /mal/{mal}/{episode}/cr-url", handleCrURL)
	mux.HandleFunc("GET /mal/{mal}/{episode}/audio", handleMalAudio)
	mux.HandleFunc("GET /mal/{mal}/{episode}/qualities", handleMalQualities)
	mux.HandleFunc("GET /series/{id}/seasons", handleSeriesSeasons)
	mux.HandleFunc("GET /seasons/{id}/episodes", handleSeasonEpisodes)
	return mux
}

// runAPIServer serves the metadata API on addr until the process stops.
func runAPIServer(addr string) {
	log.Printf("Read-only metadata API on http://%s (no downloads)", addr)
	if err := http.ListenAndServe(addr, newAPIMux()); err != nil {
		log.Fatal(err)
	}
}
