---
projet: Relevé
statut: cadrage
stack: Go + Wails v2 (WebView2) + CLI
famille: Arpent, Aplomb, Jalon, Rodage, Cadastre, Scellé, Tamis
date: 2026-11-26
---

# Relevé — inventaire applicatif et diff d'environnement Windows

> **Relevé** : en géomètre-expert, le relevé est l'état des lieux exact d'un terrain à un instant donné. Deux relevés côte à côte montrent ce qui a bougé.
> Binaire `releve.exe`, fichiers d'instantané `*.releve`.
> *Nom de repli :* **Calque** (on superpose deux machines pour voir ce qui diffère).

## 1. Le problème

- Dans la suite, Cadastre s'occupe du disque, Rodage du matériel et Aplomb de l'hygiène et de la sécurité. **Aucun outil ne dit précisément ce qui est installé** sur une machine ni en quoi elle diffère d'une autre.
- Aujourd'hui, pour savoir ça sans agent RMM (NinjaOne, Datto, PDQ…), il faut passer par `appwiz.cpl`, `certlm.msc`, `slmgr /dlv`, `set` et `driverquery`, puis faire la comparaison à l'œil.
- Le cas qui coûte cher : **« l'ERP marche sur le poste A et plante sur le poste B »**. La cause est presque toujours un runtime, une DLL, un pilote ODBC, un séparateur décimal ou un certificat différent.

## 2. Pitch

Un exe portable, sans installation ni agent, qui travaille **en lecture seule**. Il :
1. **relève** une machine en quelques secondes : logiciels, runtimes, certificats, licences, environnement ;
2. **compare** deux relevés (diff A/B) ou plusieurs (vue parc) ;
3. **explique** pourquoi un exécutable donné se comporte différemment sur deux postes, en résolvant ses dépendances sur chacun.

## 3. Cibles

- Les techniciens de support et les admins sys de PME, avec un parc de 1 à 50 postes environ.
- Les intégrateurs ERP ou logiciels métier (pharmacie, comptabilité, médical) qui doivent qualifier un poste avant de déployer.
- Les MSP qui veulent un état des lieux ponctuel sans déployer d'agent.

## 4. Périmètre fonctionnel

### 4.1 Logiciels installés
| Source | Méthode | Note |
|---|---|---|
| Win32 / MSI | Clés `Uninstall` HKLM 64 + `WOW6432Node` + HKCU | Fusion et dédoublonnage par `DisplayName` + `DisplayVersion` + éditeur |
| MSI (détail) | API Windows Installer `MsiEnumProductsEx` / `MsiGetProductInfoEx` | **Ne jamais utiliser `Win32_Product`**, qui déclenche une vérification et parfois une réparation de tous les MSI |
| Autres profils | Ruches `HKU\<SID>` déjà chargées ; `NTUSER.DAT` hors ligne en mode admin (v2) | |
| Store / AppX / MSIX | WinRT `PackageManager.FindPackagesForUser`, avec repli sur `AppxAllUserStore` + manifestes `WindowsApps` | Paquets système masqués par défaut |
| Gestionnaires de paquets | winget (base `installed.db`), Chocolatey (`lib\`), Scoop (`apps\`) | Indique d'où vient le logiciel |
| Exécutables portables | Scan borné : Bureau, Téléchargements, `%LOCALAPPDATA%`, `C:\Tools`, racines des disques amovibles, plus des chemins configurables | Lecture `VS_VERSIONINFO`, signature Authenticode (`WinVerifyTrust`), SHA-256 |

### 4.2 Runtimes critiques (versions exactes)
- **Java** : clés `JavaSoft`, `JAVA_HOME`, toutes les occurrences de `java.exe` dans le PATH et dans les dossiers connus (Oracle, Temurin, Zulu, Corretto, Microsoft), fichier `release` des JDK. Le relevé signale **quel java gagne dans le PATH**.
- **.NET Framework** : valeur `Release` de `NDP\v4\Full`, convertie en version, plus les versions 2.0 et 3.5.
- **.NET 5+ / Core** : `dotnet\shared\Microsoft.NETCore.App`, `WindowsDesktop.App` et `AspNetCore.App`, en x64 et en x86.
- **Visual C++ Redistributables** : de 2005 à 2015-2022, x86 et x64, via `VC\Runtimes` et les entrées Uninstall, plus la version réelle de `vcruntime140.dll`.
- **Navigateurs et moteurs** : Chrome, Edge, Firefox, Brave, **runtime WebView2** (dont Relevé lui-même dépend).
- **Spécifique métier/ERP** : pilotes ODBC et DSN système/utilisateur en 32 et 64 bits, fournisseurs OLE DB, Access Database Engine, SQL Native Client / MSOLEDBSQL, runtime Crystal Reports, VBA, PowerShell, Python, Node.
- **Alertes de fin de vie** : une table EOL embarquée au build (depuis endoflife.date), donc **sans réseau à l'exécution**.

### 4.3 Certificats
- Magasins `LocalMachine` et `CurrentUser` : My, Root, CA, TrustedPeople, TrustedPublisher, Disallowed (via `CertOpenStore` / `crypt32`).
- Pour chaque certificat : sujet, émetteur, empreinte, dates, EKU, présence d'une clé privée et exportabilité, algorithme de signature.
- **Alertes** : expirés, expiration à moins de 30 ou 90 jours (seuils réglables), signature SHA-1, racine non Microsoft ajoutée hors du programme de racines, autosignés dans Root.

### 4.4 Licences
- **OEM** : clé en firmware via la table ACPI `MSDM` (`GetSystemFirmwareTable`).
- **Windows installé** : décodage de `DigitalProductId`, canal (Retail / OEM / Volume:MAK / Volume:GVLK), état d'activation, hôte KMS (`SoftwareLicensingProduct` / `SoftwareLicensingService`).
- **Office** : canal, clé partielle (5 derniers caractères) et état, via `SoftwareLicensingProduct` / OSPP.
- **Masquées par défaut** à l'écran et dans les exports. Les clés complètes ne sortent qu'avec l'option `--include-keys`, et l'export est alors chiffré.

### 4.5 Environnement (matière première du diff)
- Variables d'environnement système et utilisateur. Le **PATH est découpé en entrées ordonnées**, chacune avec son existence vérifiée et un repérage des doublons.
- Les DLL clés de System32 et SysWOW64 (version et hash), les `KnownDLLs` et les redirections `AppCertDlls` / `AppInit_DLLs`.
- Les pilotes : version, date, fournisseur, signature (SetupAPI / `Win32_PnPSignedDriver`).
- Les règles du pare-feu (COM `INetFwPolicy2`) et les profils actifs.
- Les services : état, type de démarrage, compte et binaire.
- **Les pièges classiques d'ERP** : paramètres régionaux (séparateurs décimal et de liste, format de date), code page ANSI, option bêta « UTF-8 pour Unicode », fuseau horaire, protocoles TLS SCHANNEL et `SchUseStrongCrypto` .NET, proxy WinINET et WinHTTP, fichier `hosts`, lecteurs réseau mappés, niveau UAC, DEP, polices installées.

## 5. Comparaison

### 5.1 Diff A/B
- Chaque relevé est un instantané JSON normalisé, avec un schéma versionné et des entités à clé stable (par exemple `runtime:dotnet-desktop:x64:8.0.11`).
- Le diff classe chaque écart en **ajouté**, **retiré** ou **modifié**, par catégorie, avec un filtre « différences uniquement ».
- Un filtre anti-bruit écarte les dates d'installation, les GUID de cache, l'ordre d'énumération et les variables volatiles (`TEMP`, `SESSIONNAME`…).
- Un **score de pertinence** fait remonter en premier les écarts qui touchent un runtime, une DLL ou un pilote ODBC.

### 5.2 Focus exécutable (fonction phare)
On pointe un exe, par exemple `C:\ERP\client.exe`, et Relevé :
1. lit la table d'imports PE de façon récursive (`debug/pe`), en tenant compte des API sets `api-ms-win-*` et des manifestes SxS ;
2. **simule l'ordre de recherche des DLL** de Windows sur chaque machine (dossier de l'app, System32, PATH…) ;
3. affiche côte à côte **quelle DLL est résolue, où, et en quelle version**. Une DLL manquante ou masquée par une autre plus ancienne dans le PATH ressort en rouge ;
4. ajoute les runtimes que l'exe exige (`.runtimeconfig.json`, manifeste VC, `java -version` attendu).

> Il exporte le relevé d'un **poste de référence** (un « golden ») pour vérifier les postes suivants avant mise en production.

### 5.3 Vue parc (petit parc, sans agent)
- Le relevé se lance sur chaque poste, en manuel, par GPO ou en tâche planifiée : `releve snapshot -o \\nas\releves\`.
- La console importe un dossier de relevés et affiche une **matrice logiciel × machine**, les versions divergentes en surbrillance et les certificats qui expirent sur l'ensemble du parc.
- *v2 :* collecte à distance via WinRM/WMI avec identifiants admin, toujours sans rien installer.

## 6. Hors périmètre v1
- Déployer, mettre à jour ou désinstaller des logiciels : Relevé reste en lecture seule.
- Faire correspondre l'inventaire aux CVE (piste v2 : base NVD/OSV embarquée hors ligne).
- Tout serveur central ou agent résident.
- Gérer des licences tierces (Adobe, Autodesk…) au-delà de ce qu'en dit l'entrée Uninstall.

## 7. Architecture

```
releve/
├── cmd/releve/            # CLI : snapshot, diff, report, focus
├── internal/
│   ├── collect/           # un collecteur par domaine, interface commune
│   │   ├── software/      # uninstall, msi, appx, pkgmgr, portable
│   │   ├── runtimes/      # java, dotnet, vcredist, browsers, odbc...
│   │   ├── certs/
│   │   ├── licenses/
│   │   ├── env/           # envvars, path, regional, tls, proxy...
│   │   ├── dlls/  drivers/  firewall/  services/
│   ├── snapshot/          # schéma versionné, (dé)sérialisation JSON+zstd
│   ├── diff/              # moteur de diff, règles anti-bruit, scoring
│   ├── focus/             # parseur PE, résolution d'ordre de recherche
│   ├── eol/               # table EOL embarquée (go:embed)
│   └── report/            # HTML autonome, CSV, XLSX
├── app.go                 # bindings Wails
└── frontend/              # Svelte + TypeScript
```

- Interface `Collector { Name(); NeedsAdmin() bool; Collect(ctx) ([]Entity, []Warning) }`. Les collecteurs tournent en parallèle avec un timeout chacun, et un collecteur en échec n'arrête jamais le relevé.
- Dépendances limitées au minimum : `golang.org/x/sys/windows` (registre, crypt32, setupapi), `go-ole` (COM pare-feu, WinRT), `yusufpapurcu/wmi` en dernier recours, `klauspost/compress/zstd`.
- **Droits** : le relevé fonctionne en utilisateur standard (mode dégradé indiqué dans le rapport) ; le mode admin ajoute HKLM complet, les autres profils, le détail des clés privées et les pilotes. L'élévation se fait à la demande, avec un manifeste `asInvoker`.
- **Garantie lecture seule** : aucun appel en écriture vers le registre ou WMI, ce que vérifie un test qui inspecte les appels API.
- Le build se fait en cross-compilation `windows/amd64` (et arm64) depuis la devbox Oracle. Les tests tournent sur des VM Windows 10/11 et Server 2019/2022 du homelab Proxmox, dont deux VM volontairement différentes pour le diff.

## 8. Écrans (Wails)
1. **Accueil** : *Relever ce poste* · *Ouvrir un relevé* · *Comparer* · *Importer un parc*
2. **Inventaire** : onglets Logiciels · Runtimes · Certificats · Licences · Environnement, avec recherche globale
3. **Alertes** : certificats expirés ou proches de l'expiration, runtimes en fin de vie, PATH cassé, doublons Java
4. **Comparaison A/B** : arbre par catégorie, colonnes A | B, filtre d'écarts, bouton *Focus exe*
5. **Parc** : matrice, filtres par éditeur ou version, export
6. **Exports** : rapport HTML autonome (un seul fichier, partageable), CSV/XLSX, `.releve` chiffré

## 9. Sécurité et confidentialité
- **Aucune connexion réseau** à l'exécution (pas de télémétrie, pas de vérification de mise à jour).
- Les clés de licence sont masquées par défaut. Un export complet est chiffré (AES-256-GCM ou age), en réutilisant le module de chiffrement de **Scellé**.
- ⚠️ **Risque de faux positif antivirus** : lire des clés de licence, énumérer des navigateurs et des certificats ressemble au comportement d'un infostealer. Pour le limiter : signature Authenticode du binaire, zéro réseau, lecture des clés uniquement sur demande explicite, comportement documenté, et soumission préventive à Microsoft Defender.

## 10. Jalons
| # | Livrable | Contenu |
|---|---|---|
| M1 | CLI `snapshot` | Logiciels Win32/MSI/AppX + runtimes → JSON |
| M2 | Domaines complets | Certificats, licences, environnement, pilotes, pare-feu, services |
| M3 | Moteur de diff | `releve diff a.releve b.releve`, règles anti-bruit, rapport HTML |
| M4 | GUI Wails | Inventaire, alertes, comparaison A/B |
| M5 | Fonctions phares | Focus exe (résolution des DLL), vue parc, exports XLSX |
| M6 | Finition | Portables, EOL embarqué, signature, doc, tests sur 4 versions de Windows |

## 11. Risques et questions ouvertes
- **Résolution des DLL** fidèle : les API sets, les manifestes SxS, `SetDllDirectory` et le chargement tardif (delay-load) rendent la simulation imparfaite, à présenter comme une **estimation explicative**.
- **Exécutables portables** : risque de bruit. Il faut un scan borné et réglable, plus une liste d'exclusion.
- **AppX sans admin** : visibilité limitée aux paquets de l'utilisateur courant.
- **Format d'instantané commun à la suite ?** Arpent pourrait fournir la liste des hôtes, Aplomb et Relevé pourraient partager le même relevé de base. À trancher avant M1.
- **Licence du produit** : gratuit en usage perso, payant pour le diff et la vue parc en usage pro ?

## 12. Liens
- [[Aplomb]] : hygiène et sécurité. Relevé dit *ce qui est là*, Aplomb dit *si c'est sain*.
- [[Scellé]] : module de chiffrement et de hash réutilisé.
- [[Arpent]] : inventaire réseau, qui fournit la liste des postes pour la vue parc.
- [[Cadastre]] · [[Rodage]] · [[Jalon]] · [[Tamis]]
