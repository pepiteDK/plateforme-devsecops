#!/usr/bin/env python3
"""Verrou de securite sur un rapport Trivy (format JSON).

Lit le rapport produit par un seul scan Trivy et echoue (code 1) s'il
contient au moins une vulnerabilite de severite CRITICAL pour laquelle une
version corrigee existe (champ FixedVersion renseigne). Les vulnerabilites
sans correctif ou de severite inferieure figurent dans le rapport complet
archive, mais ne bloquent pas le pipeline.

Utilisation : python3 ci/trivy_gate.py <rapport-trivy.json>
Bibliotheque standard uniquement : rien a installer.
"""

import json
import sys


def main():
    if len(sys.argv) != 2:
        print("Usage : trivy_gate.py <rapport-trivy.json>")
        return 2

    with open(sys.argv[1], encoding="utf-8") as f:
        rapport = json.load(f)

    image = rapport.get("ArtifactName", sys.argv[1])
    bloquantes = []
    for resultat in rapport.get("Results") or []:
        for vuln in resultat.get("Vulnerabilities") or []:
            if vuln.get("Severity") == "CRITICAL" and vuln.get("FixedVersion"):
                bloquantes.append((resultat.get("Target", "?"), vuln))

    if not bloquantes:
        print(f"{image} : aucune vulnerabilite CRITICAL corrigeable")
        return 0

    print(f"{image} : {len(bloquantes)} vulnerabilite(s) CRITICAL corrigeable(s)")
    for cible, vuln in bloquantes:
        print(f"  {vuln.get('VulnerabilityID')} | {vuln.get('PkgName')} "
              f"{vuln.get('InstalledVersion')} -> corrige en {vuln.get('FixedVersion')} | {cible}")
    return 1


if __name__ == "__main__":
    sys.exit(main())
