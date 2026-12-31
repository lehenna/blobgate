// Package auth reúne contraseñas, tokens, cifrado y límite de intentos.
package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"

	"blobgate/internal/fault"

	"golang.org/x/crypto/bcrypt"
)

const (
	minPassword = 12
	maxPassword = 72 // límite de bcrypt, en bytes
	bcryptCost  = 12
	TokenPrefix = "bg_"
	// ManagementPrefix distingue a simple vista un token que administra Blobgate.
	ManagementPrefix = "bga_"
)

const ErrPassword = fault.Rule("the password must have between 12 and 72 characters")

// hashSlots limita los bcrypt simultáneos para que el login no agote la CPU.
var hashSlots = make(chan struct{}, 4)

func HashPassword(pw string) (string, error) {
	if len(pw) < minPassword || len(pw) > maxPassword {
		return "", ErrPassword
	}
	hashSlots <- struct{}{}
	defer func() { <-hashSlots }()
	h, err := bcrypt.GenerateFromPassword([]byte(pw), bcryptCost)
	return string(h), err
}

// dummyHash iguala el tiempo de respuesta cuando el usuario no existe.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("blobgate-usuario-inexistente"), bcryptCost)

func CheckPassword(hash, pw string) bool {
	hashSlots <- struct{}{}
	defer func() { <-hashSlots }()
	if hash == "" {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(pw))
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

// RandomString devuelve 256 bits aleatorios en base64url.
func RandomString() string {
	b := make([]byte, 32)
	rand.Read(b) // no devuelve error: Go aborta si falla el sistema
	return base64.RawURLEncoding.EncodeToString(b)
}

// HashToken es suficiente para valores aleatorios de 256 bits.
func HashToken(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}

// Cipher cifra las credenciales S3 en reposo.
type Cipher struct{ aead cipher.AEAD }

func NewCipher(masterKey string) (*Cipher, error) {
	key, err := hkdf.Key(sha256.New, []byte(masterKey), nil, "blobgate/s3-credentials/v1", 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	return &Cipher{aead}, err
}

func (c *Cipher) Encrypt(plain string) []byte {
	return c.aead.Seal(nil, nil, []byte(plain), nil)
}

func (c *Cipher) Decrypt(data []byte) (string, error) {
	b, err := c.aead.Open(nil, nil, data, nil)
	if err != nil {
		return "", errors.New("could not decrypt: has BLOBGATE_MASTER_KEY changed?")
	}
	return string(b), nil
}
