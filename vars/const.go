package vars

import "github.com/corpix/uarand"

const (
	Version          = "v1.4.9-secure.3"
	Repository       = "Wujilun06/HDU-KillCourse"
	RepositoryURL    = "https://github.com/" + Repository
	LatestReleaseAPI = "https://api.github.com/repos/" + Repository + "/releases/latest"
	LatestReleaseURL = RepositoryURL + "/releases/latest"
)

// DefaultUserAgent returns a randomly selected browser User-Agent.
func DefaultUserAgent() string {
	return uarand.GetRandom()
}
