//go:build windows

package winutil

import (
	"encoding/hex"
	"strconv"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// Vues du registre.
const (
	View64 uint32 = registry.WOW64_64KEY
	View32 uint32 = registry.WOW64_32KEY
)

// Views liste les deux vues avec leur libellé d'architecture.
var Views = []struct {
	Flag uint32
	Arch string
}{{View64, "x64"}, {View32, "x86"}}

// readAccess est le seul niveau d'accès utilisé par Relevé : jamais d'écriture.
const readAccess = registry.QUERY_VALUE | registry.ENUMERATE_SUB_KEYS

// Key est une clé de registre ouverte en lecture seule.
type Key struct{ k registry.Key }

// Open ouvre une clé en lecture seule (view = 0, View64 ou View32).
func Open(root registry.Key, path string, view uint32) (*Key, error) {
	k, err := registry.OpenKey(root, path, readAccess|view)
	if err != nil {
		return nil, err
	}
	return &Key{k}, nil
}

// Close ferme la clé.
func (k *Key) Close() {
	if k != nil {
		k.k.Close()
	}
}

// Sub ouvre une sous-clé en lecture seule (même vue que le parent).
func (k *Key) Sub(path string) (*Key, error) {
	s, err := registry.OpenKey(k.k, path, readAccess)
	if err != nil {
		return nil, err
	}
	return &Key{s}, nil
}

// SubKeys liste les noms des sous-clés.
func (k *Key) SubKeys() []string {
	names, _ := k.k.ReadSubKeyNames(-1)
	return names
}

// ValueNames liste les noms de valeurs.
func (k *Key) ValueNames() []string {
	names, _ := k.k.ReadValueNames(-1)
	return names
}

// String lit une valeur quel que soit son type et la rend en texte.
// REG_EXPAND_SZ est rendu brut (non développé), sauf via Expanded.
func (k *Key) String(name string) string {
	s, _ := k.Get(name)
	return s
}

// Get lit une valeur et indique si elle existe.
func (k *Key) Get(name string) (string, bool) {
	_, typ, err := k.k.GetValue(name, nil)
	if err != nil {
		return "", false
	}
	switch typ {
	case registry.SZ, registry.EXPAND_SZ:
		s, _, err := k.k.GetStringValue(name)
		if err != nil {
			return "", false
		}
		return strings.TrimRight(s, "\x00"), true
	case registry.DWORD, registry.QWORD:
		n, _, err := k.k.GetIntegerValue(name)
		if err != nil {
			return "", false
		}
		return strconv.FormatUint(n, 10), true
	case registry.MULTI_SZ:
		v, _, err := k.k.GetStringsValue(name)
		if err != nil {
			return "", false
		}
		return strings.Join(v, "\n"), true
	default:
		b, _, err := k.k.GetBinaryValue(name)
		if err != nil {
			return "", false
		}
		return hex.EncodeToString(b), true
	}
}

// Int lit une valeur entière (ou chaîne numérique). ok=false si absente.
func (k *Key) Int(name string) (uint64, bool) {
	n, _, err := k.k.GetIntegerValue(name)
	if err == nil {
		return n, true
	}
	if s, ok := k.Get(name); ok {
		if v, err := strconv.ParseUint(strings.TrimSpace(s), 10, 64); err == nil {
			return v, true
		}
	}
	return 0, false
}

// Binary lit une valeur binaire.
func (k *Key) Binary(name string) []byte {
	b, _, err := k.k.GetBinaryValue(name)
	if err != nil {
		return nil
	}
	return b
}

// Expanded lit une valeur et développe les variables d'environnement.
func (k *Key) Expanded(name string) string {
	s, ok := k.Get(name)
	if !ok {
		return ""
	}
	if e, err := registry.ExpandString(s); err == nil {
		return e
	}
	return s
}

// Values lit toutes les valeurs de la clé.
func (k *Key) Values() map[string]string {
	out := map[string]string{}
	for _, n := range k.ValueNames() {
		if v, ok := k.Get(n); ok {
			out[n] = v
		}
	}
	return out
}

// ReadValue lit directement root\path\name (vue donnée).
func ReadValue(root registry.Key, path, name string, view uint32) (string, bool) {
	k, err := Open(root, path, view)
	if err != nil {
		return "", false
	}
	defer k.Close()
	return k.Get(name)
}

// Expand développe les variables d'environnement d'une chaîne.
func Expand(s string) string {
	if !strings.Contains(s, "%") {
		return s
	}
	if e, err := registry.ExpandString(s); err == nil {
		return e
	}
	return s
}

// Roots exposés aux collecteurs.
var (
	HKLM = registry.LOCAL_MACHINE
	HKCU = registry.CURRENT_USER
	HKU  = registry.USERS
	HKCR = registry.CLASSES_ROOT
)
