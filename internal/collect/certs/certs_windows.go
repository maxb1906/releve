//go:build windows

package certs

import (
	"context"
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/winutil"
)

var (
	modcrypt32                            = windows.NewLazySystemDLL("crypt32.dll")
	procCertGetCertificateContextProperty = modcrypt32.NewProc("CertGetCertificateContextProperty")
	modncrypt                             = windows.NewLazySystemDLL("ncrypt.dll")
	procNCryptGetProperty                 = modncrypt.NewProc("NCryptGetProperty")
	procNCryptFreeObject                  = modncrypt.NewProc("NCryptFreeObject")
)

const (
	certKeyProvInfoPropID  = 2
	certFriendlyNamePropID = 11
	ncryptAllowExportFlag  = 0x1
	ncryptAllowPlainExport = 0x2
)

func (Collector) Collect(ctx context.Context, opts *collect.Options) ([]collect.Entity, []collect.Warning) {
	var out []collect.Entity
	var warns []collect.Warning
	authRoot := authRootThumbprints()
	for _, loc := range []struct {
		name string
		flag uint32
		prov uintptr
	}{
		// LocalMachine : vue logique complète (registre, GPO, entreprise).
		{"LocalMachine", windows.CERT_SYSTEM_STORE_LOCAL_MACHINE, windows.CERT_STORE_PROV_SYSTEM_W},
		// CurrentUser : magasin physique de l'utilisateur seul (sans l'héritage LocalMachine).
		{"CurrentUser", windows.CERT_SYSTEM_STORE_CURRENT_USER, windows.CERT_STORE_PROV_SYSTEM_REGISTRY_W},
	} {
		for _, store := range Stores {
			if store == "AuthRoot" {
				continue
			}
			if ctx.Err() != nil {
				return out, warns
			}
			ents, err := readStore(loc.prov, loc.flag, loc.name, store, authRoot, opts.Elevated || loc.name == "CurrentUser")
			if err != nil {
				if err != windows.ERROR_FILE_NOT_FOUND {
					warns = append(warns, collect.Warning{Level: "warn", Message: fmt.Sprintf("%s\\%s : %v", loc.name, store, err)})
				}
				continue
			}
			out = append(out, ents...)
		}
	}
	return out, warns
}

func readStore(prov uintptr, location uint32, locName, store string, authRoot map[string]bool, probeKeys bool) ([]collect.Entity, error) {
	name, _ := windows.UTF16PtrFromString(store)
	flags := location | windows.CERT_STORE_READONLY_FLAG | windows.CERT_STORE_OPEN_EXISTING_FLAG
	h, err := windows.CertOpenStore(prov, 0, 0, flags, uintptr(unsafe.Pointer(name)))
	if err != nil {
		return nil, err
	}
	defer windows.CertCloseStore(h, 0)
	var out []collect.Entity
	var cur *windows.CertContext
	for {
		cur, err = windows.CertEnumCertificatesInStore(h, cur)
		if err != nil || cur == nil {
			break
		}
		der := make([]byte, cur.Length)
		copy(der, unsafe.Slice(cur.EncodedCert, cur.Length))
		ci := CertInfo{Location: locName, Store: store}
		ci.HasPrivateKey = hasProp(cur, certKeyProvInfoPropID)
		ci.FriendlyName = friendlyName(cur)
		if ci.HasPrivateKey && probeKeys {
			ci.Exportable = exportable(cur)
		}
		e, _ := Entity(der, ci)
		if strings.EqualFold(store, "Root") && authRoot[e.Attr("thumbprint")] && e.Attr("root_origin") == "added" {
			e.Attrs["root_origin"] = "root-program"
		}
		out = append(out, e)
	}
	return out, nil
}

func hasProp(c *windows.CertContext, id uint32) bool {
	var size uint32
	r, _, _ := procCertGetCertificateContextProperty.Call(uintptr(unsafe.Pointer(c)), uintptr(id), 0, uintptr(unsafe.Pointer(&size)))
	return r != 0
}

func friendlyName(c *windows.CertContext) string {
	var size uint32
	r, _, _ := procCertGetCertificateContextProperty.Call(uintptr(unsafe.Pointer(c)), certFriendlyNamePropID, 0, uintptr(unsafe.Pointer(&size)))
	if r == 0 || size < 2 || size > 4096 {
		return ""
	}
	buf := make([]uint16, size/2)
	r, _, _ = procCertGetCertificateContextProperty.Call(uintptr(unsafe.Pointer(c)), certFriendlyNamePropID, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r == 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}

// exportable interroge la politique d'export d'une clé CNG, sans interface utilisateur.
// Les clés CSP héritées renvoient "" (inconnu).
func exportable(c *windows.CertContext) string {
	var key windows.Handle
	var spec uint32
	var mustFree bool
	err := windows.CryptAcquireCertificatePrivateKey(c, windows.CRYPT_ACQUIRE_SILENT_FLAG|windows.CRYPT_ACQUIRE_ONLY_NCRYPT_KEY_FLAG, nil, &key, &spec, &mustFree)
	if err != nil {
		return ""
	}
	if mustFree {
		defer procNCryptFreeObject.Call(uintptr(key))
	}
	prop, _ := windows.UTF16PtrFromString("Export Policy")
	var policy, got uint32
	r, _, _ := procNCryptGetProperty.Call(uintptr(key), uintptr(unsafe.Pointer(prop)), uintptr(unsafe.Pointer(&policy)), 4, uintptr(unsafe.Pointer(&got)), 0x40 /* NCRYPT_SILENT_FLAG */)
	if r != 0 {
		return ""
	}
	if policy&(ncryptAllowExportFlag|ncryptAllowPlainExport) != 0 {
		return "true"
	}
	return "false"
}

// authRootThumbprints liste les racines du programme Microsoft déjà téléchargées (AuthRoot).
func authRootThumbprints() map[string]bool {
	out := map[string]bool{}
	k, err := winutil.Open(winutil.HKLM, `SOFTWARE\Microsoft\SystemCertificates\AuthRoot\Certificates`, 0)
	if err != nil {
		return out
	}
	defer k.Close()
	for _, t := range k.SubKeys() {
		out[strings.ToUpper(t)] = true
	}
	return out
}
