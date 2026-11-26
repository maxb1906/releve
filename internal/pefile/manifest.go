package pefile

import (
	"encoding/xml"
	"io"
	"strings"
)

// Dependency est une dépendance SxS déclarée dans un manifeste.
type Dependency struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
	Arch    string `json:"arch,omitempty"`
	Token   string `json:"public_key_token,omitempty"`
}

// Manifest résume un manifeste d'application.
type Manifest struct {
	Dependencies   []Dependency `json:"dependencies,omitempty"`
	ExecutionLevel string       `json:"execution_level,omitempty"`
	DPIAware       string       `json:"dpi_aware,omitempty"`
	ActiveCodePage string       `json:"active_code_page,omitempty"`
	LongPathAware  string       `json:"long_path_aware,omitempty"`
}

// ParseManifest analyse un manifeste XML (tolérant aux espaces de noms).
func ParseManifest(s string) Manifest {
	var m Manifest
	if strings.TrimSpace(s) == "" {
		return m
	}
	dec := xml.NewDecoder(strings.NewReader(s))
	dec.Strict = false
	dec.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) {
		return r, nil
	}
	var stack []string
	inDep := false
	var text strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			name := t.Name.Local
			stack = append(stack, name)
			text.Reset()
			attr := func(k string) string {
				for _, a := range t.Attr {
					if strings.EqualFold(a.Name.Local, k) {
						return a.Value
					}
				}
				return ""
			}
			switch name {
			case "dependentAssembly":
				inDep = true
			case "assemblyIdentity":
				if inDep {
					m.Dependencies = append(m.Dependencies, Dependency{
						Name: attr("name"), Version: attr("version"),
						Arch: attr("processorArchitecture"), Token: attr("publicKeyToken"),
					})
				}
			case "requestedExecutionLevel":
				m.ExecutionLevel = attr("level")
			}
		case xml.CharData:
			text.Write(t)
		case xml.EndElement:
			v := strings.TrimSpace(text.String())
			switch t.Name.Local {
			case "dependentAssembly":
				inDep = false
			case "dpiAware", "dpiAwareness":
				if v != "" {
					m.DPIAware = v
				}
			case "activeCodePage":
				m.ActiveCodePage = v
			case "longPathAware":
				m.LongPathAware = v
			}
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			text.Reset()
		}
	}
	return m
}
