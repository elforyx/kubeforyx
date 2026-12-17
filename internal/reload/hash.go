package reload

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// LoadKey decodes and validates the configuration reload key.
func LoadKey(value string) ([]byte, error) {
	key, err := hex.DecodeString(value)

	if err != nil || len(key) != 32 {
		return nil, fmt.Errorf(
			"reload key must contain 32 hex-encoded bytes",
		)
	}

	return key, nil
}

// HashContent computes a keyed fingerprint of configuration data.
func HashContent(key []byte, content any) (string, error) {
	data, err := json.Marshal(content)
	if err != nil {
		return "", err
	}

	mac := hmac.New(sha256.New, key)
	mac.Write(data)

	return hex.EncodeToString(mac.Sum(nil)), nil
}
