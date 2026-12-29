package util

import (
	"crypto/tls"
	"errors"
	"gopkg.in/gomail.v2"
	"strings"
)

func SendEmail(host string, username string, password string, to string, subject string, body string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", username)
	m.SetHeader("To", to)
	m.SetHeader("Subject", subject)
	m.SetBody("text/plain", body)

	if host == "" || strings.ContainsAny(host, "\r\n:/@ ") || strings.ContainsAny(username+to+subject, "\r\n") {
		return errors.New("邮件配置无效")
	}
	d := secureDialer(host, username, password)
	if err := d.DialAndSend(m); err != nil {
		return err
	}
	return nil
}

func secureDialer(host, username, password string) *gomail.Dialer {
	d := gomail.NewDialer(host, 465, username, password)
	d.SSL = true
	d.TLSConfig = &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
	return d
}
