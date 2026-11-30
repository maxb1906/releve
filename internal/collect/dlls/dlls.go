// Package dlls relève les DLL clés de System32/SysWOW64 (version, hash),
// les KnownDLLs et les redirections AppCertDlls / AppInit_DLLs.
package dlls

import (
	"time"

	"github.com/maxb1906/releve/internal/collect"
)

// Collector relève les DLL clés.
type Collector struct{}

func (Collector) Name() string                  { return "dlls" }
func (Collector) NeedsAdmin() bool              { return false }
func (Collector) DefaultTimeout() time.Duration { return 60 * time.Second }

// Collectors exposés.
func Collectors() []collect.Collector { return []collect.Collector{Collector{}} }

// KeyDLLs sont les DLL dont la version explique le plus souvent un écart entre deux postes.
var KeyDLLs = []string{
	// CRT / Visual C++
	"vcruntime140.dll", "vcruntime140_1.dll", "msvcp140.dll", "msvcp140_1.dll", "msvcp140_2.dll", "concrt140.dll", "vcomp140.dll",
	"mfc140.dll", "mfc140u.dll", "ucrtbase.dll", "msvcr120.dll", "msvcp120.dll", "mfc120u.dll", "msvcr110.dll", "msvcp110.dll",
	"msvcr100.dll", "msvcp100.dll", "mfc100u.dll", "msvcr90.dll", "msvcr80.dll", "msvcrt.dll", "msvbvm60.dll", "vb6fr.dll",
	// Contrôles et COM historiques
	"comctl32.dll", "mscomctl.ocx", "comdlg32.ocx", "mscomct2.ocx", "msflxgrd.ocx", "richtx32.ocx", "tabctl32.ocx",
	"msstdfmt.dll", "msdatgrd.ocx", "scrrun.dll", "vbscript.dll", "jscript.dll", "oleaut32.dll", "ole32.dll", "olepro32.dll",
	// Accès aux données
	"odbc32.dll", "odbccp32.dll", "oledb32.dll", "msdasql.dll", "sqlsrv32.dll", "sqlncli11.dll", "msoledbsql.dll", "msoledbsql19.dll",
	"msodbcsql17.dll", "msodbcsql18.dll", "msjet40.dll", "msxml3.dll", "msxml6.dll", "msxml4.dll",
	// Réseau, crypto, web
	"wininet.dll", "winhttp.dll", "crypt32.dll", "schannel.dll", "ncrypt.dll", "bcrypt.dll", "secur32.dll", "mshtml.dll", "ieframe.dll", "urlmon.dll",
	// Graphique, impression
	"gdiplus.dll", "d3d9.dll", "d3dx9_43.dll", "d3dcompiler_47.dll", "opengl32.dll", "xinput1_3.dll", "winspool.drv",
	// .NET
	"mscoree.dll",
}
