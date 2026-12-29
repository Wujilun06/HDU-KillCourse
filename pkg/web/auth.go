package web

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"sync"
)

// The random AES key is in the URL fragment, never in a request or a cookie.
// Only a one-way digest is used for HTTP request authorization.
type authenticator struct {
	fragment, bearer string
	box              cipher.AEAD
	mu               sync.Mutex
	used             map[string]bool
}

func newAuthenticator() (*authenticator, error) {
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	box, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	digest := sha256.Sum256(key)
	return &authenticator{
		fragment: base64.RawURLEncoding.EncodeToString(key),
		bearer:   "Bearer " + base64.StdEncoding.EncodeToString(digest[:]),
		box:      box, used: make(map[string]bool),
	}, nil
}

func (a *authenticator) seal(data []byte) ([]byte, error) {
	nonce := make([]byte, a.box.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return a.box.Seal(nonce, nonce, data, []byte("getConfig")), nil
}

func (a *authenticator) open(packet []byte) ([]byte, error) {
	size := a.box.NonceSize()
	if len(packet) < size+a.box.Overhead() {
		return nil, errors.New("配置消息过短")
	}
	nonce := packet[:size]
	data, err := a.box.Open(nil, nonce, packet[size:], []byte("saveConfig"))
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.used[string(nonce)] {
		return nil, errors.New("重复提交")
	}
	a.used[string(nonce)] = true
	return data, nil
}

func (a *authenticator) require(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte(a.bearer)) != 1 {
			http.Error(w, "请重新打开终端给出的完整链接", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}
