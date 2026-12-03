# Relevé

[Français](README.md) · [English](README.en.md) · **Nederlands**

Hulpmiddel van de auditsuite **[Géomètre](https://github.com/maxb1906/geometre)** (profielen "Overzicht werkstation" en
"Vergelijking"; de verzameling voedt ook Équerre en Presse); blijft zelfstandig bruikbaar.

**Inventaris van toepassingen en omgevingsverschillen onder Windows**: één draagbaar uitvoerbaar bestand, zonder installatie
of agent, dat **alleen leest** en **geen enkele netwerktoegang** gebruikt.

- **inventariseert** een computer in enkele seconden: software, runtimes, certificaten, licenties, omgeving, DLL's,
  stuurprogramma's, firewall, services;
- **vergelijkt** twee inventarissen (A/B-verschil gerangschikt op relevantie) of een volledig park (matrix software × computer);
- **verklaart** waarom een uitvoerbaar bestand zich op twee computers anders gedraagt, door de DLL-resolutie op elk ervan
  te simuleren (*focus exe*).

`releve.exe` zonder argument opent de grafische interface, in het **Frans, Nederlands of Engels** (knoppen FR / NL / EN);
met argumenten werkt het als opdrachtregel. Meldingen uit de verzameling en de exports blijven in het Frans.

Afsluitcodes (contract v2 van de suites): 0 OK · 1 waarschuwingen · 2 problemen · 3 uitvoeringsfout · 7 verkeerd gebruik.
Doelen: Windows 10/11 en Server 2019/2022, amd64 en arm64. Licentie: GPL-3.0.
