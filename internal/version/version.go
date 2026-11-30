// Package version porte la version du binaire (surchargée au build via -ldflags).
package version

// Version est remplacée au build : -ldflags "-X github.com/maxb1906/releve/internal/version.Version=1.0.0".
var Version = "1.0.0"

// Tool est le nom de l'outil inscrit dans chaque relevé.
const Tool = "releve"
