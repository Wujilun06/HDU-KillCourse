package util

import (
	"crypto/tls"
	"testing"
)

func TestMailRequiresVerifiedTLS(t *testing.T) {
	d := secureDialer("mail.invalid", "", "")
	if d.Port != 465 || !d.SSL || d.TLSConfig == nil || d.TLSConfig.InsecureSkipVerify || d.TLSConfig.ServerName != d.Host || d.TLSConfig.MinVersion < tls.VersionTLS12 {
		t.Fatal("unsafe TLS settings")
	}
}
