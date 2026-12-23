#!/usr/bin/env bash
# =============================================================================
# Secret de telechargement des images (imagePullSecret) dans les 2 namespaces
# =============================================================================
# A lancer sur venus avec l'utilisateur ops120804 (administrateur du cluster),
# une fois, apres installer-registre.sh. Le mot de passe du compte « cluster »
# du registre est saisi au clavier et transmis a kubectl par l'entree standard
# (jamais sur la ligne de commande, jamais dans un fichier).
# Jenkins n'a aucun droit sur les Secrets : c'est l'administrateur qui cree
# celui-ci ; le chart Helm se contente d'y faire reference par son nom.
set -euo pipefail

REG="192.168.122.1:5000"
NOM="registre-boutique"

read -rsp "Mot de passe du compte « cluster » du registre : " MDP; echo
AUTH=$(printf 'cluster:%s' "$MDP" | base64 -w0)
unset MDP
JSON=$(printf '{"auths":{"%s":{"auth":"%s"}}}' "$REG" "$AUTH")
unset AUTH

for ns in boutique-preprod boutique-prod; do
  printf '%s' "$JSON" | kubectl create secret generic "$NOM" -n "$ns" \
      --type=kubernetes.io/dockerconfigjson \
      --from-file=.dockerconfigjson=/dev/stdin \
      --dry-run=client -o yaml | kubectl apply -f -
done
unset JSON
for ns in boutique-preprod boutique-prod; do kubectl get secret "$NOM" -n "$ns" --no-headers; done
