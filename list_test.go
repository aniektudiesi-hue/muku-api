package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestListAudioLocalesSortedAndSkipsEmpty(t *testing.T) {
	got := listAudioLocales(map[string]string{
		"ja-JP": "guid-ja",
		"en-US": "guid-en",
		"fr-FR": "",
		"":      "guid-x",
	})
	want := []string{"en-US", "ja-JP"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("listAudioLocales = %v, want %v", got, want)
	}
}

func TestFormatQualityLinesListsVideoAndAudio(t *testing.T) {
	const mpdXML = `<?xml version="1.0"?>
<MPD xmlns="urn:mpeg:dash:schema:mpd:2011">
  <Period>
    <AdaptationSet contentType="video" mimeType="video/mp4">
      <Representation id="v720" bandwidth="4386044" height="720"><BaseURL>v720.mp4</BaseURL></Representation>
      <Representation id="v1080" bandwidth="16481538" height="1080"><BaseURL>v1080.mp4</BaseURL></Representation>
    </AdaptationSet>
    <AdaptationSet contentType="audio" mimeType="audio/mp4">
      <Representation id="a192" bandwidth="199094"><BaseURL>a.mp4</BaseURL></Representation>
    </AdaptationSet>
  </Period>
</MPD>`

	sets, err := parseOnDemand([]byte(mpdXML))
	if err != nil {
		t.Fatalf("parseOnDemand: %v", err)
	}
	lines := strings.Join(formatQualityLines(sets), "\n")

	for _, want := range []string{
		"video 720p  (4386 kbps, id v720)",
		"video 1080p  (16481 kbps, id v1080)",
		"audio 199 kbps  (id a192)",
	} {
		if !strings.Contains(lines, want) {
			t.Errorf("output missing %q\nfull output:\n%s", want, lines)
		}
	}
}
