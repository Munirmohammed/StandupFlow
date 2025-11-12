package crypto

import (
    "crypto/cipher"
    "encoding/base64"
    "standupflow/internal/config"
)

func AEADFromConfig(cfg config.Config) (cipher.AEAD, error) {
    key, err := base64.StdEncoding.DecodeString(cfg.EncryptionKey)
    if err != nil {
        return nil, err
    }
    return NewGCM(key)
}