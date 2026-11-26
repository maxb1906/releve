// Package guard vérifie statiquement les garanties de Relevé :
// lecture seule absolue (registre, WMI, services, magasins de certificats, fichiers
// système) et aucun accès réseau à l'exécution. Le test inspecte le code source
// (y compris les fichiers Windows, inaccessibles à l'exécution sous Linux).
package guard

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func root(t *testing.T) string {
	wd, _ := os.Getwd()
	return filepath.Join(wd, "..", "..")
}

// sources renvoie les fichiers Go livrés dans le binaire (hors tests, outils de build et frontend).
func sources(t *testing.T) []string {
	var out []string
	r := root(t)
	_ = filepath.WalkDir(r, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(r, p)
		if d.IsDir() && (rel == "tools" || rel == "frontend" || rel == "build" || strings.HasPrefix(rel, ".")) && rel != "." {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
			out = append(out, p)
		}
		return nil
	})
	if len(out) < 30 {
		t.Fatalf("trop peu de sources trouvées (%d)", len(out))
	}
	return out
}

// Appels interdits partout (sélecteurs x.Nom ou identifiants).
var forbiddenCalls = []string{
	// registre en écriture
	"CreateKey", "SetStringValue", "SetExpandStringValue", "SetDWordValue", "SetQWordValue", "SetBinaryValue",
	"SetStringsValue", "DeleteKey", "DeleteValue", "RegSetValueEx", "RegCreateKeyEx", "RegDeleteKey", "RegDeleteValue",
	// services
	"StartService", "ControlService", "ChangeServiceConfig", "ChangeServiceConfig2", "DeleteService", "CreateService",
	// certificats
	"CertAddCertificateContextToStore", "CertAddEncodedCertificateToStore", "CertDeleteCertificateFromStore", "PFXImportCertStore",
	// processus externes (pas de java -version, wmic, etc.)
	"StartProcess", "CreateProcess",
}

// Constantes d'accès en écriture interdites.
var forbiddenIdents = []string{
	"KEY_WRITE", "KEY_SET_VALUE", "KEY_CREATE_SUB_KEY", "KEY_ALL_ACCESS", "SET_VALUE", "CREATE_SUB_KEY", "ALL_ACCESS", "WRITE",
	"SC_MANAGER_ALL_ACCESS", "SERVICE_ALL_ACCESS", "SERVICE_CHANGE_CONFIG", "SERVICE_START", "SERVICE_STOP",
}

// Méthodes COM/WMI interdites (passées en chaîne à oleutil).
var forbiddenStrings = []string{"ExecMethod", "ExecMethod_", "Put_", "SpawnInstance_", "Delete_", "Win32_Product", "Win32_Process"}

// Imports réseau interdits.
var forbiddenImports = []string{"net", "net/http", "net/rpc", "net/smtp", "crypto/tls", "os/exec", "golang.org/x/net"}

func TestReadOnlyAndOffline(t *testing.T) {
	fset := token.NewFileSet()
	for _, p := range sources(t) {
		f, err := parser.ParseFile(fset, p, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		rel, _ := filepath.Rel(root(t), p)
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			for _, bad := range forbiddenImports {
				if path == bad || strings.HasPrefix(path, bad+"/") && bad != "net" {
					t.Errorf("%s : import interdit %q (aucun réseau / processus externe)", rel, path)
				}
			}
		}
		collector := strings.Contains(rel, filepath.Join("internal", "collect")) || strings.Contains(rel, "winutil") ||
			strings.Contains(rel, filepath.Join("internal", "focus")) || strings.Contains(rel, "pefile")
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				name := x.Sel.Name
				for _, bad := range forbiddenCalls {
					if name == bad {
						t.Errorf("%s:%d : appel interdit %s (lecture seule)", rel, fset.Position(x.Pos()).Line, name)
					}
				}
				for _, bad := range forbiddenIdents {
					if name == bad {
						t.Errorf("%s:%d : droit d'accès en écriture %s", rel, fset.Position(x.Pos()).Line, name)
					}
				}
				if collector {
					if id, ok := x.X.(*ast.Ident); ok && id.Name == "os" {
						switch name {
						case "WriteFile", "Create", "OpenFile", "Remove", "RemoveAll", "Rename", "Mkdir", "MkdirAll", "Chmod", "Symlink", "Link":
							t.Errorf("%s:%d : écriture de fichier interdite dans un collecteur (os.%s)", rel, fset.Position(x.Pos()).Line, name)
						}
					}
				}
			case *ast.BasicLit:
				if x.Kind != token.STRING {
					return true
				}
				s, _ := strconv.Unquote(x.Value)
				for _, bad := range forbiddenStrings {
					if strings.Contains(s, bad) && !strings.Contains(s, "interdit") {
						t.Errorf("%s:%d : appel COM/WMI interdit %q", rel, fset.Position(x.Pos()).Line, bad)
					}
				}
			case *ast.CallExpr:
				// Tout CertOpenStore doit passer CERT_STORE_READONLY_FLAG.
				if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "CertOpenStore" {
					found := false
					ast.Inspect(f, func(m ast.Node) bool {
						if s, ok := m.(*ast.SelectorExpr); ok && s.Sel.Name == "CERT_STORE_READONLY_FLAG" {
							found = true
						}
						return true
					})
					if !found {
						t.Errorf("%s : CertOpenStore sans CERT_STORE_READONLY_FLAG", rel)
					}
				}
				// OpenSCManager : uniquement CONNECT / ENUMERATE.
				if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "OpenSCManager" && len(x.Args) == 3 {
					ast.Inspect(x.Args[2], func(m ast.Node) bool {
						if s, ok := m.(*ast.SelectorExpr); ok && s.Sel.Name != "SC_MANAGER_CONNECT" && s.Sel.Name != "SC_MANAGER_ENUMERATE_SERVICE" && s.Sel.Name != "windows" {
							if id, ok := s.X.(*ast.Ident); ok && id.Name == "windows" {
								t.Errorf("%s : OpenSCManager avec un droit non autorisé (%s)", rel, s.Sel.Name)
							}
						}
						return true
					})
				}
			}
			return true
		})
	}
}

// TestRegistryAccessIsReadOnly vérifie que l'unique point d'ouverture du registre
// utilise QUERY_VALUE | ENUMERATE_SUB_KEYS.
func TestRegistryAccessIsReadOnly(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root(t), "internal", "winutil", "reg_windows.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "const readAccess = registry.QUERY_VALUE | registry.ENUMERATE_SUB_KEYS") {
		t.Fatal("le niveau d'accès registre a changé")
	}
	n := 0
	for _, p := range sources(t) {
		src, _ := os.ReadFile(p)
		n += strings.Count(string(src), "registry.OpenKey(")
	}
	if n != 2 { // Open et Sub, tous deux avec readAccess
		t.Fatalf("%d appels à registry.OpenKey : tout accès doit passer par winutil.Open/Sub", n)
	}
}
