package client

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type releaseTransport func(*http.Request) (*http.Response, error)

func (fn releaseTransport) RoundTrip(r *http.Request) (*http.Response, error) { return fn(r) }

func TestGetReleases(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
		ok     bool
	}{
		{200, `{"tag_name":"v1.4.9-secure.10"}`, true},
		{403, `{"message":"rate limit"}`, false},
		{404, `{}`, false},
		{200, "invalid", false},
	} {
		c := NewClient(nil)
		c.client.Transport = releaseTransport(func(r *http.Request) (*http.Response, error) {
			if r.Method != "GET" || r.URL.String() != "https://api.github.com/repos/Wujilun06/HDU-KillCourse/releases/latest" {
				t.Fatalf("wrong release endpoint: %s %s", r.Method, r.URL)
			}
			if r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
				t.Fatal("unexpected credentials")
			}
			return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})
		got, err := c.GetReleases()
		if (err == nil) != tc.ok || tc.ok && got.TagName != "v1.4.9-secure.10" {
			t.Errorf("status %d: release=%v err=%v", tc.status, got, err)
		}
	}
}
