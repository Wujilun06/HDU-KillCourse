package config

import (
	"encoding/json"
	"testing"
)

func TestRejectModifiedBlob(t *testing.T) {
	raw, err := encodeConfig(&Config{})
	if err != nil {
		t.Fatal(err)
	}
	var blob protectedConfig
	if err = json.Unmarshal(raw, &blob); err != nil {
		t.Fatal(err)
	}
	blob.Data[len(blob.Data)-1] ^= 1
	raw, _ = json.Marshal(blob)
	if _, _, err = decodeConfig(raw); err == nil {
		t.Fatal("accepted tampered data")
	}
}
