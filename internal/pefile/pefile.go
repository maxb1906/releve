// Package pefile lit, en pur Go et sur toute plateforme, ce dont Relevé a besoin
// d'un exécutable Windows : architecture, imports (y compris delay-load),
// ressource VS_VERSIONINFO, manifeste SxS et présence d'une signature Authenticode.
package pefile

import (
	"bytes"
	"crypto/sha256"
	"debug/pe"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf16"
)

// Info résume un fichier PE.
type Info struct {
	Machine      string            `json:"machine"` // x86, x64, arm64, arm, ...
	Is64         bool              `json:"is64"`
	IsDLL        bool              `json:"is_dll"`
	Subsystem    string            `json:"subsystem,omitempty"`
	IsDotNet     bool              `json:"is_dotnet,omitempty"`
	Imports      []string          `json:"imports,omitempty"`
	DelayImports []string          `json:"delay_imports,omitempty"`
	Version      string            `json:"version,omitempty"` // FileVersion numérique
	ProductVer   string            `json:"product_version,omitempty"`
	Strings      map[string]string `json:"strings,omitempty"` // CompanyName, ProductName, ...
	Manifest     string            `json:"manifest,omitempty"`
	HasSignature bool              `json:"has_signature,omitempty"`
}

const (
	dirImport      = 1
	dirResource    = 2
	dirSecurity    = 4
	dirDelayImport = 13
	dirCLR         = 14

	rtVersion  = 16
	rtManifest = 24
)

// MachineName traduit un type de machine PE.
func MachineName(m uint16) string {
	switch m {
	case pe.IMAGE_FILE_MACHINE_I386:
		return "x86"
	case pe.IMAGE_FILE_MACHINE_AMD64:
		return "x64"
	case pe.IMAGE_FILE_MACHINE_ARM64:
		return "arm64"
	case pe.IMAGE_FILE_MACHINE_ARMNT, pe.IMAGE_FILE_MACHINE_ARM:
		return "arm"
	case 0xA641:
		return "arm64ec"
	}
	return fmt.Sprintf("0x%04x", m)
}

// Open analyse le fichier au chemin donné.
func Open(path string) (*Info, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Parse(f)
}

// Parse analyse un PE depuis un ReaderAt.
func Parse(r io.ReaderAt) (*Info, error) {
	f, err := pe.NewFile(r)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info := &Info{Machine: MachineName(f.Machine), IsDLL: f.Characteristics&pe.IMAGE_FILE_DLL != 0}

	var dirs []pe.DataDirectory
	var subsystem uint16
	var imageBase uint64
	switch oh := f.OptionalHeader.(type) {
	case *pe.OptionalHeader32:
		dirs = oh.DataDirectory[:oh.NumberOfRvaAndSizes]
		subsystem = oh.Subsystem
		imageBase = uint64(oh.ImageBase)
	case *pe.OptionalHeader64:
		dirs = oh.DataDirectory[:oh.NumberOfRvaAndSizes]
		subsystem = oh.Subsystem
		imageBase = oh.ImageBase
		info.Is64 = true
	default:
		return nil, errors.New("en-tête optionnel absent")
	}
	info.Subsystem = subsystemName(subsystem)

	img := &image{f: f, r: r}
	if len(dirs) > dirImport && dirs[dirImport].VirtualAddress != 0 {
		info.Imports = dedupe(img.imports(dirs[dirImport]))
	}
	if len(dirs) > dirDelayImport && dirs[dirDelayImport].VirtualAddress != 0 {
		info.DelayImports = dedupe(img.delayImports(dirs[dirDelayImport], imageBase, info.Is64))
	}
	if len(dirs) > dirCLR && dirs[dirCLR].VirtualAddress != 0 {
		info.IsDotNet = true
	}
	if len(dirs) > dirSecurity && dirs[dirSecurity].VirtualAddress != 0 && dirs[dirSecurity].Size > 8 {
		info.HasSignature = true
	}
	if len(dirs) > dirResource && dirs[dirResource].VirtualAddress != 0 {
		res := img.resources(dirs[dirResource])
		if v, ok := res[rtVersion]; ok {
			info.Version, info.ProductVer, info.Strings = parseVersionInfo(v)
		}
		if m, ok := res[rtManifest]; ok {
			info.Manifest = string(bytes.TrimPrefix(m, []byte("\xef\xbb\xbf")))
		}
	}
	return info, nil
}

func subsystemName(s uint16) string {
	switch s {
	case pe.IMAGE_SUBSYSTEM_WINDOWS_GUI:
		return "gui"
	case pe.IMAGE_SUBSYSTEM_WINDOWS_CUI:
		return "console"
	case pe.IMAGE_SUBSYSTEM_NATIVE:
		return "native"
	case pe.IMAGE_SUBSYSTEM_EFI_APPLICATION, pe.IMAGE_SUBSYSTEM_EFI_BOOT_SERVICE_DRIVER, pe.IMAGE_SUBSYSTEM_EFI_RUNTIME_DRIVER:
		return "efi"
	}
	return ""
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		k := strings.ToLower(s)
		if s == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, s)
	}
	return out
}

type image struct {
	f *pe.File
	r io.ReaderAt
}

// rvaRead lit n octets à l'adresse virtuelle rva.
func (im *image) rvaRead(rva uint32, n uint32) ([]byte, error) {
	for _, s := range im.f.Sections {
		size := s.VirtualSize
		if size == 0 {
			size = s.Size
		}
		if rva >= s.VirtualAddress && rva < s.VirtualAddress+size {
			off := rva - s.VirtualAddress
			if off >= s.Size {
				return nil, errors.New("rva hors des données de section")
			}
			if off+n > s.Size {
				n = s.Size - off
			}
			buf := make([]byte, n)
			_, err := s.ReadAt(buf, int64(off))
			if err != nil && err != io.EOF {
				return nil, err
			}
			return buf, nil
		}
	}
	return nil, fmt.Errorf("rva 0x%x hors sections", rva)
}

func (im *image) cstring(rva uint32) string {
	b, err := im.rvaRead(rva, 260)
	if err != nil {
		return ""
	}
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}

// imports lit IMAGE_IMPORT_DESCRIPTOR (20 octets par entrée, nom à l'offset 12).
// debug/pe.ImportedLibraries n'est pas implémenté pour PE.
func (im *image) imports(d pe.DataDirectory) []string {
	var out []string
	for i := uint32(0); i < 2048; i++ {
		b, err := im.rvaRead(d.VirtualAddress+i*20, 20)
		if err != nil || len(b) < 20 {
			break
		}
		nameRVA := binary.LittleEndian.Uint32(b[12:])
		if nameRVA == 0 {
			break
		}
		if n := im.cstring(nameRVA); n != "" {
			out = append(out, n)
		}
	}
	return out
}

// delayImports lit IMAGE_DELAYLOAD_DESCRIPTOR (32 octets par entrée).
func (im *image) delayImports(d pe.DataDirectory, imageBase uint64, is64 bool) []string {
	var out []string
	for i := uint32(0); i < 512; i++ {
		b, err := im.rvaRead(d.VirtualAddress+i*32, 32)
		if err != nil || len(b) < 32 {
			break
		}
		attrs := binary.LittleEndian.Uint32(b[0:])
		nameRVA := binary.LittleEndian.Uint32(b[4:])
		if nameRVA == 0 {
			break
		}
		// Anciens binaires (attrs bit 0 à 0) : adresses virtuelles absolues.
		if attrs&1 == 0 && !is64 && uint64(nameRVA) > imageBase {
			nameRVA = uint32(uint64(nameRVA) - imageBase)
		}
		if n := im.cstring(nameRVA); n != "" {
			out = append(out, n)
		}
	}
	return out
}

// resources renvoie, par type, les données de la première ressource rencontrée
// (premier nom, première langue).
func (im *image) resources(d pe.DataDirectory) map[uint32][]byte {
	out := map[uint32][]byte{}
	base := d.VirtualAddress
	readDir := func(off uint32) (entries [][2]uint32) {
		h, err := im.rvaRead(base+off, 16)
		if err != nil || len(h) < 16 {
			return nil
		}
		n := uint32(binary.LittleEndian.Uint16(h[12:])) + uint32(binary.LittleEndian.Uint16(h[14:]))
		if n > 4096 {
			n = 4096
		}
		b, err := im.rvaRead(base+off+16, n*8)
		if err != nil {
			return nil
		}
		for i := uint32(0); i+8 <= uint32(len(b)); i += 8 {
			entries = append(entries, [2]uint32{binary.LittleEndian.Uint32(b[i:]), binary.LittleEndian.Uint32(b[i+4:])})
		}
		return entries
	}
	const isDir = 0x80000000
	for _, typ := range readDir(0) {
		id := typ[0]
		if id&isDir != 0 || (id != rtVersion && id != rtManifest) || typ[1]&isDir == 0 {
			continue
		}
		names := readDir(typ[1] &^ isDir)
		if len(names) == 0 || names[0][1]&isDir == 0 {
			continue
		}
		langs := readDir(names[0][1] &^ isDir)
		if len(langs) == 0 || langs[0][1]&isDir != 0 {
			continue
		}
		de, err := im.rvaRead(base+langs[0][1], 16)
		if err != nil || len(de) < 16 {
			continue
		}
		dataRVA := binary.LittleEndian.Uint32(de[0:])
		size := binary.LittleEndian.Uint32(de[4:])
		if size == 0 || size > 4<<20 {
			continue
		}
		if data, err := im.rvaRead(dataRVA, size); err == nil {
			out[id] = data
		}
	}
	return out
}

// parseVersionInfo décode VS_VERSIONINFO : version fichier numérique,
// version produit et table de chaînes (première langue).
func parseVersionInfo(b []byte) (fileVer, prodVer string, strs map[string]string) {
	// En-tête : wLength, wValueLength, wType, szKey "VS_VERSION_INFO", padding, VS_FIXEDFILEINFO.
	if len(b) < 6 {
		return
	}
	key, next := readUTF16Z(b, 6)
	if key != "VS_VERSION_INFO" {
		return
	}
	valLen := int(binary.LittleEndian.Uint16(b[2:]))
	off := align4(next)
	if valLen >= 52 && off+52 <= len(b) && binary.LittleEndian.Uint32(b[off:]) == 0xFEEF04BD {
		ms := binary.LittleEndian.Uint32(b[off+8:])
		ls := binary.LittleEndian.Uint32(b[off+12:])
		pms := binary.LittleEndian.Uint32(b[off+16:])
		pls := binary.LittleEndian.Uint32(b[off+20:])
		fileVer = fmt.Sprintf("%d.%d.%d.%d", ms>>16, ms&0xffff, ls>>16, ls&0xffff)
		prodVer = fmt.Sprintf("%d.%d.%d.%d", pms>>16, pms&0xffff, pls>>16, pls&0xffff)
	}
	off = align4(off + valLen)
	total := int(binary.LittleEndian.Uint16(b[0:]))
	if total > len(b) {
		total = len(b)
	}
	strs = map[string]string{}
	// Enfants : StringFileInfo / VarFileInfo.
	for off+6 <= total {
		l := int(binary.LittleEndian.Uint16(b[off:]))
		if l == 0 {
			break
		}
		end := off + l
		if end > total {
			end = total
		}
		k, n := readUTF16Z(b[:end], off+6)
		if k == "StringFileInfo" {
			parseStringFileInfo(b[:end], align4(n), strs)
		}
		off = align4(end)
	}
	if len(strs) == 0 {
		strs = nil
	}
	return
}

func parseStringFileInfo(b []byte, off int, strs map[string]string) {
	// StringTable (une par langue) : on prend la première.
	if off+6 > len(b) {
		return
	}
	l := int(binary.LittleEndian.Uint16(b[off:]))
	end := off + l
	if end > len(b) || l == 0 {
		end = len(b)
	}
	_, n := readUTF16Z(b[:end], off+6)
	p := align4(n)
	for p+6 <= end {
		sl := int(binary.LittleEndian.Uint16(b[p:]))
		vl := int(binary.LittleEndian.Uint16(b[p+2:])) // en caractères UTF-16
		if sl == 0 {
			break
		}
		send := p + sl
		if send > end {
			send = end
		}
		k, kn := readUTF16Z(b[:send], p+6)
		vstart := align4(kn)
		if vl > 0 && vstart < send {
			v, _ := readUTF16Z(b[:send], vstart)
			if k != "" && strings.TrimSpace(v) != "" {
				strs[k] = strings.TrimSpace(v)
			}
		}
		p = align4(send)
	}
}

func align4(n int) int { return (n + 3) &^ 3 }

// readUTF16Z lit une chaîne UTF-16LE terminée par 0 et renvoie l'offset suivant le 0.
func readUTF16Z(b []byte, off int) (string, int) {
	var u []uint16
	for off+1 < len(b) {
		c := binary.LittleEndian.Uint16(b[off:])
		off += 2
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return string(utf16.Decode(u)), off
}

// SHA256File calcule l'empreinte SHA-256 d'un fichier (limite en octets, 0 = sans limite).
func SHA256File(path string, limit int64) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", 0, err
	}
	if limit > 0 && st.Size() > limit {
		return "", st.Size(), fmt.Errorf("fichier trop volumineux (%d o)", st.Size())
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", st.Size(), err
	}
	return hex.EncodeToString(h.Sum(nil)), st.Size(), nil
}
