#!/usr/bin/env bash
# =============================================================================
# Fait confiance au registre prive sur un noeud du cluster
# =============================================================================
# A lancer sur venus, avec l'utilisateur ops120804, une fois par noeud :
#   cluster/registre/configurer-noeud.sh 192.168.122.22     (k8swn2)
#   cluster/registre/configurer-noeud.sh 192.168.122.20     (k8swn0)
#   cluster/registre/configurer-noeud.sh 192.168.122.21     (k8swn1)
#
# Ajoute le certificat de l'autorite interne aux certificats de confiance du
# systeme du noeud (RHEL : /etc/pki/ca-trust), puis redemarre containerd pour
# qu'il le prenne en compte. Les conteneurs en cours ne sont pas interrompus.
# Demande le mot de passe SSH, puis celui de root du noeud.
set -euo pipefail

NOEUD="${1:?Usage : $0 <adresse du noeud, ex. 192.168.122.22>}"
CA="/var/lib/registre-boutique/certs/ca.crt"
[ -r "$CA" ] || { echo "Certificat introuvable : $CA (installer-registre.sh a-t-il ete lance ?)" >&2; exit 1; }

scp -q "$CA" "ops120804@${NOEUD}:/tmp/ca-registre-boutique.crt"
ssh -t "ops120804@${NOEUD}" 'su -c "
  install -m 644 /tmp/ca-registre-boutique.crt /etc/pki/ca-trust/source/anchors/ca-registre-boutique.crt &&
  rm -f /tmp/ca-registre-boutique.crt &&
  update-ca-trust &&
  systemctl restart containerd &&
  echo \"--- \$(hostname) : autorite interne installee, containerd redemarre\" &&
  curl -s -o /dev/null -w \"--- \$(hostname) -> https://192.168.122.1:5000/v2/ : %{http_code} (401 attendu)\n\" https://192.168.122.1:5000/v2/
"'
