package client

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/cr4n5/HDU-KillCourse/config"
)

func TestRedirectPolicy(t *testing.T) {
	start, _ := http.NewRequest("GET", "https://sso.hdu.edu.cn/login", nil)
	for _, tc := range []struct {
		method, target string
		blocked        bool
	}{
		{"GET", "https://newjw.hdu.edu.cn/sso/driot4login", false},
		{"GET", "http://newjw.hdu.edu.cn/sso/driot4login", true},
		{"GET", "https://example.invalid/", true},
		{"GET", "https://api.github.com/", true},
		{"POST", "https://newjw.hdu.edu.cn/", true},
	} {
		req, _ := http.NewRequest(tc.method, tc.target, nil)
		req.Header.Set("Referer", "sensitive")
		err := checkRedirect(req, []*http.Request{start})
		if (err != nil) != tc.blocked || err == nil && req.Header.Get("Referer") != "" {
			t.Errorf("bad redirect policy for %v", tc)
		}
	}
}

func TestRestoredCookiesHTTPSOnly(t *testing.T) {
	c := NewClient(nil)
	cfg := &config.Config{}
	cfg.Cookies = config.Cookies{JSESSIONID: "test", Route: "test"}
	if err := c.LoadCookies(cfg); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse("https://newjw.hdu.edu.cn/jwglxt/")
	if len(c.client.Jar.Cookies(u)) != 2 {
		t.Fatal("lost session")
	}
	u.Scheme = "http"
	if len(c.client.Jar.Cookies(u)) != 0 {
		t.Fatal("insecure cookies")
	}
}
