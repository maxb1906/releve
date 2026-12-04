# Recette Windows — Relevé (pistes, lot geometre, 2026-12)

Validé sur la devbox par tests et compilation croisée ; à confirmer sur VM Windows.

## Fins de support des logiciels courants
- [ ] Installer Firefox ESR ancien, VirtualBox 6.1, Notepad++ 8.6 : alertes « Fin de vie » (ou « bientôt ») dans l'onglet Alertes et dans `result.json` (profil suite).
- [ ] Logiciel non reconnu (ex. 7-Zip) : aucune alerte de fin de vie (jamais « supporté »).

## Vulnérabilités exploitées (KEV)
- [ ] Installer WinRAR 6.02 : alerte critique « Vulnérabilités exploitées possibles » citant CVE-2023-38831 et la date de la base.
- [ ] Chrome à jour : aucune alerte.

## Licences Microsoft
- [ ] Windows activé par KMS (GVLK) : alerte info « Client KMS » avec l'hôte ; vérifier qu'aucune clé complète n'apparaît.
- [ ] Windows en période de grâce (VM fraîche non activée) : alertes « non activé » et « période de grâce, N jours restants ».
- [ ] Office ProPlus activé par une clé Retail : alerte info « Édition en volume avec une clé Retail » ; Microsoft 365 Apps (O365ProPlusRetail) : aucune alerte.
