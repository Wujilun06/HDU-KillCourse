package version

import (
	"testing"

	"github.com/cr4n5/HDU-KillCourse/vars"
	"golang.org/x/mod/semver"
)

func TestReleaseOrder(t *testing.T) {
	if !semver.IsValid(vars.Version) {
		t.Fatal("invalid embedded version")
	}
	for _, tc := range []struct {
		latest string
		want   bool
	}{
		{"v1.4.9-secure.1", false},
		{"v1.4.9-secure.2", false},
		{"v1.4.9-secure.2+build", false},
		{"v1.4.9-secure.3", true},
		{"v1.4.9-secure.10", true},
		{"v1.4.10-secure.1", true},
		{"v1.4.8-secure.99", false},
		{"", false},
		{"invalid", false},
	} {
		if isNewer(tc.latest, "v1.4.9-secure.2") != tc.want {
			t.Errorf("unexpected result for %q", tc.latest)
		}
	}
}
