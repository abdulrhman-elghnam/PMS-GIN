package service

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"

	"golang.org/x/crypto/bcrypt"
)

type Security struct {
	cipher  cipher.AEAD
	codeKey []byte
}

func NewSecurity(encryptionKey []byte) (Security, error) {
	block, err := aes.NewCipher(encryptionKey)
	if err != nil {
		return Security{}, err
	}
	sealer, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return Security{}, err
	}
	codeKey, err := hkdf.Key(sha256.New, encryptionKey, nil, "one-time codes", sha256.Size)
	return Security{sealer, codeKey}, err
}

func (s Security) HashPassword(plain string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(hash), err
}

func (s Security) CheckPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

func (s Security) NewToken() (token string, hash []byte) {
	token = rand.Text()
	return token, s.HashToken(token)
}

func (s Security) HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func (s Security) HashCode(code string) []byte {
	mac := hmac.New(sha256.New, s.codeKey)
	mac.Write([]byte(code))
	return mac.Sum(nil)
}

func (s Security) Encrypt(plain string) string {
	return base64.RawURLEncoding.EncodeToString(s.cipher.Seal(nil, nil, []byte(plain), nil))
}

func (s Security) Decrypt(encrypted string) (string, error) {
	sealed, err := base64.RawURLEncoding.DecodeString(encrypted)
	if err != nil {
		return "", err
	}
	plain, err := s.cipher.Open(nil, nil, sealed, nil)
	return string(plain), err
}
