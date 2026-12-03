# Relevé

[Français](README.md) · **English** · [Nederlands](README.nl.md) · [GPL-3.0](LICENSE)

> **[Géomètre](https://github.com/maxb1906/geometre) suite** — audit suite — network, Windows security, Active Directory, applications, storage. Driven by the `geometre.exe` console (“Workstation assessment”, “Comparison” profiles); its collection also feeds Équerre and Presse; still usable on its own. Common suite contract: [socle v2](https://github.com/maxb1906/socle/blob/main/CONTRACT.md).

**Windows application inventory and environment diff**: one portable executable, no installation, no agent, **read-only** and **without any network access**.

- **takes a snapshot** of a machine in seconds: software, runtimes, certificates, licences, environment, DLLs, drivers, firewall, services;
- **compares** two snapshots (A/B diff ranked by relevance) or a whole fleet (software × machine matrix);
- **explains** why an executable behaves differently from one computer to another, by simulating its DLL resolution on each (*exe focus*).

Targets: Windows 10/11 and Server 2019/2022, amd64 and arm64. Interface and reports in French, Dutch and English.

## Usage

Double-click `releve.exe` for the interface, or use the command line (`releve.exe --help`). In the suites, the console runs `releve.exe suite run --profile rapide` (contract v2 exit codes: 0 OK, 1 warnings, 2 problems, 3 execution error, 4 interrupted, 7 usage error).

## Library

The `github.com/maxb1906/releve/inventory` package exposes the installed-software and driver collection to the other suite tools (Équerre, Presse).

Build: `make build-all` (Go, `CGO_ENABLED=0`, cross-compiled to `windows/amd64` and `windows/arm64`).
