#!/usr/bin/env python3
"""Verrou de securite sur un rapport Trivy (format JSON).

Lit le rapport produit par un seul scan Trivy et echoue (code 1) si l'un des
problemes suivants y figure :
  - toujours : une vulnerabilite de severite CRITICAL pour laquelle une
    version corrigee existe (champ FixedVersion renseigne) ;
  - avec --misconfig : une erreur de configuration (Dockerfile, Kubernetes...)
    de severite HIGH ou CRITICAL ;
  - avec --secrets : un secret (mot de passe, token, cle privee...), quelle que
    soit sa severite.
Les autres resultats figurent dans le rapport complet archive, mais ne
bloquent pas le pipeline.

Utilisation :
    python3 ci/trivy_gate.py [--misconfig] [--secrets] <rapport-trivy.json>
Bibliotheque standard uniquement : rien a installer.
"""

import json
import sys

SEVERITES_CONFIG_BLOQUANTES = ("HIGH", "CRITICAL")


def main():
    options = {a for a in sys.argv[1:] if a.startswith("--")}
    fichiers = [a for a in sys.argv[1:] if not a.startswith("--")]
    inconnues = options - {"--misconfig", "--secrets"}
    if len(fichiers) != 1 or inconnues:
        print("Usage : trivy_gate.py [--misconfig] [--secrets] <rapport-trivy.json>")
        return 2

    with open(fichiers[0], encoding="utf-8") as f:
        rapport = json.load(f)

    nom = rapport.get("ArtifactName", fichiers[0])
    bloquants = []
    for resultat in rapport.get("Results") or []:
        cible = resultat.get("Target", "?")

        for vuln in resultat.get("Vulnerabilities") or []:
            if vuln.get("Severity") == "CRITICAL" and vuln.get("FixedVersion"):
                bloquants.append(
                    f"vulnerabilite {vuln.get('VulnerabilityID')} | {vuln.get('PkgName')} "
                    f"{vuln.get('InstalledVersion')} -> corrige en {vuln.get('FixedVersion')} | {cible}")

        if "--misconfig" in options:
            for conf in resultat.get("Misconfigurations") or []:
                if conf.get("Status") == "FAIL" and conf.get("Severity") in SEVERITES_CONFIG_BLOQUANTES:
                    ligne = (conf.get("CauseMetadata") or {}).get("StartLine", "?")
                    bloquants.append(
                        f"configuration {conf.get('ID')} ({conf.get('Severity')}) | "
                        f"{conf.get('Title')} | {cible}:{ligne}")

        if "--secrets" in options:
            for secret in resultat.get("Secrets") or []:
                bloquants.append(
                    f"secret {secret.get('RuleID')} ({secret.get('Severity')}) | "
                    f"{secret.get('Title')} | {cible}:{secret.get('StartLine', '?')}")

    if not bloquants:
        print(f"{nom} : aucun probleme bloquant")
        return 0

    print(f"{nom} : {len(bloquants)} probleme(s) bloquant(s)")
    for ligne in bloquants:
        print(f"  {ligne}")
    return 1


if __name__ == "__main__":
    sys.exit(main())
