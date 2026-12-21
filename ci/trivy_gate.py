#!/usr/bin/env python3
"""Verrou de securite sur un rapport Trivy (format JSON).

Lit le rapport produit par un seul scan Trivy et echoue (code 1) si l'un des
problemes suivants y figure :
  - vulnerabilites : une vulnerabilite dont le score CVSS atteint le seuil
    (variable d'environnement CVSS_SEUIL, 4.0 par defaut) ET pour laquelle une
    version corrigee existe (champ FixedVersion renseigne) ;
  - avec --misconfig : une erreur de configuration (Dockerfile, Kubernetes...)
    de severite HIGH ou CRITICAL ;
  - avec --secrets : un secret (mot de passe, token, cle privee...), quelle que
    soit sa severite.

Mode de fonctionnement (variable d'environnement CVSS_MODE) :
  - "bloquant" (par defaut) : toute vulnerabilite au-dessus du seuil bloque ;
  - "mesure" : les vulnerabilites au-dessus du seuil sont affichees comme
    avertissements sans bloquer, SAUF les CRITICAL corrigeables qui bloquent
    toujours (niveau de protection minimal, jamais relache).
Dans les deux modes, une CRITICAL corrigeable bloque meme si le seuil est
regle au-dessus de son score.
Le mode "mesure" sert a evaluer le volume avant d'activer le blocage.

Score CVSS retenu pour une vulnerabilite (coherent avec sa severite) :
  1. si Trivy indique la source de la severite (champ SeveritySource : nvd,
     ghsa, ubuntu, alpine, redhat...), on prend le score de CETTE source ;
     si cette source ne publie pas de score (cas d'Ubuntu ou d'Alpine), on
     convertit sa severite en borne basse de sa tranche CVSS v3 :
     CRITICAL 9.0, HIGH 7.0, MEDIUM 4.0, LOW 0.1 ;
     -> score et severite viennent toujours de la meme autorite : par exemple
        une CVE notee LOW par Ubuntu (faible exposition dans ce paquet) n'est
        pas comptee a 9.8 parce qu'un autre editeur l'a notee ainsi ;
  2. sans SeveritySource : score NVD, puis GitHub (GHSA), puis un autre
     editeur par ordre alphabetique, puis la severite convertie.
Pour chaque source, la version 3 de CVSS est preferee, puis la version 4.

Les autres resultats figurent dans le rapport complet archive, mais ne
bloquent pas le pipeline.

Utilisation :
    CVSS_SEUIL=4.0 CVSS_MODE=mesure \
    python3 ci/trivy_gate.py [--misconfig] [--secrets] <rapport-trivy.json>
Bibliotheque standard uniquement : rien a installer.
"""

import json
import os
import sys

SEVERITES_CONFIG_BLOQUANTES = ("HIGH", "CRITICAL")
SCORE_PAR_SEVERITE = {"CRITICAL": 9.0, "HIGH": 7.0, "MEDIUM": 4.0, "LOW": 0.1}
SOURCES_PREFEREES = ("nvd", "ghsa")
VERSIONS_CVSS = ("V3Score", "V40Score")


def score_source(cvss, source):
    """Score CVSS publie par une source donnee, ou None."""
    valeurs = cvss.get(source) or {}
    for version in VERSIONS_CVSS:
        score = valeurs.get(version)
        if isinstance(score, (int, float)) and score > 0:
            return float(score)
    return None


def score_cvss(vuln):
    """Renvoie (score, source) pour une vulnerabilite du rapport Trivy."""
    cvss = vuln.get("CVSS") or {}
    severite = vuln.get("Severity", "UNKNOWN")
    source_severite = vuln.get("SeveritySource")
    if source_severite:
        score = score_source(cvss, source_severite)
        if score is not None:
            return score, source_severite
        return SCORE_PAR_SEVERITE.get(severite, 0.0), f"severite {severite} ({source_severite})"
    autres = sorted(s for s in cvss if s not in SOURCES_PREFEREES)
    for source in [*SOURCES_PREFEREES, *autres]:
        score = score_source(cvss, source)
        if score is not None:
            return score, source
    return SCORE_PAR_SEVERITE.get(severite, 0.0), f"severite {severite}"


def lire_seuil():
    valeur = os.environ.get("CVSS_SEUIL", "4.0")
    try:
        seuil = float(valeur)
    except ValueError:
        raise SystemExit(f"CVSS_SEUIL invalide : {valeur!r} (attendu : nombre entre 0 et 10)")
    if not 0.0 <= seuil <= 10.0:
        raise SystemExit(f"CVSS_SEUIL hors limites : {seuil} (attendu : entre 0 et 10)")
    return seuil


def main():
    options = {a for a in sys.argv[1:] if a.startswith("--")}
    fichiers = [a for a in sys.argv[1:] if not a.startswith("--")]
    inconnues = options - {"--misconfig", "--secrets"}
    if len(fichiers) != 1 or inconnues:
        print("Usage : trivy_gate.py [--misconfig] [--secrets] <rapport-trivy.json>")
        return 2

    seuil = lire_seuil()
    mode = os.environ.get("CVSS_MODE", "bloquant").strip().lower()
    if mode not in ("bloquant", "mesure"):
        print(f"CVSS_MODE invalide : {mode!r} (attendu : bloquant ou mesure)")
        return 2

    with open(fichiers[0], encoding="utf-8") as f:
        rapport = json.load(f)

    nom = rapport.get("ArtifactName", fichiers[0])
    bloquants = []
    avertissements = []
    deja_vues = set()
    for resultat in rapport.get("Results") or []:
        cible = resultat.get("Target", "?")

        for vuln in resultat.get("Vulnerabilities") or []:
            if not vuln.get("FixedVersion"):
                continue  # aucun correctif publie : rien a mettre a jour pour l'instant
            score, source = score_cvss(vuln)
            critique = vuln.get("Severity") == "CRITICAL"
            if score < seuil and not critique:
                continue  # les CRITICAL corrigeables bloquent quel que soit le seuil
            cle = (vuln.get("VulnerabilityID"), vuln.get("PkgName"),
                   vuln.get("InstalledVersion"), cible)
            if cle in deja_vues:
                continue
            deja_vues.add(cle)
            ligne = (f"vulnerabilite {vuln.get('VulnerabilityID')} | CVSS {score:.1f} ({source}) "
                     f"| {vuln.get('Severity')} | {vuln.get('PkgName')} "
                     f"{vuln.get('InstalledVersion')} -> corrige en {vuln.get('FixedVersion')} | {cible}")
            if mode == "bloquant" or critique:
                bloquants.append(ligne)
            else:
                avertissements.append(ligne)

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

    if avertissements:
        print(f"{nom} : {len(avertissements)} vulnerabilite(s) CVSS >= {seuil:.1f} corrigeable(s) "
              f"- mode mesure, NON bloquant")
        for ligne in avertissements:
            print(f"  [avertissement] {ligne}")

    if not bloquants:
        print(f"{nom} : aucun probleme bloquant (seuil CVSS {seuil:.1f}, mode {mode})")
        return 0

    print(f"{nom} : {len(bloquants)} probleme(s) bloquant(s) (seuil CVSS {seuil:.1f}, mode {mode})")
    for ligne in bloquants:
        print(f"  {ligne}")
    return 1


if __name__ == "__main__":
    sys.exit(main())
