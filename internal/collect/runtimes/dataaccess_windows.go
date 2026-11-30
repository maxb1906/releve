//go:build windows

package runtimes

import (
	"context"
	"strings"

	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/winutil"
)

// Attributs de DSN jamais relevés (secrets).
var dsnSecret = map[string]bool{"pwd": true, "password": true, "passwd": true, "pass": true, "encryptedpassword": true, "secret": true}

func (DataAccess) Collect(ctx context.Context, _ *collect.Options) ([]collect.Entity, []collect.Warning) {
	a := &acc{}
	odbcDrivers(a)
	odbcDSN(a)
	if ctx.Err() == nil {
		oledbProviders(ctx, a)
	}
	return a.out, a.warns
}

// fixWow corrige un chemin System32 lu dans la vue 32 bits (redirigé vers SysWOW64).
func fixWow(p, arch string) string {
	p = winutil.Expand(p)
	if arch == "x86" {
		l := strings.ToLower(p)
		s32 := strings.ToLower(winutil.System32())
		if strings.HasPrefix(l, s32+`\`) {
			return winutil.SysWOW64() + p[len(s32):]
		}
	}
	return p
}

func odbcDrivers(a *acc) {
	for _, v := range winutil.Views {
		k, err := winutil.Open(winutil.HKLM, `SOFTWARE\ODBC\ODBCINST.INI\ODBC Drivers`, v.Flag)
		if err != nil {
			continue
		}
		for _, name := range k.ValueNames() {
			attrs := map[string]string{"status": k.String(name)}
			ver := ""
			if d, err := winutil.Open(winutil.HKLM, `SOFTWARE\ODBC\ODBCINST.INI\`+name, v.Flag); err == nil {
				drv := fixWow(d.String("Driver"), v.Arch)
				attrs["driver"] = drv
				attrs["setup"] = fixWow(d.String("Setup"), v.Arch)
				attrs["driver_odbc_ver"] = d.String("DriverODBCVer")
				if drv != "" {
					ver = winutil.FileVersion(drv)
					if !winutil.Exists(drv) {
						attrs["missing_file"] = "true"
					}
				}
				d.Close()
			}
			a.add("odbc-driver", name, ver, v.Arch, []string{v.Arch, name}, attrs)
		}
		k.Close()
	}
}

func odbcDSN(a *acc) {
	read := func(rootName string, scope string, view uint32, arch string) {
		root := winutil.HKLM
		if rootName == "HKCU" {
			root = winutil.HKCU
		}
		k, err := winutil.Open(root, `SOFTWARE\ODBC\ODBC.INI\ODBC Data Sources`, view)
		if err != nil {
			return
		}
		defer k.Close()
		for _, dsn := range k.ValueNames() {
			attrs := map[string]string{"driver_name": k.String(dsn), "scope": scope}
			if d, err := winutil.Open(root, `SOFTWARE\ODBC\ODBC.INI\`+dsn, view); err == nil {
				for name, val := range d.Values() {
					ln := strings.ToLower(name)
					if dsnSecret[ln] || strings.Contains(ln, "password") || strings.Contains(ln, "pwd") {
						attrs["has_secret"] = "true"
						continue
					}
					if len(val) > 300 {
						val = val[:300] + "…"
					}
					attrs["cfg_"+ln] = val
				}
				d.Close()
			}
			a.add("odbc-dsn", dsn, "", arch, []string{scope, arch, dsn}, attrs)
		}
	}
	read("HKLM", "system", winutil.View64, "x64")
	read("HKLM", "system", winutil.View32, "x86")
	read("HKCU", "user", 0, "")
}

func oledbProviders(ctx context.Context, a *acc) {
	for _, v := range winutil.Views {
		k, err := winutil.Open(winutil.HKLM, `SOFTWARE\Classes\CLSID`, v.Flag)
		if err != nil {
			continue
		}
		for _, clsid := range k.SubKeys() {
			if ctx.Err() != nil {
				k.Close()
				return
			}
			p, err := k.Sub(clsid + `\OLE DB Provider`)
			if err != nil {
				continue
			}
			desc := p.String("")
			p.Close()
			c, err := k.Sub(clsid)
			if err != nil {
				continue
			}
			progID := ""
			if pk, err := c.Sub("ProgID"); err == nil {
				progID = pk.String("")
				pk.Close()
			}
			name := c.String("")
			dll := ""
			if ik, err := c.Sub("InprocServer32"); err == nil {
				dll = fixWow(ik.String(""), v.Arch)
				ik.Close()
			}
			c.Close()
			if progID == "" {
				progID = name
			}
			ver := ""
			attrs := map[string]string{"clsid": clsid, "description": desc, "dll": dll}
			if dll != "" {
				ver = winutil.FileVersion(dll)
				if !winutil.Exists(dll) {
					attrs["missing_file"] = "true"
				}
			}
			label := desc
			if label == "" {
				label = progID
			}
			id := progID
			if id == "" {
				id = clsid
			}
			attrs["progid"] = progID
			a.add("oledb", label, ver, v.Arch, []string{v.Arch, id}, attrs)
		}
		k.Close()
	}
}
