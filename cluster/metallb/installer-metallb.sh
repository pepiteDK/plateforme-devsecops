#!/usr/bin/env bash
# =============================================================================
# Installation de MetalLB (repartiteur de charge pour cluster sans cloud)
# =============================================================================
# A lancer sur venus avec l'utilisateur ops120804 (administrateur du cluster).
# Relancable sans risque (kubectl apply / patch sont idempotents).
set -euo pipefail

VERSION="v0.16.2"   # version stable figee (jamais la branche de developpement)
DOSSIER="$(cd "$(dirname "$0")" && pwd)"

echo "--- 1. MetalLB ${VERSION} (manifeste native : controller + speakers)"
kubectl apply -f "https://raw.githubusercontent.com/metallb/metallb/${VERSION}/config/manifests/metallb-native.yaml"

# Tous les noeuds actifs portent une marque (taint) : control-plane sur k8scn0,
# environnement=preprod sur k8swn2. Le speaker tolere celle du control plane,
# mais pas le controller : sans cette tolerance il reste Pending, et le speaker
# attend indefiniment le secret « memberlist » que le controller doit creer.
echo "--- 2. Tolerance control-plane pour le controller"
kubectl patch deploy controller -n metallb-system -p \
  '{"spec":{"template":{"spec":{"tolerations":[{"key":"node-role.kubernetes.io/control-plane","operator":"Exists","effect":"NoSchedule"}]}}}}'

echo "--- 3. Attente des pods"
kubectl rollout status deploy/controller -n metallb-system --timeout=180s
kubectl rollout status ds/speaker -n metallb-system --timeout=180s

# Le webhook de validation est porte par le controller : la configuration ne
# peut etre appliquee qu'une fois le controller pret.
echo "--- 4. Plage d'adresses et annonce L2"
kubectl apply -f "$DOSSIER/adresses.yaml"

kubectl get pods -n metallb-system -o wide
kubectl get ipaddresspool,l2advertisement -n metallb-system
