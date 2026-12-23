#!/usr/bin/env bash
# =============================================================================
# Installation du registre d'images prive (Docker Registry) sur venus
# =============================================================================
# A lancer EN ROOT sur venus, une seule fois (relancable sans risque).
#
# Le registre :
#   - tourne dans un conteneur Docker Compose (compose.yaml, image officielle
#     « registry »), comme SonarQube ; conteneur : registre-registre-1 ;
#   - ecoute UNIQUEMENT sur 192.168.122.1:5000 (reseau des VM du cluster) :
#     il n'est joignable ni depuis la box, ni depuis Internet ;
#   - chiffre les echanges (HTTPS) avec un certificat signe par une autorite de
#     certification INTERNE creee ici (reutilisable plus tard pour Nginx) ;
#   - exige un compte : « jenkins » (publication par le CI) et « cluster »
#     (telechargement par les noeuds). Les mots de passe sont saisis au clavier,
#     jamais ecrits dans un fichier en clair ni dans le depot.
set -euo pipefail

REG_IP="192.168.122.1"
REG_PORT="5000"
REG_ADDR="${REG_IP}:${REG_PORT}"
BASE="/var/lib/registre-boutique"
NOM="registre-boutique"
DEPOT_REGISTRE="$(cd "$(dirname "$0")" && pwd)"
IMAGE_REGISTRE="registry:3@sha256:5632e29d4a6e320ed59c1a137df0eb5180f5902d27f737f7ff0e337b5c4efa04"   # meme valeur que compose.yaml
IMAGE_HTPASSWD="httpd:2.4-alpine"

[ "$(id -u)" -eq 0 ] || { echo "A lancer en root (su -)." >&2; exit 1; }
ip -br addr | grep -q "${REG_IP}/" || {
  echo "L'adresse ${REG_IP} (virbr0) est absente : demarrer le reseau libvirt « default »." >&2; exit 1; }

mkdir -p "$BASE"/{ca,certs,auth,donnees}
chmod 700 "$BASE/ca" "$BASE/auth"
cd "$BASE"

# --- 1. Autorite de certification interne (creee une seule fois) -------------
if [ ! -f ca/ca.key ]; then
  echo "--- Creation de l'autorite de certification interne"
  openssl genrsa -out ca/ca.key 4096 2>/dev/null
  openssl req -x509 -new -nodes -key ca/ca.key -sha256 -days 3650 \
    -subj "/O=Plateforme DevSecOps TDSI/CN=Autorite de certification interne" \
    -out ca/ca.crt
  chmod 600 ca/ca.key
fi
# Le certificat de l'autorite est public : il sera installe sur les noeuds
cp ca/ca.crt certs/ca.crt

# --- 2. Certificat du registre, signe par l'autorite interne -----------------
echo "--- Certificat HTTPS du registre (${REG_ADDR})"
cat > certs/registre.cnf <<EOF
[req]
distinguished_name = dn
[dn]
[v3]
basicConstraints = CA:FALSE
keyUsage = digitalSignature, keyEncipherment
extendedKeyUsage = serverAuth
subjectAltName = IP:${REG_IP}, IP:10.0.0.1, DNS:registre.boutique.home.arpa
EOF
openssl req -new -newkey rsa:2048 -nodes -keyout certs/registre.key \
  -subj "/O=Plateforme DevSecOps TDSI/CN=${REG_IP}" -out certs/registre.csr 2>/dev/null
openssl x509 -req -in certs/registre.csr -CA ca/ca.crt -CAkey ca/ca.key -CAcreateserial \
  -out certs/registre.crt -days 825 -sha256 -extfile certs/registre.cnf -extensions v3 2>/dev/null
chmod 600 certs/registre.key
rm -f certs/registre.csr

# venus fait confiance au registre (Docker de venus, utilise par Jenkins pour publier)
mkdir -p "/etc/docker/certs.d/${REG_ADDR}"
cp ca/ca.crt "/etc/docker/certs.d/${REG_ADDR}/ca.crt"

# --- 3. Comptes du registre (mots de passe saisis au clavier) ----------------
if [ ! -s auth/htpasswd ]; then
  echo "--- Comptes du registre"
  for compte in jenkins cluster; do
    while :; do
      read -rsp "Mot de passe a choisir pour le compte « ${compte} » (12 caracteres min.) : " MDP; echo
      [ ${#MDP} -ge 12 ] || { echo "Trop court (${#MDP} caracteres), recommence."; continue; }
      read -rsp "Confirme le mot de passe : " MDP2; echo
      [ "$MDP" = "$MDP2" ] && break
      echo "Les deux saisies different, recommence."
    done
    unset MDP2
    printf '%s' "$MDP" | docker run --rm -i "$IMAGE_HTPASSWD" htpasswd -Bin "$compte" >> auth/htpasswd
    unset MDP
  done
  chmod 600 auth/htpasswd
else
  echo "--- Comptes deja crees (auth/htpasswd) : inchanges"
fi

# --- 4. Pare-feu de venus : port 5000 ouvert au seul reseau des VM ----------
if systemctl is-active --quiet firewalld; then
  echo "--- Pare-feu : port ${REG_PORT}/tcp dans la zone libvirt (reseau des VM)"
  firewall-cmd --permanent --zone=libvirt --add-port="${REG_PORT}/tcp" >/dev/null
  firewall-cmd --reload >/dev/null
fi

# --- 5. Lancement du registre avec Docker Compose (comme SonarQube) -------
echo "--- Demarrage du registre (docker compose, projet « registre »)"
docker rm -f "$NOM" >/dev/null 2>&1 || true      # ancien conteneur eventuel
docker compose -p registre -f "$DEPOT_REGISTRE/compose.yaml" up -d

sleep 3
CODE=$(curl -s -o /dev/null -w '%{http_code}' --cacert ca/ca.crt "https://${REG_ADDR}/v2/" || true)
echo "--- Verification : https://${REG_ADDR}/v2/ repond ${CODE} (401 attendu = HTTPS OK, authentification exigee)"
echo "--- Image du registre : $(docker image inspect --format '{{index .RepoDigests 0}}' "$IMAGE_REGISTRE")"
echo "--- Certificat de l'autorite a installer sur les noeuds : ${BASE}/certs/ca.crt"
