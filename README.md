# Relevé

**Français** · [English](README.en.md) · [Nederlands](README.nl.md)

> **Suite [Géomètre](https://github.com/maxb1906/geometre)** — suite d'audit — réseau, sécurité Windows, Active Directory, applicatif, stockage. Piloté par la console `geometre.exe` (profils « Bilan poste », « Comparaison » ; sa collecte alimente aussi Équerre et Presse) ; reste utilisable seul. Contrat commun des suites : [socle v2](https://github.com/maxb1906/socle/blob/main/CONTRACT.md).

**Inventaire applicatif et diff d'environnement Windows** : un exécutable portable, sans installation ni agent, qui travaille **en lecture seule** et **sans aucun accès réseau**.

- **relève** une machine en quelques secondes : logiciels, runtimes, certificats, licences, environnement, DLL, pilotes, pare-feu, services ;
- **compare** deux relevés (diff A/B classé par pertinence) ou un parc entier (matrice logiciel × machine) ;
- **explique** pourquoi un exécutable se comporte différemment d'un poste à l'autre, en simulant la résolution de ses DLL sur chacun (*focus exe*).

Cibles : Windows 10/11 et Server 2019/2022, en amd64 et arm64. Cadrage complet : [docs/CADRAGE.md](docs/CADRAGE.md).

---

## Utilisation

Un seul binaire, `releve.exe` : **sans argument**, il ouvre l'interface graphique ; **avec des arguments**, il fonctionne en ligne de commande.

Interface en **français, néerlandais et anglais** (boutons FR / NL / EN dans la barre latérale ; langue de Windows par
défaut, choix mémorisé). Les messages produits par la collecte (alertes, avertissements) et les exports restent en
français ; `result.json` du mode suite est en FR/NL/EN.

### Interface graphique

| Écran | Rôle |
|---|---|
| **Accueil** | *Relever ce poste* · *Ouvrir un relevé* (sélectionnez-en deux pour comparer directement) · *Comparer* · *Importer un parc* · démonstration |
| **Inventaire** | onglets par catégorie, recherche globale, détail des attributs, éléments système masqués par défaut, enregistrement `.releve` (chiffré ou non), exports HTML/CSV/XLSX |
| **Alertes** | certificats expirés ou proches de l'expiration (seuils réglables), runtimes en fin de vie, PATH cassé, doublons Java, TLS, DLL injectées, focus |
| **Comparaison A/B** | arbre par catégorie, colonnes A et B, « différences uniquement », filtre anti-bruit, score de pertinence, bouton *Focus exe* |
| **Focus exe** | analyse locale d'un exécutable, ou comparaison de son analyse entre deux relevés |
| **Parc** | import d'un dossier de relevés : postes, certificats qui expirent sur tout le parc, matrice des versions divergentes, filtres par éditeur, export |

Relevé démarre en **utilisateur standard** (manifeste `asInvoker`). Le bouton *Mode standard · élever* le relance en administrateur (invite UAC), ce qui donne un HKLM complet, les autres profils, le détail des clés privées et les pilotes.

### Ligne de commande

```bat
:: Relever ce poste (fichier POSTE_AAAAMMJJ-HHMM.releve dans le dossier courant)
releve snapshot

:: Relever vers un partage, avec l'analyse d'un exécutable métier
releve snapshot -o \\nas\releves\ --focus "C:\ERP\client.exe"

:: Comparer : A = poste de référence (« golden »), B = poste à vérifier
releve diff REF.releve CAISSE2.releve --html ecarts.html

:: Comparer la résolution des DLL d'un exe entre deux postes
releve focus client.exe --compare REF.releve CAISSE2.releve

:: Analyser un exe sur ce poste
releve focus "C:\ERP\client.exe"

:: Exporter un relevé, voir ses alertes
releve report CAISSE2.releve --format xlsx
releve alerts CAISSE2.releve

:: Vue parc d'un dossier
releve fleet \\nas\releves --html parc.html --xlsx parc.xlsx

:: Jeu de démonstration (un poste qui marche, un qui plante)
releve demo -o demo
```

`releve help` liste toutes les options : `--only`, `--skip`, `--timeout`, `--portable-path`, `--portable-exclude`, `--category`, `--all`, `--noise`, `--top`, etc.

**Déploiement sans agent** : par GPO ou en tâche planifiée, `releve.exe snapshot -q -o \\nas\releves\`. Le binaire est de sous-système GUI : depuis `cmd`, la sortie s'affiche dans la console parente mais l'invite revient sans attendre. Dans les scripts, utilisez `start /wait releve.exe ...` ou, en PowerShell, `releve.exe ... | Out-Default`. Les fichiers produits ne dépendent pas de ce comportement.

### Clés de licence

Elles sont **masquées par défaut** (`XXXXX-XXXXX-XXXXX-XXXXX-ABCDE`), à l'écran comme dans tous les exports. Pour obtenir les clés complètes, il faut `--include-keys`, qui impose un fichier **chiffré** (AES-256-GCM, clé dérivée par PBKDF2-SHA256 avec 600 000 itérations) :

```bat
releve snapshot --include-keys --password "phrase longue"
```

La phrase de passe peut aussi être fournie par la variable `RELEVE_PASSWORD`.

---

## Ce qui est relevé

| Collecteur | Contenu |
|---|---|
| `software.installed` | Clés Uninstall (HKLM 64/32, HKCU, ruches HKU déjà chargées), fusionnées et dédoublonnées ; détail MSI via `MsiEnumProductsEx` (**jamais `Win32_Product`**) |
| `software.appx` | Paquets Store/MSIX (dépôt AppModel de l'utilisateur et `AppxAllUserStore`, manifestes) ; paquets système masqués par défaut |
| `software.pkgmgr` | Chocolatey (`lib\*.nuspec`), Scoop (utilisateur et global) |
| `software.portable` | Scan borné (Bureau, Téléchargements, `%LOCALAPPDATA%`, `C:\Tools`, disques amovibles, chemins ajoutés) : version, SHA-256, signature Authenticode vérifiée hors ligne |
| `runtimes` | Java (registre, dossiers des éditeurs, `JAVA_HOME`, **java gagnant du PATH**), .NET Framework, .NET 5+ (x64/x86/arm64), VC++ 2005→2015-2022 avec version réelle de `vcruntime140.dll`, Chrome/Edge/Firefox/Brave, **WebView2**, VBA, PowerShell 5/7, Python, Node, Crystal Reports, Access Database Engine, clients SQL ; exécutables qui gagnent dans le PATH |
| `runtimes.dataaccess` | Pilotes ODBC 32/64 bits (fichier présent ?), DSN système et utilisateur (**sans mots de passe**), fournisseurs OLE DB |
| `certs` | Magasins My, Root, CA, TrustedPeople, TrustedPublisher, Disallowed (LocalMachine et CurrentUser) : sujet, émetteur, empreinte, dates, EKU, clé privée et exportabilité, algorithme, origine des racines |
| `licenses` | Clé OEM firmware (ACPI MSDM), clé installée (DigitalProductId), canal, état d'activation, hôte KMS, Office (SPP, OSPP, Click-to-Run) |
| `env` | Variables système/utilisateur, PATH découpé (existence, doublons, guillemets), séparateurs décimal et de liste, formats de date, page de code ANSI, bêta UTF-8, fuseau, protocoles SCHANNEL, `SchUseStrongCrypto`, proxy WinINET/WinHTTP, `hosts`, lecteurs réseau, UAC, DEP, chemins longs, SafeDllSearchMode, polices |
| `dlls` | ~70 DLL clés de System32/SysWOW64 (version, SHA-256), KnownDLLs, AppCertDlls, AppInit_DLLs |
| `drivers` | `Win32_PnPSignedDriver` (version, date, fournisseur, signature), avec repli sur le registre |
| `firewall` | Profils actifs et règles (COM `INetFwPolicy2`) |
| `services` | Services et pilotes noyau : état, démarrage, compte, binaire, DLL de service |
| `focus` | Exécutables passés avec `--focus` (voir ci-dessous) |

Chaque collecteur tourne en parallèle avec son propre délai. Un échec, une panique ou un dépassement de délai n'interrompt jamais le relevé : l'incident est consigné dans la section *Collecte* du relevé.

### Focus exe

1. Lecture récursive des imports PE, **y compris delay-load** (parseur pur Go, sur toute plateforme).
2. Simulation de l'ordre de recherche : KnownDLLs → dossier de l'application → System32/SysWOW64 → System → Windows → PATH (SafeDllSearchMode respecté), avec API sets `api-ms-win-*`.
3. Chaque DLL reçoit un statut : **manquante**, **architecture incompatible** (cause du 0xc000007b), **masquée** (une version plus récente existe plus loin dans l'ordre de recherche), résolue via le PATH, système.
4. Les runtimes exigés sont déduits des imports VC++, du manifeste SxS, du `.runtimeconfig.json`, du `.config` .NET Framework et des lanceurs Java, puis vérifiés contre le relevé.

> C'est une **estimation explicative** : manifestes SxS, `SetDllDirectory`, `AddDllDirectory` et `LoadLibrary` dynamiques ne sont pas observables statiquement.

### Comparaison

- Les entités ont des clés stables. Les versions côte à côte sont rapprochées automatiquement, si bien qu'un 7-Zip passé de 23.01 à 24.08 apparaît comme « modifié ».
- **Anti-bruit** : sont écartés les dates d'installation, les chemins de cache MSI, les PID, la position dans le PATH, les variables volatiles (`TEMP`, `SESSIONNAME`…) et les chemins de profil (normalisés en `%USERPROFILE%`).
- **Pertinence** : focus exe (100), accès aux données ODBC/OLE DB (95), runtimes (90), DLL (85), pièges ERP comme le régional, TLS, proxy ou PATH (80)… Une absence sur B est majorée.

### Alertes de fin de vie

La table `internal/eol/data.json` est **embarquée au build** à partir d'endoflife.date (`go generate ./internal/eol`). Elle est complétée par une table manuelle (VC++ 2005-2013, SQL Native Client). Aucune requête réseau n'est faite à l'exécution.

Les **programmes installés** courants sont reconnus par alias (`internal/eol/alias.go` : Firefox, Chrome, PHP, PostgreSQL, MySQL, MariaDB, VirtualBox, Veeam B&R, Notepad++, Tomcat, LibreOffice) ; un logiciel non reconnu reste sans verdict, jamais « supporté ».

### Vulnérabilités exploitées (hors ligne)

`internal/vuln/data.json` est généré au build (`go generate ./internal/vuln`, clé `NVD_API_KEY` facultative) : vulnérabilités du **catalogue KEV de la CISA** concernant les logiciels à fort risque (navigateurs, lecteurs PDF, 7-Zip, WinRAR, Notepad++, TeamViewer, AnyDesk, PuTTY, VLC, WinSCP, Veeam), avec les plages de versions de la NVD. Une version couverte donne une alerte « vulnérabilités exploitées possibles » datée de la base (un correctif rétroporté peut fausser le rapprochement).

### Licences Microsoft

Activation, période de grâce restante, client KMS (hôte à vérifier), édition en volume installée avec une clé Retail/OEM : constats **à rapprocher du contrat**, sans verdict de conformité juridique.

---

## Garanties

- **Lecture seule absolue.** Le registre n'est ouvert qu'avec `QUERY_VALUE | ENUMERATE_SUB_KEYS`, le WMI uniquement en `ExecQuery`, le SCM uniquement en `CONNECT | ENUMERATE_SERVICE`, les magasins de certificats avec `CERT_STORE_READONLY_FLAG`. Aucun processus externe n'est lancé.
- **Zéro réseau.** Pas de télémétrie ni de vérification de mise à jour, et la vérification Authenticode se fait sans révocation en ligne (`WTD_CACHE_ONLY_URL_RETRIEVAL`).
- Ces deux garanties sont vérifiées par `internal/guard`, un test qui analyse l'AST de tout le code livré, y compris les fichiers Windows : appels d'écriture registre/services/certificats, méthodes WMI, imports réseau, écritures de fichiers dans les collecteurs.

---

## Développement

```bash
go test ./...                                   # tous les tests (Linux ou Windows)
wails build -platform windows/amd64 -tags webkit2_41
make build-all                                  # dist/releve-windows-{amd64,arm64}.exe (go build, sans le CLI Wails)
scripts/build.sh 1.0.0                          # tests + zips amd64/arm64 + SHA256SUMS dans dist/
EOL=1 scripts/build.sh 1.0.0                    # idem, en régénérant les tables fins de vie et KEV/NVD
cd frontend && npm run dev                      # aperçu navigateur avec jeu de démonstration
#   http://localhost:5173/#demo=compare  (ou inventory, alerts, fleet)
go run ./tools/mockgen                          # régénère les données de l'aperçu
```

Le code Windows est derrière `//go:build windows`, avec des stubs pour que `go build` et `go test` passent sous Linux. Sous Linux, `releve snapshot` produit un relevé vide qui signale « collecteur disponible uniquement sous Windows ».

```
main.go, app.go            point d'entrée unique (GUI Wails / CLI) et bindings
internal/cli               ligne de commande
internal/collect           interface Collector, exécution parallèle avec délais, infos machine
internal/collect/*         software, runtimes, certs, licenses, env, dlls, drivers, firewall, services
internal/winutil           accès Windows en lecture seule (registre, WMI/COM, WinVerifyTrust, PATH)
internal/pefile            parseur PE pur Go (imports, delay-load, VS_VERSIONINFO, manifeste, signataire)
internal/snapshot          schéma versionné, format .releve (JSON + zstd, chiffrement optionnel)
internal/crypt             AES-256-GCM + PBKDF2
internal/diff              moteur de comparaison, anti-bruit, appariement, score
internal/focus             résolution des DLL et runtimes exigés
internal/alerts, eol       alertes et table des fins de vie embarquée
internal/fleet             vue parc
internal/report            HTML autonome, CSV, XLSX (sans dépendance)
internal/demo              jeu de démonstration (tests, aperçu)
internal/guard             test des garanties lecture seule / zéro réseau
frontend/                  Svelte 5 + TypeScript
```

Dépendances Go directes : `golang.org/x/sys`, `go-ole`, `klauspost/compress` et Wails.

## Limites connues (v1)

- **Validation sous Windows** : testé avec succès sur un poste Windows ; la recette complète sur Windows 10/11 et Server 2019/2022 reste à faire.
- winget : la base `installed.db` (SQLite) n'est pas lue. Les logiciels installés par winget apparaissent via leurs entrées Uninstall, sans la provenance.
- AppX : lecture du registre et des manifestes plutôt que WinRT `PackageManager`. Sans droits admin, seuls les paquets de l'utilisateur courant sont visibles.
- Ruches `NTUSER.DAT` hors ligne (autres profils non connectés) : prévu en v2.
- Le chiffrement est propre à Relevé, en attendant le module de Scellé.
- Le binaire n'est pas signé : signez-le (Authenticode) avant diffusion pour limiter les faux positifs antivirus.

## Mode suite (console Géomètre)

`releve suite info --json` et `releve suite run --profile <id> --out <dossier> --data <dossier>` implémentent le [contrat suite v1](https://github.com/maxb1906/socle/blob/main/CONTRACT.md) : aucune fenêtre, événements NDJSON sur la sortie standard, rapports natifs et `result.json` dans `--out`, codes de sortie 0 à 4. C'est ainsi que la console [Géomètre](https://github.com/maxb1906/geometre) pilote l'outil, en local ou à distance. La conformité est vérifiée en CI par le kit du socle.

## Licence

[GPL-3.0](LICENSE).
