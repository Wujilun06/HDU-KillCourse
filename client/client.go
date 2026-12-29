package client

import (
	"errors"
	"golang.org/x/net/publicsuffix"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"github.com/cr4n5/HDU-KillCourse/config"

	"github.com/cr4n5/HDU-KillCourse/vars"
)

type ClientBodyConfig struct {
	XkkzId map[string]string
	Ccdm   string
	BhId   string
	JgId   string
	Xsbj   string
	Xz     string
	Mzm    string
	Xslbdm string
	Xbm    string
	ZyfxId string
	XqhId  string
}

// Client 客户端结构体
type Client struct {
	client           *http.Client
	ClientBodyConfig *ClientBodyConfig
	UserAgent        string
	NjdmIDXs         string
	ZyhIDXs          string
}

// NewClient 创建一个新的客户端
func NewClient(cfg *config.Config) *Client {
	// 创建一个cookie jar
	jar, _ := cookiejar.New(&cookiejar.Options{PublicSuffixList: publicsuffix.List})
	userAgent := vars.DefaultUserAgent()
	if cfg != nil && cfg.UserAgent != "" {
		userAgent = cfg.UserAgent
	}
	return &Client{
		client: &http.Client{
			Jar: jar, Timeout: 45 * time.Second, CheckRedirect: checkRedirect,
		},
		UserAgent: userAgent,
	}
}

func (c *Client) Get(url string, headers map[string]string) ([]byte, int, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, 0, err
	}

	// 添加请求头
	req.Header.Set("User-Agent", c.UserAgent)
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	result, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	return result, resp.StatusCode, nil
}

func (c *Client) Post(url string, formData string, headers map[string]string) ([]byte, int, error) {
	req, err := http.NewRequest("POST", url, strings.NewReader(formData))
	if err != nil {
		return nil, 0, err
	}

	// 添加请求头
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", c.UserAgent)
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := c.do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	result, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	return result, resp.StatusCode, nil
}

// SaveCookies 保存cookies
func (c *Client) SaveCookies(cfg *config.Config) error {
	urlStr := "https://newjw.hdu.edu.cn/jwglxt"
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return err
	}
	cookies := c.client.Jar.Cookies(parsedURL)
	for _, cookie := range cookies {
		if cookie.Name == "JSESSIONID" {
			cfg.Cookies.JSESSIONID = cookie.Value
		}
		if cookie.Name == "route" {
			cfg.Cookies.Route = cookie.Value
		}
	}
	// 保存配置文件
	err = config.SaveConfig(cfg)
	if err != nil {
		return err
	}

	return nil
}

// LoadCookies 加载cookies
func (c *Client) LoadCookies(cfg *config.Config) error {
	urlStr := "https://newjw.hdu.edu.cn/jwglxt"
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return err
	}
	cookies := []*http.Cookie{
		{
			Secure: true, HttpOnly: true, Path: "/jwglxt", Name: "JSESSIONID",
			Value: cfg.Cookies.JSESSIONID,
		},
		{
			Secure: true, HttpOnly: true, Path: "/jwglxt", Name: "route",
			Value: cfg.Cookies.Route,
		},
	}
	c.client.Jar.SetCookies(parsedURL, cookies)

	return nil
}

var errDestination = errors.New("已阻止非 HTTPS 请求或不受信任的跳转")

func allowed(u *url.URL) bool {
	if u.Scheme != "https" || u.User != nil {
		return false
	}
	switch u.Host {
	case "newjw.hdu.edu.cn", "sso.hdu.edu.cn", "api.github.com":
		return true
	}
	return false
}
func checkRedirect(next *http.Request, via []*http.Request) error {
	if len(via) == 0 || len(via) >= 10 || !allowed(next.URL) {
		return errDestination
	}
	prev := via[len(via)-1]
	if prev.URL.Host != next.URL.Host && (next.Method != http.MethodGet || next.URL.Host == "api.github.com" || prev.URL.Host == "api.github.com") {
		return errDestination
	}
	next.Header.Del("Referer")
	return nil
}

func (c *Client) do(req *http.Request) (*http.Response, error) {
	if !allowed(req.URL) {
		return nil, errDestination
	}
	resp, err := c.client.Do(req)
	// The URL may contain a CAS ticket or QR identifier.
	if errors.Is(err, errDestination) {
		return nil, errDestination
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		return nil, ue.Err
	}
	return resp, err
}
