//go:build windows

package dlls

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/pefile"
	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/winutil"
)

func (Collector) Collect(ctx context.Context, opts *collect.Options) ([]collect.Entity, []collect.Warning) {
	var out []collect.Entity
	add := func(kind, name, ver, arch string, key []string, attrs map[string]string) {
		for k, v := range attrs {
			if v == "" {
				delete(attrs, k)
			}
		}
		out = append(out, collect.Entity{
			Key: snapshot.MakeKey(append([]string{snapshot.CatDLL, kind}, key...)...), Category: snapshot.CatDLL,
			Kind: kind, Name: name, Version: ver, Arch: arch, Attrs: attrs,
		})
	}
	list := append(append([]string{}, KeyDLLs...), opts.ExtraDLLs...)
	native := winutil.NativeArch()
	for _, d := range []struct{ dir, arch string }{{winutil.System32(), native}, {winutil.SysWOW64(), "x86"}} {
		for _, name := range list {
			if ctx.Err() != nil {
				return out, nil
			}
			p := filepath.Join(d.dir, name)
			if !winutil.Exists(p) {
				continue
			}
			attrs := map[string]string{"path": p}
			ver := ""
			if info, err := pefile.Open(p); err == nil {
				ver = info.Version
				attrs["company"] = info.Strings["CompanyName"]
				attrs["product_version"] = info.Strings["ProductVersion"]
				attrs["machine"] = info.Machine
			}
			if h, size, err := pefile.SHA256File(p, 256<<20); err == nil {
				attrs["sha256"] = h
				attrs["size"] = strconv.FormatInt(size, 10)
			}
			add("system", strings.ToLower(name), ver, d.arch, []string{d.arch, name}, attrs)
		}
	}
	const sm = `SYSTEM\CurrentControlSet\Control\Session Manager`
	if k, err := winutil.Open(winutil.HKLM, sm+`\KnownDLLs`, 0); err == nil {
		for n, v := range k.Values() {
			add("knowndll", strings.ToLower(v), "", "", []string{n}, map[string]string{"value_name": n})
		}
		k.Close()
	}
	if k, err := winutil.Open(winutil.HKLM, sm+`\AppCertDlls`, 0); err == nil {
		for n, v := range k.Values() {
			add("appcertdll", n, v, "", []string{n}, map[string]string{"path": v, "redirect": "true"})
		}
		k.Close()
	}
	for _, v := range winutil.Views {
		k, err := winutil.Open(winutil.HKLM, `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Windows`, v.Flag)
		if err != nil {
			continue
		}
		dlls := strings.TrimSpace(k.String("AppInit_DLLs"))
		load := k.String("LoadAppInit_DLLs")
		signed := k.String("RequireSignedAppInit_DLLs")
		k.Close()
		val := dlls
		if val == "" {
			val = "(vide)"
		}
		attrs := map[string]string{"load": load, "require_signed": signed}
		if dlls != "" && load == "1" {
			attrs["redirect"] = "true"
		}
		add("appinit", "AppInit_DLLs ("+v.Arch+")", val, v.Arch, []string{v.Arch}, attrs)
	}
	return out, nil
}
