package apt

import (
	"strings"
	"testing"
)

// TestReleaseMatchers pins which Ubuntu releases take the legacy sources.list
// path and which rely on a deb822 ubuntu.sources.
func TestReleaseMatchers(t *testing.T) {
	tests := []struct {
		release string
		jammy   bool
		deb822  bool
	}{
		{release: "jammy", jammy: true, deb822: false},
		{release: "noble", jammy: false, deb822: true},
		{release: "resolute", jammy: false, deb822: true},
		{release: "focal", jammy: false, deb822: false},
		{release: "bionic", jammy: false, deb822: false},
	}

	for _, tt := range tests {
		t.Run(tt.release, func(t *testing.T) {
			if got := jammyRegex.MatchString(tt.release); got != tt.jammy {
				t.Errorf("jammyRegex.MatchString(%q) = %v, want %v", tt.release, got, tt.jammy)
			}
			if got := deb822Regex.MatchString(tt.release); got != tt.deb822 {
				t.Errorf("deb822Regex.MatchString(%q) = %v, want %v", tt.release, got, tt.deb822)
			}
		})
	}
}

// TestBuildDeb822SourcesContent verifies the generated .sources file names every
// suite the release needs, for each release that uses the deb822 format.
func TestBuildDeb822SourcesContent(t *testing.T) {
	for _, release := range []string{"noble", "resolute"} {
		t.Run(release, func(t *testing.T) {
			content := buildDeb822SourcesContent(release)

			required := []string{
				"Suites: " + release + " " + release + "-updates " + release + "-backports",
				"Suites: " + release + "-security",
				"URIs: http://archive.ubuntu.com/ubuntu/",
				"URIs: http://security.ubuntu.com/ubuntu/",
				"Components: main restricted universe multiverse",
				"Signed-By: /usr/share/keyrings/ubuntu-archive-keyring.gpg",
			}

			for _, want := range required {
				if !strings.Contains(content, want) {
					t.Errorf("generated sources for %q missing %q\ngot:\n%s", release, want, content)
				}
			}
		})
	}
}
