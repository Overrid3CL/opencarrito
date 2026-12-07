package secretbox

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
)

var (
	ErrNoKey              = errors.New("secretbox: no key configured")
	ErrUnsupportedVersion = errors.New("secretbox: unsupported version")
	ErrDecrypt            = errors.New("secretbox: decryption failed")
)

type Box struct {
	key []byte
}

func New(key []byte) (*Box, error) {
	if key == nil {
		return &Box{key: nil}, nil
	}
	
	if len(key) != 32 {
		return nil, errors.New("secretbox: key must be 32 bytes")
	}
	
	return &Box{key: key}, nil
}

func KeyFromBase64(s string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	
	if len(key) != 32 {
		return nil, errors.New("secretbox: key must be 32 bytes")
	}
	
	return key, nil
}

func (b *Box) Seal(plaintext []byte, context string) ([]byte, error) {
	if b.key == nil {
		return nil, ErrNoKey
	}
	
	block, err := aes.NewCipher(b.key)
	if err != nil {
		return nil, err
	}
	
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	
	ciphertext := gcm.Seal(nil, nonce, plaintext, []byte(context))
	
	result := make([]byte, 1+len(nonce)+len(ciphertext))
	result[0] = 1
	copy(result[1:], nonce)
	copy(result[1+len(nonce):], ciphertext)
	
	return result, nil
}

func (b *Box) Open(sealed []byte, context string) ([]byte, error) {
	if b.key == nil {
		return nil, ErrNoKey
	}
	
	if len(sealed) < 1 {
		return nil, ErrDecrypt
	}
	
	version := sealed[0]
	if version != 1 {
		return nil, ErrUnsupportedVersion
	}
	
	block, err := aes.NewCipher(b.key)
	if err != nil {
		return nil, err
	}
	
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	
	nonceSize := gcm.NonceSize()
	if len(sealed) < 1+nonceSize {
		return nil, ErrDecrypt
	}
	
	nonce := sealed[1 : 1+nonceSize]
	ciphertext := sealed[1+nonceSize:]
	
	plaintext, err := gcm.Open(nil, nonce, ciphertext, []byte(context))
	if err != nil {
		return nil, ErrDecrypt
	}
	
	return plaintext, nil
}
