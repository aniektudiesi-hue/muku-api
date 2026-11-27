package main

import "testing"

func TestExtractEtpRt(t *testing.T) {
	const value = "a76fe214-d43d-4367-bec4-cb9b8656a0e6"
	cases := map[string]string{
		"bare value":   value,
		"labelled":     "ETP_RT:" + value,
		"with newline": value + "\r\n",
		"surrounded":   "cookie=x; etp_rt=" + value + "; other=y",
	}
	for name, input := range cases {
		got, err := extractEtpRt([]byte(input))
		if err != nil {
			t.Errorf("%s: unexpected error: %v", name, err)
			continue
		}
		if got != value {
			t.Errorf("%s: got %q, want %q", name, got, value)
		}
	}
}

func TestExtractEtpRtMissing(t *testing.T) {
	if _, err := extractEtpRt([]byte("no cookie here")); err == nil {
		t.Fatal("expected an error when no UUID is present")
	}
}
