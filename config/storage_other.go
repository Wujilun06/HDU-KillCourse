//go:build !windows

package config

import "encoding/json"

func encodeConfig(cfg *Config) ([]byte, error) {
	encrypted := cfg.Clone()
	if err := encrypted.encryptSecrets(); err != nil {
		return nil, err
	}
	return json.MarshalIndent(encrypted, "", "    ")
}

func decodeConfig(raw []byte) (*Config, bool, error) { return legacyConfig(raw, false) }
