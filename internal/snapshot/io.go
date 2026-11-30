package snapshot

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/klauspost/compress/zstd"

	"github.com/maxb1906/releve/internal/crypt"
)

// Extension est l'extension des fichiers de relevé.
const Extension = ".releve"

var zstdMagic = []byte{0x28, 0xB5, 0x2F, 0xFD}

// ErrPasswordRequired signale un relevé chiffré ouvert sans phrase de passe.
var ErrPasswordRequired = errors.New("relevé chiffré : phrase de passe requise")

// ErrKeysNeedEncryption signale une tentative d'écrire des clés complètes en clair.
var ErrKeysNeedEncryption = errors.New("le relevé contient des clés de licence complètes : une phrase de passe est obligatoire")

// Marshal sérialise en JSON indenté (après normalisation).
func Marshal(s *Snapshot) ([]byte, error) {
	s.Normalize()
	return json.MarshalIndent(s, "", "  ")
}

// Encode produit le contenu d'un fichier .releve : JSON compressé zstd,
// puis chiffré si password n'est pas vide.
func Encode(s *Snapshot, password string) ([]byte, error) {
	if s.ContainsKeys && password == "" {
		return nil, ErrKeysNeedEncryption
	}
	raw, err := Marshal(s)
	if err != nil {
		return nil, err
	}
	enc, err := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedBetterCompression))
	if err != nil {
		return nil, err
	}
	comp := enc.EncodeAll(raw, nil)
	_ = enc.Close()
	if password == "" {
		return comp, nil
	}
	return crypt.Seal(comp, password)
}

// Decode lit un relevé : JSON brut, JSON zstd, ou fichier chiffré.
func Decode(data []byte, password string) (*Snapshot, error) {
	if crypt.IsEncrypted(data) {
		if password == "" {
			return nil, ErrPasswordRequired
		}
		plain, err := crypt.Open(data, password)
		if err != nil {
			return nil, err
		}
		data = plain
	}
	if bytes.HasPrefix(data, zstdMagic) {
		dec, err := zstd.NewReader(nil, zstd.WithDecoderMaxMemory(1<<30))
		if err != nil {
			return nil, err
		}
		defer dec.Close()
		out, err := dec.DecodeAll(data, nil)
		if err != nil {
			return nil, fmt.Errorf("décompression : %w", err)
		}
		data = out
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	var s Snapshot
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("relevé illisible : %w", err)
	}
	if s.Tool != "" && s.Tool != "releve" {
		return nil, fmt.Errorf("fichier produit par %q, pas par Relevé", s.Tool)
	}
	if s.Schema > SchemaVersion {
		return nil, fmt.Errorf("schéma %d plus récent que celui supporté (%d) : mettez Relevé à jour", s.Schema, SchemaVersion)
	}
	if s.Schema == 0 {
		return nil, errors.New("fichier sans version de schéma : ce n'est pas un relevé")
	}
	return &s, nil
}

// IsEncryptedFile indique si un fichier est un relevé chiffré.
func IsEncryptedFile(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	b := make([]byte, len(crypt.Magic))
	if _, err := io.ReadFull(f, b); err != nil {
		return false
	}
	return crypt.IsEncrypted(b)
}

// ReadFile lit un fichier .releve.
func ReadFile(path, password string) (*Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Decode(data, password)
}

// WriteFile écrit un fichier .releve (création ou remplacement atomique).
func WriteFile(path string, s *Snapshot, password string) error {
	data, err := Encode(s, password)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
