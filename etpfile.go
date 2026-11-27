package main

import (
	"fmt"
	"os"
	"regexp"
)

// etpCookiePattern matches the etp_rt cookie value, which is a UUID.
var etpCookiePattern = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)

// extractEtpRt returns the first UUID found in the text, so the file may contain
// just the value or a line such as "ETP_RT: <value>".
func extractEtpRt(text []byte) (string, error) {
	match := etpCookiePattern.Find(text)
	if match == nil {
		return "", fmt.Errorf("no etp_rt value (UUID) found")
	}
	return string(match), nil
}

// readEtpRtFile loads the etp_rt cookie value from a text file. The value itself
// is never printed.
func readEtpRtFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	value, err := extractEtpRt(data)
	if err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}
	return value, nil
}
