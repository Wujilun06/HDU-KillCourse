package config

import (
	"bytes"
	"encoding/json"
	"os"
	"runtime"
	"testing"

	"github.com/iancoleman/orderedmap"
)

func TestSecretEncryptionRoundTrip(t *testing.T) {
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldDir)

	cfg := &Config{}
	cfg.CasLogin.Password = "cas-secret"
	cfg.NewjwLogin.Password = "newjw-secret"
	cfg.SmtpEmail.Password = "smtp-secret"
	cfg.Cookies.JSESSIONID = "cookie-secret"
	cfg.Cookies.Route = "route-secret"

	if err := SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}
	// 保存不能破坏调用方内存中的明文（登录流程仍要使用）。
	if cfg.CasLogin.Password != "cas-secret" {
		t.Fatal("SaveConfig 修改了内存中的明文密码")
	}

	raw, err := os.ReadFile("config.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"cas-secret", "newjw-secret", "smtp-secret", "cookie-secret", "route-secret"} {
		if bytes.Contains(raw, []byte(secret)) {
			t.Fatalf("config.json 中仍包含明文: %s", secret)
		}
	}
	if runtime.GOOS != "windows" && !bytes.Contains(raw, []byte(secretPrefix)) {
		t.Fatal("config.json 中未找到加密标记")
	}

	loaded, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if loaded.CasLogin.Password != "cas-secret" || loaded.NewjwLogin.Password != "newjw-secret" ||
		loaded.SmtpEmail.Password != "smtp-secret" || loaded.Cookies.JSESSIONID != "cookie-secret" ||
		loaded.Cookies.Route != "route-secret" {
		t.Fatal("凭据解密结果不正确")
	}

	if runtime.GOOS == "windows" {
		checkWindowsStorage(t, raw)
		return
	}
	if info, err := os.Stat("config.json"); err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("config.json 权限不是 0600: %v %v", info, err)
	}
	if info, err := os.Stat(keyFileName); err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("密钥文件权限不是 0600: %v %v", info, err)
	}
}

func TestMaskSecret(t *testing.T) {
	if maskSecret("") != "" || maskSecret("secret") != "******" {
		t.Fatal("密码脱敏结果不正确")
	}
}

func TestInitCfgSupportsPlaintextConfig(t *testing.T) {
	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldDir)

	course := orderedmap.New()
	course.Set("(2024-2025-1)-C2092011-01", "1")
	plain := &Config{
		CasLogin:   CasLogin{Username: "22010001", Password: "manual-cas", Level: "0"},
		NewjwLogin: NewjwLogin{Username: "22010001", Password: "manual-jw", Level: "1"},
		Time:       Time{XueNian: "2024", XueQi: "1"},
		Course:     course,
		WaitCourse: WaitCourse{Interval: 60, Enabled: "0"},
		StartTime:  "2024-07-25 12:00:00",
	}
	raw, err := json.MarshalIndent(plain, "", "    ")
	if err != nil {
		t.Fatal(err)
	}
	// 模拟用户手动编写明文 config.json。
	if err := os.WriteFile("config.json", raw, 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := InitCfg()
	if err != nil {
		t.Fatalf("InitCfg 不支持手动明文配置: %v", err)
	}
	if cfg.CasLogin.Password != "manual-cas" || cfg.NewjwLogin.Password != "manual-jw" {
		t.Fatal("手动明文配置读取后的内存密码不正确")
	}

	written, err := os.ReadFile("config.json")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(written, []byte("manual-cas")) || bytes.Contains(written, []byte("manual-jw")) {
		t.Fatal("手动明文配置未被加密迁移")
	}
	if runtime.GOOS == "windows" {
		checkWindowsStorage(t, written)
		return
	}
	if !bytes.Contains(written, []byte(secretPrefix)) {
		t.Fatal("迁移后的配置未包含加密标记")
	}
	if _, err := os.Stat(keyFileName); err != nil {
		t.Fatalf("迁移后未生成密钥文件: %v", err)
	}
}

func checkWindowsStorage(t *testing.T, raw []byte) {
	t.Helper()
	if !bytes.Contains(raw, []byte("dpapi-user-v1")) || bytes.Contains(raw, []byte("22010001")) {
		t.Fatal("Windows 配置未完整加密")
	}
	if _, err := os.Stat(keyFileName); !os.IsNotExist(err) {
		t.Fatal("不应生成本地密钥")
	}
}
func TestLegacyMigrationBeforeValidation(t *testing.T) {
	wd, _ := os.Getwd()
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(wd)
	cfg := &Config{}
	cfg.NewjwLogin.Password = "legacy-test-password"
	if err := cfg.encryptSecrets(); err != nil {
		t.Fatal(err)
	}
	cfg.CasLogin.Password = "legacy-plain"
	raw, _ := json.Marshal(cfg)
	if err := os.WriteFile("config.json", raw, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := InitCfg(); err == nil {
		t.Fatal("invalid courses must fail")
	}
	disk, _ := os.ReadFile("config.json")
	if bytes.Contains(disk, []byte("legacy-plain")) {
		t.Fatal("plain password left on disk")
	}
	if runtime.GOOS == "windows" {
		if err := os.Remove(keyFileName); err != nil {
			t.Fatal(err)
		}
	}
	loaded, err := LoadConfig()
	if err != nil || loaded.NewjwLogin.Password != "legacy-test-password" || loaded.CasLogin.Password != "legacy-plain" {
		t.Fatal("legacy migration failed", err)
	}
}
