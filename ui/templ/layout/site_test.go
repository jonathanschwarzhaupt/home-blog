package layout

import "testing"

func TestPageTitle(t *testing.T) {
	tests := map[string]string{
		"":                      "Jonathan Schwarzhaupt",
		"Jonathan Schwarzhaupt": "Jonathan Schwarzhaupt",
		"About":                 "About · Jonathan Schwarzhaupt",
	}
	for in, want := range tests {
		if got := pageTitle(in); got != want {
			t.Errorf("pageTitle(%q) = %q; want %q", in, got, want)
		}
	}
}

func TestPageDescription_FallsBackToTheSiteDescription(t *testing.T) {
	if got := pageDescription(""); got != defaultDescription {
		t.Errorf("pageDescription(\"\") = %q; want the default", got)
	}
	if got := pageDescription("Why it matters"); got != "Why it matters" {
		t.Errorf("pageDescription kept %q; want the page's own", got)
	}
}
