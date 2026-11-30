//go:build windows

package winutil

import (
	"os"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/maxb1906/releve/internal/pefile"
)

// IsElevated indique si le processus tourne avec un jeton administrateur.
func IsElevated() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

// NativeArch renvoie l'architecture native de la machine (x64, arm64, x86).
func NativeArch() string {
	var proc, native uint16
	if err := windows.IsWow64Process2(windows.CurrentProcess(), &proc, &native); err == nil && native != 0 {
		return pefile.MachineName(native)
	}
	switch strings.ToUpper(os.Getenv("PROCESSOR_ARCHITECTURE")) {
	case "ARM64":
		return "arm64"
	case "AMD64":
		return "x64"
	}
	return "x86"
}

// SystemRoot renvoie le dossier Windows.
func SystemRoot() string {
	if d, err := windows.GetWindowsDirectory(); err == nil && d != "" {
		return d
	}
	if s := os.Getenv("SystemRoot"); s != "" {
		return s
	}
	return `C:\Windows`
}

// System32 renvoie le vrai dossier System32 (processus 64 bits : pas de redirection).
func System32() string { return SystemRoot() + `\System32` }

// SysWOW64 renvoie le dossier des binaires 32 bits sur un OS 64 bits.
func SysWOW64() string { return SystemRoot() + `\SysWOW64` }

// ProgramFiles renvoie les dossiers Program Files (64 bits puis x86).
func ProgramFiles() []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range []string{"ProgramW6432", "ProgramFiles", "ProgramFiles(x86)"} {
		p := os.Getenv(v)
		if p != "" && !seen[strings.ToLower(p)] {
			seen[strings.ToLower(p)] = true
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		out = []string{`C:\Program Files`, `C:\Program Files (x86)`}
	}
	return out
}

// ComputerDomain renvoie le domaine DNS (vide si groupe de travail).
func ComputerDomain() string {
	var n uint32 = 256
	buf := make([]uint16, n)
	if err := windows.GetComputerNameEx(windows.ComputerNameDnsDomain, &buf[0], &n); err == nil {
		return windows.UTF16ToString(buf[:n])
	}
	return ""
}

var (
	modkernel32                  = windows.NewLazySystemDLL("kernel32.dll")
	procGetSystemFirmwareTable   = modkernel32.NewProc("GetSystemFirmwareTable")
	procGetSystemDEPPolicy       = modkernel32.NewProc("GetSystemDEPPolicy")
	procGetUserDefaultLocaleName = modkernel32.NewProc("GetUserDefaultLocaleName")
)

// FirmwareTable lit une table firmware (ex. provider 'ACPI', id 'MSDM'). Lecture seule.
func FirmwareTable(provider, id string) ([]byte, error) {
	sig := func(s string) uintptr {
		b := []byte(s)
		return uintptr(uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3]))
	}
	// L'identifiant de table ACPI est en petit-boutiste (ordre des caractères inversé).
	tid := func(s string) uintptr {
		b := []byte(s)
		return uintptr(uint32(b[3])<<24 | uint32(b[2])<<16 | uint32(b[1])<<8 | uint32(b[0]))
	}
	if err := procGetSystemFirmwareTable.Find(); err != nil {
		return nil, err
	}
	n, _, e := procGetSystemFirmwareTable.Call(sig(provider), tid(id), 0, 0)
	if n == 0 {
		return nil, e
	}
	buf := make([]byte, n)
	r, _, e := procGetSystemFirmwareTable.Call(sig(provider), tid(id), uintptr(unsafe.Pointer(&buf[0])), n)
	if r == 0 {
		return nil, e
	}
	return buf[:r], nil
}

// DEPPolicy renvoie la politique DEP système : AlwaysOff, AlwaysOn, OptIn, OptOut.
func DEPPolicy() string {
	if err := procGetSystemDEPPolicy.Find(); err != nil {
		return ""
	}
	r, _, _ := procGetSystemDEPPolicy.Call()
	switch r {
	case 0:
		return "AlwaysOff"
	case 1:
		return "AlwaysOn"
	case 2:
		return "OptIn"
	case 3:
		return "OptOut"
	}
	return ""
}

// UserLocaleName renvoie la locale utilisateur effective (ex. fr-FR).
func UserLocaleName() string {
	buf := make([]uint16, 85)
	if err := procGetUserDefaultLocaleName.Find(); err != nil {
		return ""
	}
	r, _, _ := procGetUserDefaultLocaleName.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if r == 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}

// ACP renvoie la page de code ANSI active.
func ACP() uint32 { return windows.GetACP() }

// VerifySignature vérifie la signature Authenticode d'un fichier, sans réseau
// (pas de révocation, cache d'URL uniquement). Renvoie : valid, unsigned, untrusted, expired, invalid.
func VerifySignature(path string) string {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return "invalid"
	}
	fi := windows.WinTrustFileInfo{FilePath: p}
	fi.Size = uint32(unsafe.Sizeof(fi))
	data := windows.WinTrustData{
		UIChoice:                        windows.WTD_UI_NONE,
		RevocationChecks:                windows.WTD_REVOKE_NONE,
		UnionChoice:                     windows.WTD_CHOICE_FILE,
		FileOrCatalogOrBlobOrSgnrOrCert: unsafe.Pointer(&fi),
		StateAction:                     windows.WTD_STATEACTION_VERIFY,
		ProvFlags:                       windows.WTD_CACHE_ONLY_URL_RETRIEVAL | windows.WTD_REVOCATION_CHECK_NONE,
	}
	data.Size = uint32(unsafe.Sizeof(data))
	err = windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, &data)
	data.StateAction = windows.WTD_STATEACTION_CLOSE
	_ = windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, &data)
	if err == nil {
		return "valid"
	}
	switch err {
	case windows.Errno(windows.TRUST_E_NOSIGNATURE), windows.Errno(windows.TRUST_E_SUBJECT_FORM_UNKNOWN), windows.Errno(windows.TRUST_E_PROVIDER_UNKNOWN):
		return "unsigned"
	case windows.Errno(windows.CERT_E_EXPIRED):
		return "expired"
	case windows.Errno(windows.CERT_E_UNTRUSTEDROOT), windows.Errno(windows.CERT_E_CHAINING), windows.Errno(windows.TRUST_E_EXPLICIT_DISTRUST), windows.Errno(windows.TRUST_E_SUBJECT_NOT_TRUSTED):
		return "untrusted"
	}
	return "invalid"
}

// Drives liste les lecteurs logiques avec leur type (fixed, removable, network, cdrom, ram).
func Drives() map[string]string {
	out := map[string]string{}
	buf := make([]uint16, 512)
	n, err := windows.GetLogicalDriveStrings(uint32(len(buf)), &buf[0])
	if err != nil {
		return out
	}
	start := 0
	for i := 0; i < int(n); i++ {
		if buf[i] == 0 {
			if i > start {
				root := windows.UTF16ToString(buf[start:i])
				p, _ := windows.UTF16PtrFromString(root)
				t := "unknown"
				switch windows.GetDriveType(p) {
				case windows.DRIVE_REMOVABLE:
					t = "removable"
				case windows.DRIVE_FIXED:
					t = "fixed"
				case windows.DRIVE_REMOTE:
					t = "network"
				case windows.DRIVE_CDROM:
					t = "cdrom"
				case windows.DRIVE_RAMDISK:
					t = "ram"
				}
				out[root] = t
			}
			start = i + 1
		}
	}
	return out
}
