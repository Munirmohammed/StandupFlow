package crypto

import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/rand"
    "errors"
    "io"
)

func NewGCM(key []byte) (cipher.AEAD, error) {
    if len(key) != 32 {
        return nil, errors.New("key must be 32 bytes")
    }
    block, err := aes.NewCipher(key)
    if err != nil {
        return nil, err
    }
    return cipher.NewGCM(block)
}

func Encrypt(gcm cipher.AEAD, plaintext []byte) ([]byte, error) {
    nonce := make([]byte, gcm.NonceSize())
    if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
        return nil, err
    }
    ct := gcm.Seal(nonce, nonce, plaintext, nil)
    return ct, nil
}

func Decrypt(gcm cipher.AEAD, ciphertext []byte) ([]byte, error) {
    ns := gcm.NonceSize()
    if len(ciphertext) < ns {
        return nil, errors.New("ciphertext too short")
    }
    nonce := ciphertext[:ns]
    data := ciphertext[ns:]
    return gcm.Open(nil, nonce, data, nil)
}