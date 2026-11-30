//go:build windows

package software

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/maxb1906/releve/internal/collect"
	"github.com/maxb1906/releve/internal/pefile"
	"github.com/maxb1906/releve/internal/snapshot"
	"github.com/maxb1906/releve/internal/winutil"
)

const (
	portableMaxFiles = 800
	portableMaxHash  = 512 << 20
)

var portableSkipDirs = map[string]bool{
	"packages": true, "temp": true, "microsoft": true, "google": true, "mozilla": true, "node_modules": true,
	"$recycle.bin": true, "system volume information": true, "windowsapps": true, ".git": true, "cache": true,
	"crashdumps": true, "d3dscache": true, "programs": false,
}

func (Portable) Collect(ctx context.Context, opts *collect.Options) ([]collect.Entity, []collect.Warning) {
	type root struct {
		path  string
		depth int
	}
	prof := os.Getenv("USERPROFILE")
	roots := []root{
		{filepath.Join(prof, "Desktop"), 3},
		{filepath.Join(os.Getenv("PUBLIC"), "Desktop"), 2},
		{filepath.Join(prof, "Downloads"), 2},
		{os.Getenv("LOCALAPPDATA"), 3},
		{`C:\Tools`, 4},
	}
	for d, t := range winutil.Drives() {
		if t == "removable" {
			roots = append(roots, root{d, 2})
		}
	}
	for _, p := range opts.PortablePaths {
		roots = append(roots, root{p, 5})
	}
	excl := make([]string, 0, len(opts.PortableExclude))
	for _, e := range opts.PortableExclude {
		excl = append(excl, winutil.NormPath(e))
	}
	var out []collect.Entity
	var warns []collect.Warning
	seen := map[string]bool{}
	count := 0
	for _, r := range roots {
		if r.path == "" {
			continue
		}
		base := strings.Count(filepath.Clean(r.path), `\`)
		_ = filepath.WalkDir(r.path, func(p string, d fs.DirEntry, err error) error {
			if ctx.Err() != nil {
				return fs.SkipAll
			}
			if err != nil {
				return nil
			}
			np := winutil.NormPath(p)
			for _, e := range excl {
				if strings.HasPrefix(np, e) {
					if d.IsDir() {
						return fs.SkipDir
					}
					return nil
				}
			}
			if d.IsDir() {
				if p != r.path && (portableSkipDirs[strings.ToLower(d.Name())] || strings.Count(filepath.Clean(p), `\`)-base >= r.depth) {
					return fs.SkipDir
				}
				return nil
			}
			if !strings.EqualFold(filepath.Ext(p), ".exe") || seen[np] {
				return nil
			}
			if d.Type()&fs.ModeSymlink != 0 {
				return nil
			}
			seen[np] = true
			count++
			if count > portableMaxFiles {
				return fs.SkipAll
			}
			out = append(out, portableEntity(p, prof))
			return nil
		})
	}
	if count > portableMaxFiles {
		warns = append(warns, collect.Warning{Level: "warn", Message: "scan des portables tronqué à 800 exécutables : affinez avec --portable-exclude"})
	}
	return out, warns
}

func portableEntity(p, profile string) collect.Entity {
	attrs := map[string]string{"path": p}
	name := filepath.Base(p)
	ver, pub, arch := "", "", ""
	if info, err := pefile.Open(p); err == nil {
		ver = info.Version
		if v := info.Strings["ProductVersion"]; v != "" {
			attrs["product_version"] = v
		}
		if v := info.Strings["ProductName"]; v != "" {
			attrs["product_name"] = v
		}
		if v := info.Strings["FileDescription"]; v != "" {
			attrs["description"] = v
		}
		pub = info.Strings["CompanyName"]
		arch = info.Machine
	}
	if h, size, err := pefile.SHA256File(p, portableMaxHash); err == nil {
		attrs["sha256"] = h
		attrs["size"] = itoa64(size)
	}
	attrs["signature"] = winutil.VerifySignature(p)
	if s, err := pefile.Signer(p); err == nil {
		attrs["signer"] = s
	}
	rel := winutil.NormPath(p)
	if profile != "" {
		rel = strings.Replace(rel, winutil.NormPath(profile), "%userprofile%", 1)
	}
	return collect.Entity{
		Key:      snapshot.MakeKey(snapshot.CatSoftware, "portable", rel),
		Category: snapshot.CatSoftware, Kind: "portable", Name: name, Version: ver, Publisher: pub, Arch: arch, Attrs: attrs,
	}
}

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [24]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
