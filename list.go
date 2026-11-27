package main

import (
	"fmt"
	"sort"
	"strings"
)

// listAudioLocales returns the audio locales (dubs) an episode offers, sorted.
// It uses only episode metadata, so no playback token is requested.
func listAudioLocales(guidByLocale map[string]string) []string {
	locales := make([]string, 0, len(guidByLocale))
	for locale, guid := range guidByLocale {
		if locale != "" && guid != "" {
			locales = append(locales, locale)
		}
	}
	sort.Strings(locales)
	return locales
}

// formatQualityLines describes every video and audio representation in a
// manifest, one line each, without downloading or decrypting anything.
func formatQualityLines(sets []onDemandAdaptationSet) []string {
	var lines []string
	for _, set := range sets {
		for _, rep := range set.Representations {
			if set.IsVideo {
				lines = append(lines, fmt.Sprintf("  video %dp  (%d kbps, id %s)", rep.Height, rep.Bandwidth/1000, rep.ID))
			} else {
				lines = append(lines, fmt.Sprintf("  audio %d kbps  (id %s)", rep.Bandwidth/1000, rep.ID))
			}
		}
	}
	return lines
}

// runListMode prints the available audio dubs and/or the video and audio
// qualities for an episode URL, then returns. It requests playback info only to
// read the manifests: no Widevine license is requested and nothing is downloaded.
func runListMode(url string) {
	contentType, contentId := parseUrl(url)
	if contentType != "watch" || contentId == "" {
		fmt.Println("-list-audio and -list-qualities need an episode URL (/watch/...).")
		return
	}

	info := getEpisodeInfo(contentId)
	fmt.Printf("%s (S%02vE%02v) from %s\n", info.Title, info.EpisodeMetadata.SeasonNumber, info.EpisodeMetadata.EpisodeNumber, info.EpisodeMetadata.SeriesTitle)

	guidByLocale := buildGuidByLocale(info, contentId)
	locales := listAudioLocales(guidByLocale)

	if *listAudio {
		fmt.Printf("Available audio dubs: %s\n", strings.Join(locales, ", "))
	}

	if !*listQualities {
		return
	}

	for _, locale := range locales {
		guid := guidByLocale[locale]
		ep, err := getEpisode(guid)
		if err != nil {
			fmt.Printf("%s: playback unavailable: %v\n", locale, err)
			continue
		}

		fmt.Printf("%s:\n", locale)
		_, body, err := parseManifest(ep.ManifestURL)
		if err != nil {
			fmt.Printf("  could not read manifest: %v\n", err)
		} else if sets, err := parseOnDemand(body); err != nil {
			fmt.Printf("  could not parse manifest: %v\n", err)
		} else {
			for _, line := range formatQualityLines(sets) {
				fmt.Println(line)
			}
		}

		if err := deleteStream(guid, ep.Token); err != nil {
			fmt.Printf("  failed to release playback stream: %v\n", err)
		}
	}
}
