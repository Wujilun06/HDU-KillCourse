package web

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/cr4n5/HDU-KillCourse/config"
)

func TestConfigSecurity(t *testing.T) {
	a, err := newAuthenticator()
	if err != nil {
		t.Fatal(err)
	}
	host := "127.0.0.1:12345"
	handler := configHandler(a, host)
	for _, tc := range []struct {
		host, origin, bearer string
		status               int
	}{
		{"other.invalid", "", a.bearer, 403},
		{host, "http://" + host, "", 401},
		{host, "https://" + host, a.bearer, 403},
		{host, "http://" + host, a.bearer, 400},
	} {
		r := httptest.NewRequest("POST", "http://"+tc.host+"/saveConfig", bytes.NewBufferString("{}"))
		r.Header.Set("Authorization", tc.bearer)
		r.Header.Set("Content-Type", "application/octet-stream")
		r.Header.Set("Origin", tc.origin)
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, r)
		if out.Code != tc.status {
			t.Fatalf("status %d, want %d", out.Code, tc.status)
		}
	}
	out := httptest.NewRecorder()
	handler.ServeHTTP(out, httptest.NewRequest(http.MethodGet, "http://"+host+"/getConfig", nil))
	if out.Code != 401 {
		t.Fatal("configuration exposed")
	}
	packet, err := a.seal([]byte("redacted"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = a.open(packet); err == nil {
		t.Fatal("response accepted as request")
	}
	nonce := make([]byte, a.box.NonceSize())
	request := a.box.Seal(nonce, nonce, []byte("data"), []byte("saveConfig"))
	if _, err = a.open(request); err != nil {
		t.Fatal(err)
	}
	if _, err = a.open(request); err == nil {
		t.Fatal("duplicate accepted")
	}
}

func TestAccountChange(t *testing.T) {
	c := &config.Config{}
	c.CasLogin = config.CasLogin{Username: "student", Password: "old"}
	c.SmtpEmail = config.SmtpEmail{Host: "before.invalid", Password: "old", Enabled: "1"}
	c.Cookies = config.Cookies{JSESSIONID: "old", Enabled: "1"}
	var req WebConfig
	req.CasLogin.Username = "another"
	req.SmtpEmail = config.SmtpEmail{Host: "after.invalid", Enabled: "1"}
	req.Cookies.Enabled = "1"
	applyWebConfig(c, &req)
	if c.CasLogin.Password != "" || c.SmtpEmail.Password != "" || c.Cookies.JSESSIONID != "" {
		t.Fatal("retained stale credentials")
	}
}
