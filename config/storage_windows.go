package config

import (
	"encoding/json"
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Use the current user's DPAPI scope. No portable AES key is created on Windows.
const protectedFormat = "dpapi-user-v1"

type protectedConfig struct {
	Format string `json:"format"`
	Data   []byte `json:"data"`
}

func dpapi(input []byte, protect bool) ([]byte, error) {
	if len(input) == 0 || uint64(len(input)) > 1<<32-1 {
		return nil, errors.New("配置长度无效")
	}
	src := windows.DataBlob{Size: uint32(len(input)), Data: &input[0]}
	var dst windows.DataBlob
	var err error
	if protect {
		err = windows.CryptProtectData(&src, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &dst)
	} else {
		err = windows.CryptUnprotectData(&src, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &dst)
	}
	if err != nil {
		return nil, errors.New("Windows 凭据保护失败，请检查当前用户和配置文件")
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(dst.Data)))
	buf := unsafe.Slice(dst.Data, dst.Size)
	defer clear(buf)
	return append([]byte(nil), buf...), nil
}

func encodeConfig(cfg *Config) ([]byte, error) {
	raw, err := json.Marshal(cfg)
	if err != nil {
		return nil, err
	}
	defer clear(raw)
	ciphertext, err := dpapi(raw, true)
	if err != nil {
		return nil, err
	}
	return json.Marshal(protectedConfig{Format: protectedFormat, Data: ciphertext})
}

func decodeConfig(raw []byte) (*Config, bool, error) {
	var box protectedConfig
	if err := json.Unmarshal(raw, &box); err != nil {
		return nil, false, err
	}
	if box.Format == "" && box.Data == nil {
		return legacyConfig(raw, true)
	}
	if box.Format != protectedFormat {
		return nil, false, errors.New("配置格式不受支持")
	}
	plain, err := dpapi(box.Data, false)
	if err != nil {
		return nil, false, err
	}
	defer clear(plain)
	var cfg Config
	if err := json.Unmarshal(plain, &cfg); err != nil {
		return nil, false, err
	}
	return &cfg, false, nil
}
