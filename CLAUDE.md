# Relevé — inventaire applicatif et diff d'environnement Windows

Cadrage complet : docs/CADRAGE.md (à lire avant toute tâche).

## Règles
- Cible : Windows 10/11 + Server 2019/2022, amd64 et arm64. Dev sur Linux arm64 → cross-compilation.
- LECTURE SEULE absolue : aucune écriture registre/WMI/fichiers système. Jamais Win32_Product.
- Aucun accès réseau à l'exécution.
- Un seul binaire : GUI Wails sans arguments, CLI si arguments (snapshot, diff, report, focus).
- Collecteurs : interface Collector commune, exécution parallèle avec timeout, un échec n'interrompt jamais le relevé.
- Code Windows derrière des build tags (`//go:build windows`) + stubs pour que `go build` et `go test` passent sous Linux.
- Dépendances minimales : golang.org/x/sys/windows, go-ole, klauspost/compress/zstd.
- Clés de licence masquées par défaut.
- Frontend : Svelte + TypeScript.

## Build
- Tests : `go test ./...`
- Windows : `wails build -platform windows/amd64 -tags webkit2_41`
- Commits petits et fréquents, messages en français.

## Repères
- Garanties vérifiées par `internal/guard` (AST) : tout nouvel accès registre passe par `winutil.Open/Sub`, WMI par `winutil.WMIQuery`.
- `go generate ./internal/eol` régénère la table EOL (réseau au build seulement) ; `go run ./tools/mockgen` régénère l'aperçu frontend.
- Vérifier la compilation Windows : `GOOS=windows go vet ./...` (et `GOARCH=arm64`).
