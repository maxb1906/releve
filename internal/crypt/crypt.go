// Package crypt chiffre les exports sensibles (relevés contenant des clés de licence).
//
// Format : "RELEVE-ENC1" | sel (16 o) | nonce (12 o) | AES-256-GCM(données).
// La clé est dérivée de la phrase de passe par PBKDF2-HMAC-SHA256 (600 000 itérations).
// Le module de chiffrement de Scellé pourra le remplacer : l'interface est volontairement
// réduite à Seal/Open.
package crypt

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"errors"
)

// Magic préfixe tout fichier chiffré.
var Magic = []byte("RELEVE-ENC1")

const (
	saltLen    = 16
	nonceLen   = 12
	iterations = 600_000
)

// ErrBadPassword est renvoyée quand le déchiffrement échoue.
var ErrBadPassword = errors.New("phrase de passe incorrecte ou fichier altéré")

// IsEncrypted indique si les données commencent par l'en-tête de chiffrement.
func IsEncrypted(b []byte) bool { return bytes.HasPrefix(b, Magic) }

func deriveKey(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, iterations, 32)
}

// Seal chiffre plain avec la phrase de passe.
func Seal(plain []byte, password string) ([]byte, error) {
	if password == "" {
		return nil, errors.New("phrase de passe vide")
	}
	salt := make([]byte, saltLen)
	nonce := make([]byte, nonceLen)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	key, err := deriveKey(password, salt)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(Magic)+saltLen+nonceLen+len(plain)+gcm.Overhead())
	out = append(out, Magic...)
	out = append(out, salt...)
	out = append(out, nonce...)
	return gcm.Seal(out, nonce, plain, Magic), nil
}

// Open déchiffre des données produites par Seal.
func Open(data []byte, password string) ([]byte, error) {
	if !IsEncrypted(data) {
		return nil, errors.New("données non chiffrées")
	}
	data = data[len(Magic):]
	if len(data) < saltLen+nonceLen+16 {
		return nil, errors.New("fichier chiffré tronqué")
	}
	salt, nonce, ct := data[:saltLen], data[saltLen:saltLen+nonceLen], data[saltLen+nonceLen:]
	key, err := deriveKey(password, salt)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain, err := gcm.Open(nil, nonce, ct, Magic)
	if err != nil {
		return nil, ErrBadPassword
	}
	return plain, nil
}
