package web

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/cr4n5/HDU-KillCourse/config"
	"github.com/cr4n5/HDU-KillCourse/log"
	"github.com/iancoleman/orderedmap"
)

//go:embed main.html
var htmlFile embed.FS

// 将 OrderedMap 转化为二维数组列表
func orderedMapToArrayList(omap *orderedmap.OrderedMap) [][]string {
	if omap == nil {
		return nil
	}
	var result [][]string
	for _, key := range omap.Keys() {
		value, _ := omap.Get(key)
		if text, ok := value.(string); ok {
			result = append(result, []string{key, text})
		}
	}
	return result
}

// 将二维数组列表转化为 OrderedMap
func arrayListToOrderedMap(arrayList [][]string) *orderedmap.OrderedMap {
	omap := orderedmap.New()
	for _, item := range arrayList {
		if len(item) == 2 {
			omap.Set(item[0], item[1])
		} else {
			log.Error("二维数组列表中的项不是长度为2的数组，跳过: ", item)
		}
	}
	return omap
}

type WebConfig struct {
	CasLogin   config.CasLogin   `json:"cas_login"`
	NewjwLogin config.NewjwLogin `json:"newjw_login"`
	UserAgent  string            `json:"user_agent"`
	Cookies    config.Cookies    `json:"cookies"`
	Time       config.Time       `json:"time"`
	Course     [][]string        `json:"course"` // 使用二维数组列表来存储课程信息
	WaitCourse config.WaitCourse `json:"wait_course"`
	SmtpEmail  config.SmtpEmail  `json:"smtp_email"`
	StartTime  string            `json:"start_time"`
}

// StartWebServer returns a shutdown function. Stop editing before login reads or writes the file.
func StartWebServer() (func(), error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	auth, err := newAuthenticator()
	if err != nil {
		listener.Close()
		return nil, err
	}
	host := listener.Addr().String()
	srv := &http.Server{Handler: configHandler(auth, host), ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	go func() {
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Error("配置服务中断")
		}
	}()
	fmt.Printf("\n配置页面（请勿分享链接） http://%s/#%s\n", host, auth.fragment)
	return func() { _ = srv.Shutdown(context.Background()) }, nil
}

func configHandler(auth *authenticator, host string) http.Handler {
	var saveMu sync.Mutex
	mux := http.NewServeMux()

	// 提供 HTML 页面
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet {
			http.Error(w, "方法不允许", 405)
			return
		}
		data, err := htmlFile.ReadFile("main.html")
		if err != nil {
			http.Error(w, "无法加载页面", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
	})

	// 获取配置
	mux.HandleFunc("/getConfig", auth.require(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
			return
		}
		saveMu.Lock()
		defer saveMu.Unlock()
		cfg, err := config.LoadConfig()
		if err != nil {
			log.Error("读取配置失败: ", err)
			http.Error(w, "读取配置失败，请检查终端提示", http.StatusInternalServerError)
			return
		}

		webCfg := WebConfig{
			CasLogin:   cfg.CasLogin,
			NewjwLogin: cfg.NewjwLogin,
			UserAgent:  cfg.UserAgent,
			Cookies:    cfg.Cookies,
			Time:       cfg.Time,
			Course:     orderedMapToArrayList(cfg.Course),
			WaitCourse: cfg.WaitCourse,
			SmtpEmail:  cfg.SmtpEmail,
			StartTime:  cfg.StartTime,
		}
		// 不把密码、Cookie 等凭据回传给浏览器。
		webCfg.CasLogin.Password = ""
		webCfg.NewjwLogin.Password = ""
		webCfg.SmtpEmail.Password = ""
		webCfg.Cookies.JSESSIONID = ""
		webCfg.Cookies.Route = ""

		raw, err := json.Marshal(webCfg)
		if err != nil {
			http.Error(w, "无法编码配置", 500)
			return
		}
		packet, err := auth.seal(raw)
		if err != nil {
			http.Error(w, "无法保护配置", 500)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(packet)
	}))

	// 保存配置
	mux.HandleFunc("/saveConfig", auth.require(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
			return
		}
		if r.Header.Get("Origin") != "http://"+host || r.Header.Get("Content-Type") != "application/octet-stream" {
			http.Error(w, "请求被拒绝（CSRF 校验失败）", http.StatusForbidden)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		packet, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "请求过大或不完整", 400)
			return
		}
		raw, err := auth.open(packet)
		if err != nil {
			http.Error(w, "请重新提交加密配置", 400)
			return
		}
		defer clear(raw)
		var request WebConfig
		if err := json.Unmarshal(raw, &request); err != nil {
			http.Error(w, "无法解析配置", 400)
			return
		}
		// 串行化“读取-合并-保存”，避免并发保存互相覆盖。
		saveMu.Lock()
		defer saveMu.Unlock()

		current, err := config.LoadConfig()
		if err != nil {
			log.Error("读取配置失败: ", err)
			http.Error(w, "读取配置失败，请检查终端提示", http.StatusInternalServerError)
			return
		}
		applyWebConfig(current, &request)
		if err := current.Validate(); err != nil {
			http.Error(w, "配置验证失败，请检查账号、课程、学期及时间设置", http.StatusBadRequest)
			return
		}
		if err := config.SaveConfig(current); err != nil {
			log.Error("写入配置失败: ", err)
			http.Error(w, "保存配置失败，请检查终端提示", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("配置保存成功，请返回终端按回车继续"))
	}))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "地址不匹配", 403)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; connect-src 'self'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		mux.ServeHTTP(w, r)
	})
}

func applyWebConfig(cfg *config.Config, request *WebConfig) {
	// Changing an account or mail server must never forward an old credential.
	if cfg.CasLogin.Username != strings.TrimSpace(request.CasLogin.Username) {
		cfg.CasLogin.Password = ""
	}
	if cfg.NewjwLogin.Username != strings.TrimSpace(request.NewjwLogin.Username) {
		cfg.NewjwLogin.Password = ""
	}
	if cfg.SmtpEmail.Host != strings.TrimSpace(request.SmtpEmail.Host) || cfg.SmtpEmail.Username != strings.TrimSpace(request.SmtpEmail.Username) || request.SmtpEmail.Enabled != "1" {
		cfg.SmtpEmail.Password = ""
	}
	if cfg.CasLogin.Username != strings.TrimSpace(request.CasLogin.Username) || cfg.NewjwLogin.Username != strings.TrimSpace(request.NewjwLogin.Username) || request.CasLogin.Password != "" || request.NewjwLogin.Password != "" || request.Cookies.Enabled != "1" {
		cfg.Cookies = config.Cookies{}
	}
	cfg.CasLogin.Username = strings.TrimSpace(request.CasLogin.Username)
	cfg.CasLogin.DingDingQrLoginEnabled = request.CasLogin.DingDingQrLoginEnabled
	cfg.CasLogin.Level = request.CasLogin.Level
	if request.CasLogin.Password != "" {
		cfg.CasLogin.Password = request.CasLogin.Password
	}

	cfg.NewjwLogin.Username = strings.TrimSpace(request.NewjwLogin.Username)
	cfg.NewjwLogin.Level = request.NewjwLogin.Level
	if request.NewjwLogin.Password != "" {
		cfg.NewjwLogin.Password = request.NewjwLogin.Password
	}

	cfg.UserAgent = strings.TrimSpace(request.UserAgent)
	cfg.Time = request.Time

	cfg.Cookies.Enabled = request.Cookies.Enabled
	if request.Cookies.Enabled == "1" && request.Cookies.JSESSIONID != "" {
		cfg.Cookies.JSESSIONID = request.Cookies.JSESSIONID
	}
	if request.Cookies.Enabled == "1" && request.Cookies.Route != "" {
		cfg.Cookies.Route = request.Cookies.Route
	}

	cfg.WaitCourse = request.WaitCourse
	cfg.StartTime = strings.TrimSpace(request.StartTime)

	cfg.SmtpEmail.Host = strings.TrimSpace(request.SmtpEmail.Host)
	cfg.SmtpEmail.Username = strings.TrimSpace(request.SmtpEmail.Username)
	cfg.SmtpEmail.To = strings.TrimSpace(request.SmtpEmail.To)
	cfg.SmtpEmail.Enabled = request.SmtpEmail.Enabled
	if request.SmtpEmail.Enabled == "1" && request.SmtpEmail.Password != "" {
		cfg.SmtpEmail.Password = request.SmtpEmail.Password
	}

	cfg.Course = arrayListToOrderedMap(request.Course)
}
