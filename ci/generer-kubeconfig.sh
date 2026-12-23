#!/usr/bin/env bash
# =============================================================================
# Genere le kubeconfig limite d'un compte de service Jenkins (preprod ou prod).
# =============================================================================
# A lancer UNE FOIS par environnement, sur venus, avec un compte administrateur
# du cluster (ops120804), apres « kubectl apply -f cluster/ ».
#
#   ci/generer-kubeconfig.sh preprod     -> kubeconfig-preprod
#   ci/generer-kubeconfig.sh prod        -> kubeconfig-prod
#
# Le fichier produit est un SECRET : le televerser dans Jenkins (identifiant de
# type « Secret file », ID kubeconfig-preprod ou kubeconfig-prod), puis le
# supprimer de venus. Ne jamais l'ajouter au depot Git.
set -euo pipefail

ENV="${1:?Usage : $0 preprod|prod}"
case "$ENV" in preprod|prod) ;; *) echo "Environnement inconnu : $ENV" >&2; exit 2 ;; esac

NS="boutique-${ENV}"
SA="jenkins-${ENV}"
SECRET="${SA}-jeton"
SORTIE="kubeconfig-${ENV}"
# Adresse de l'API du cluster, telle que la connait le kubeconfig administrateur
SERVEUR=$(kubectl config view --minify -o jsonpath='{.clusters[0].cluster.server}')

# Attendre que Kubernetes ait rempli le jeton du compte de service
for i in $(seq 1 20); do
  JETON=$(kubectl -n "$NS" get secret "$SECRET" -o jsonpath='{.data.token}' 2>/dev/null || true)
  [ -n "$JETON" ] && break
  sleep 1
done
[ -n "$JETON" ] || { echo "Jeton introuvable : kubectl apply -f cluster/ a-t-il ete fait ?" >&2; exit 1; }
CA=$(kubectl -n "$NS" get secret "$SECRET" -o jsonpath='{.data.ca\.crt}')

umask 077   # fichier lisible par son seul proprietaire
cat > "$SORTIE" <<KUBECONFIG
apiVersion: v1
kind: Config
clusters:
  - name: cluster-boutique
    cluster:
      server: ${SERVEUR}
      certificate-authority-data: ${CA}
users:
  - name: ${SA}
    user:
      token: $(echo "$JETON" | base64 -d)
contexts:
  - name: ${SA}@${NS}
    context:
      cluster: cluster-boutique
      user: ${SA}
      namespace: ${NS}
current-context: ${SA}@${NS}
KUBECONFIG

echo "Fichier ${SORTIE} cree (droits 600) pour ${SA} dans ${NS}, API ${SERVEUR}."
echo "Verification des droits :"
echo "  deploiement dans ${NS} : $(kubectl --kubeconfig "$SORTIE" auth can-i create deployments -n "$NS")"
echo "  lecture de kube-system : $(kubectl --kubeconfig "$SORTIE" auth can-i list pods -n kube-system)"
echo "  lecture des secrets    : $(kubectl --kubeconfig "$SORTIE" auth can-i get secrets -n "$NS")"
