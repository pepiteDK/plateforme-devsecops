#!/usr/bin/env python3
"""Verification du Quality Gate SonarQube sans webhook.

Apres une analyse, le scanner ecrit un fichier report-task.txt qui contient
l'adresse de la tache de traitement cote SonarQube (ceTaskUrl). Ce script :
  1. interroge cette tache jusqu'a la fin du traitement de l'analyse ;
  2. demande le verdict du Quality Gate de CETTE analyse (analysisId) ;
  3. se termine en erreur (code 1) si le Quality Gate n'est pas OK.

C'est Jenkins qui interroge SonarQube : aucun webhook n'est necessaire, et la
protection de SonarQube contre les webhooks vers le reseau interne
(sonar.validateWebhooks) reste activee.

Utilisation (dans withSonarQubeEnv, qui fournit SONAR_AUTH_TOKEN) :
    python3 ci/quality_gate.py <chemin/report-task.txt> [delai_max_secondes]

Bibliotheque standard uniquement : rien a installer. Le token est transmis
dans un en-tete HTTP, jamais en argument de commande ni dans les journaux.
"""

import base64
import json
import os
import sys
import time
import urllib.parse
import urllib.request

INTERVALLE = 5  # secondes entre deux interrogations


def lire_rapport(chemin):
    proprietes = {}
    with open(chemin, encoding="utf-8") as f:
        for ligne in f:
            if "=" in ligne:
                cle, valeur = ligne.strip().split("=", 1)
                proprietes[cle] = valeur
    return proprietes


def appel_api(url, token):
    requete = urllib.request.Request(url)
    identifiants = base64.b64encode(f"{token}:".encode()).decode()
    requete.add_header("Authorization", f"Basic {identifiants}")
    with urllib.request.urlopen(requete, timeout=30) as reponse:
        return json.load(reponse)


def main():
    if len(sys.argv) < 2:
        print("Usage : quality_gate.py <report-task.txt> [delai_max_secondes]")
        return 2

    chemin, delai_max = sys.argv[1], int(sys.argv[2]) if len(sys.argv) > 2 else 600
    token = os.environ.get("SONAR_AUTH_TOKEN")
    if not token:
        print("SONAR_AUTH_TOKEN absent : appeler ce script dans withSonarQubeEnv.")
        return 2
    if not os.path.isfile(chemin):
        print(f"Rapport d'analyse introuvable : {chemin}")
        return 1

    rapport = lire_rapport(chemin)
    projet = rapport.get("projectKey", "?")
    print(f"Projet {projet} : attente du traitement de l'analyse par SonarQube")

    # 1. Attente de la fin du traitement de l'analyse
    fin = time.time() + delai_max
    while True:
        tache = appel_api(rapport["ceTaskUrl"], token)["task"]
        statut = tache["status"]
        print(f"  tache {tache['id']} : {statut}")
        if statut == "SUCCESS":
            break
        if statut in ("FAILED", "CANCELED"):
            print(f"Le traitement de l'analyse a echoue : {tache.get('errorMessage', statut)}")
            return 1
        if time.time() > fin:
            print(f"Delai de {delai_max} s depasse : analyse toujours en statut {statut}")
            return 1
        time.sleep(INTERVALLE)

    # 2. Verdict du Quality Gate pour cette analyse precise
    url_qg = (rapport["serverUrl"].rstrip("/") + "/api/qualitygates/project_status?"
              + urllib.parse.urlencode({"analysisId": tache["analysisId"]}))
    verdict = appel_api(url_qg, token)["projectStatus"]
    statut_qg = verdict["status"]
    print(f"Quality Gate du projet {projet} : {statut_qg}")
    for condition in verdict.get("conditions", []):
        if condition.get("status") != "OK":
            print(f"  condition non respectee : {condition.get('metricKey')} = "
                  f"{condition.get('actualValue')} (seuil {condition.get('comparator')} "
                  f"{condition.get('errorThreshold')})")
    if rapport.get("dashboardUrl"):
        print(f"Details : {rapport['dashboardUrl']}")

    return 0 if statut_qg == "OK" else 1


if __name__ == "__main__":
    sys.exit(main())
