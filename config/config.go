package config

import (
	"encoding/json"
	"errors"
	"os"

	"github.com/cr4n5/HDU-KillCourse/log"
	"github.com/iancoleman/orderedmap"
)

// Config 配置文件结构体
type Config struct {
	CasLogin                `json:"cas_login"`
	NewjwLogin              `json:"newjw_login"`
	UserAgent               string `json:"user_agent"`
	Cookies                 `json:"cookies"`
	Time                    `json:"time"`
	Course                  *orderedmap.OrderedMap `json:"course"`
	WaitCourse              `json:"wait_course"`
	SmtpEmail               `json:"smtp_email"`
	StartTime               string `json:"start_time"`
	ClientBodyConfigEnabled string `json:"ClientBodyConfigEnabled,omitempty"`
	CrossGradeEnabled       string `json:"CrossGradeEnabled,omitempty"`
}

// CasLogin CAS 登录配置
type CasLogin struct {
	Username               string `json:"username"`
	Password               string `json:"password"`
	DingDingQrLoginEnabled string `json:"dingDingQrLoginEnabled"`
	Level                  string `json:"level"`
}

// NewjwLogin 新教务登录配置
type NewjwLogin struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Level    string `json:"level"`
}

// Cookies Cookie 配置
type Cookies struct {
	JSESSIONID string `json:"JSESSIONID"`
	Route      string `json:"route"`
	Enabled    string `json:"enabled"`
}

// Time 学年学期配置
type Time struct {
	XueNian string `json:"XueNian"`
	XueQi   string `json:"XueQi"`
}

// WaitCourse 蹲课配置
type WaitCourse struct {
	Interval int    `json:"interval"`
	Enabled  string `json:"enabled"`
}

// SmtpEmail SMTP 邮件配置
type SmtpEmail struct {
	Host     string `json:"host"`
	Username string `json:"username"`
	Password string `json:"password"`
	To       string `json:"to"`
	Enabled  string `json:"enabled"`
}

func InitCfg() (*Config, error) {
	cfg, err := readConfig(false)
	if err != nil {
		return nil, err
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	cfg.PrintConfig()
	return cfg, nil
}

// 默认配置文件
var DefaultConfig = `{
    "cas_login": {
        "username": "2201xxxx",
        "password": "",
        "dingDingQrLoginEnabled": "0",
        "level": "0"
    },
    "newjw_login": {
        "username": "2201xxxx",
        "password": "",
        "level": "1"
    },
	"user_agent": "",
    "cookies": {
        "JSESSIONID": "",
        "route": "",
        "enabled": "1"
    },
    "time": {
        "XueNian": "2024",
        "XueQi": "1"
    },
    "course": {
        "(2024-2025-1)-C2092011-01" : "1"
    },
    "wait_course": {
        "interval": 60,
        "enabled": "0"
    },
    "smtp_email": {
        "host": "smtp.qq.com",
        "username": "...@qq.com",
        "password": "",
        "to": "...@qq.com",
        "enabled": "0"
    },
    "start_time": "2024-07-25 12:00:00"
}`

// LoadConfig 加载配置文件  用于在线编辑配置
func LoadConfig() (*Config, error) { return readConfig(true) }

func readConfig(defaults bool) (*Config, error) {
	raw, err := os.ReadFile("config.json")
	if defaults && os.IsNotExist(err) {
		var cfg Config
		if err := json.Unmarshal([]byte(DefaultConfig), &cfg); err != nil {
			return nil, err
		}
		return &cfg, nil
	}
	if err != nil {
		return nil, err
	}
	if err := os.Chmod("config.json", 0600); err != nil {
		return nil, err
	}
	cfg, migrate, err := decodeConfig(raw)
	if err != nil {
		return nil, err
	}
	// Protect legacy input even if later course validation fails.
	if migrate {
		if err := SaveConfig(cfg); err != nil {
			return nil, errors.New("配置迁移失败，原文件可能仍含明文，请检查目录写权限")
		}
	}
	return cfg, nil
}

// Validate 验证配置文件
func (cfg *Config) Validate() error {
	if cfg.CasLogin.DingDingQrLoginEnabled != "1" && (cfg.CasLogin.Username == "" || cfg.CasLogin.Password == "") && (cfg.NewjwLogin.Username == "" || cfg.NewjwLogin.Password == "") {
		return errors.New("用户名或密码为空")
	}
	if cfg.Time.XueNian == "" || cfg.Time.XueQi == "" {
		return errors.New("学年或学期为空")
	}
	if cfg.Course == nil {
		return errors.New("课程为空")
	}
	// 校验课程信息 (2024-2025-1) 是否与学年学期匹配
	for _, k := range cfg.Course.Keys() {
		v, _ := cfg.Course.Get(k)
		if len(k) < 12 {
			return errors.New("课程信息格式错误: " + k)
		}
		if k[1:5] != cfg.Time.XueNian || k[11:12] != cfg.Time.XueQi {
			// k[1:5] 是学年，k[11:12] 是学期
			return errors.New("课程信息学年学期与配置不匹配: " + k)
		}
		if v == "" {
			return errors.New("课程信息值为空: " + k)
		}
	}
	if cfg.WaitCourse.Interval <= 0 && cfg.WaitCourse.Enabled == "1" {
		return errors.New("WaitCourse为空")
	}
	if cfg.SmtpEmail.Enabled == "1" {
		if cfg.SmtpEmail.Host == "" || cfg.SmtpEmail.Username == "" || cfg.SmtpEmail.Password == "" || cfg.SmtpEmail.To == "" {
			return errors.New("SmtpEmail为空")
		}
	}
	if cfg.WaitCourse.Enabled == "1" {
		if cfg.StartTime == "" {
			return errors.New("StartTime为空")
		}
	}

	return nil
}

// PrintConfig 打印配置文件
func (cfg *Config) PrintConfig() {
	// 打印配置文件
	// 空行
	log.Info("")

	log.Info(log.InfoColor("CasLogin:"))
	log.Info("  Username: ", maskSecret(cfg.CasLogin.Username))
	log.Info("  Password: ", maskSecret(cfg.CasLogin.Password))
	log.Info("  DingDingQrLoginEnabled: ", cfg.CasLogin.DingDingQrLoginEnabled)
	log.Info("  Level: ", cfg.CasLogin.Level)
	log.Info(log.InfoColor("NewjwLogin:"))
	log.Info("  Username: ", maskSecret(cfg.NewjwLogin.Username))
	log.Info("  Password: ", maskSecret(cfg.NewjwLogin.Password))
	log.Info("  Level: ", cfg.NewjwLogin.Level)
	log.Info(log.InfoColor("XueNian: "), cfg.Time.XueNian)
	log.Info(log.InfoColor("XueQi: "), cfg.Time.XueQi)
	log.Info(log.InfoColor("WaitCourse:"))
	log.Info("  Interval: ", cfg.WaitCourse.Interval)
	log.Info("  Enabled: ", cfg.WaitCourse.Enabled)
	log.Info(log.InfoColor("SmtpEmail:"))
	if cfg.SmtpEmail.Enabled == "1" {
		log.Info("  Host: ", cfg.SmtpEmail.Host)
		log.Info("  Username: ", maskSecret(cfg.SmtpEmail.Username))
		log.Info("  Password: ", maskSecret(cfg.SmtpEmail.Password))
		log.Info("  To: ", maskSecret(cfg.SmtpEmail.To))
	} else {
		log.Info("  SmtpEmailEnabled: ", cfg.SmtpEmail.Enabled)
	}
	log.Info(log.InfoColor("StartTime: "), cfg.StartTime)
	log.Info(log.InfoColor("Course:"))
	for _, k := range cfg.Course.Keys() {
		v, _ := cfg.Course.Get(k)
		log.Info(k, ": ", v)
	}

	// 空行
	log.Info("")
}

// SaveConfig 保存配置文件
func SaveConfig(cfg *Config) error {
	data, err := encodeConfig(cfg)
	if err != nil {
		return err
	}
	// Keep the previous file intact on any write or sync error.
	f, err := os.CreateTemp(".", ".config-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), "config.json")
}

// Clone 返回配置的深拷贝（包括有序课程表）。
func (cfg *Config) Clone() *Config {
	clone := *cfg
	if cfg.Course != nil {
		course := orderedmap.New()
		for _, key := range cfg.Course.Keys() {
			value, _ := cfg.Course.Get(key)
			course.Set(key, value)
		}
		clone.Course = course
	}
	return &clone
}
