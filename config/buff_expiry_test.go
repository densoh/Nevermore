package config

import "testing"

func TestFormatBuffTimeLeft(t *testing.T) {
	cases := map[float64]string{
		1080: "about 18 minutes left",
		150:  "about 3 minutes left",
		121:  "about 2 minutes left",
		120:  "120 seconds left",
		59.2: "60 seconds left",
		1:    "1 second left",
		0.4:  "1 second left",
		-3:   "0 seconds left",
	}
	for in, want := range cases {
		if got := FormatBuffTimeLeft(in); got != want {
			t.Errorf("FormatBuffTimeLeft(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestJoinWords(t *testing.T) {
	cases := map[string][]string{
		"":                       nil,
		"bless":                  {"bless"},
		"bless and light":        {"bless", "light"},
		"bless, light and surge": {"bless", "light", "surge"},
	}
	for want, in := range cases {
		if got := JoinWords(in); got != want {
			t.Errorf("JoinWords(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestBuffDisplayName(t *testing.T) {
	if got := BuffDisplayName("detect-invisible"); got != "detect invisible" {
		t.Errorf("got %q", got)
	}
}
