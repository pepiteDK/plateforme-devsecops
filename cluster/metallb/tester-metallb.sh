#!/usr/bin/env bash
# Test de bout en bout : Service LoadBalancer jetable (nginx), adresse attribuee,
# reponse HTTP depuis venus, puis suppression. A lancer avec ops120804.
set -euo pipefail
trap 'kubectl delete svc,deploy test-lb --ignore-not-found >/dev/null' EXIT

kubectl create deployment test-lb --image=nginx:1.29-alpine
kubectl patch deploy test-lb -p \
  '{"spec":{"template":{"spec":{"tolerations":[{"key":"node-role.kubernetes.io/control-plane","operator":"Exists","effect":"NoSchedule"}]}}}}'
kubectl rollout status deploy/test-lb --timeout=120s
kubectl expose deployment test-lb --port=80 --type=LoadBalancer
for i in $(seq 1 20); do
  IP=$(kubectl get svc test-lb -o jsonpath='{.status.loadBalancer.ingress[0].ip}')
  [ -n "$IP" ] && break; sleep 2
done
echo "Adresse attribuee par MetalLB : ${IP:-aucune}"
CODE=$(curl -s -m5 -o /dev/null -w '%{http_code}' "http://$IP" || true)
echo "Reponse HTTP : $CODE"
[ "$CODE" = "200" ] && echo "MetalLB : OK" || { echo "MetalLB : ECHEC (voir README, pare-feu des noeuds)"; exit 1; }
