package vars

import "github.com/corpix/uarand"

// Version 当前版本
const UpstreamVersion = "v1.4.9"
const Version = UpstreamVersion + "-secure.1"

// DefaultUserAgent returns a randomly selected browser User-Agent.
func DefaultUserAgent() string {
	return uarand.GetRandom()
}
