# Configuration du cluster pour le pipeline CD

Fichiers a appliquer une fois par un administrateur du cluster (sur venus,
utilisateur `ops120804`) :

| Fichier | Contenu |
|---|---|
| `namespaces.yaml` | namespaces `boutique-preprod` et `boutique-prod`, avec Pod Security Admission au niveau `restricted` |
| `rbac-jenkins.yaml` | comptes de service `jenkins-preprod` et `jenkins-prod`, chacun limite a son namespace (moindre privilege) |

```bash
kubectl apply -f cluster/namespaces.yaml
kubectl apply -f cluster/rbac-jenkins.yaml
ci/generer-kubeconfig.sh preprod   # -> kubeconfig-preprod (secret)
ci/generer-kubeconfig.sh prod      # -> kubeconfig-prod (secret)
```

Les deux fichiers `kubeconfig-*` sont televerses dans Jenkins (identifiants de type
« Secret file », ID `kubeconfig-preprod` et `kubeconfig-prod`) puis supprimes de venus.

Preparation des noeuds (deja faite) :

```bash
kubectl label node k8swn2 environnement=preprod
kubectl label node k8swn0 k8swn1 environnement=prod
kubectl taint node k8swn2 environnement=preprod:NoSchedule
```

## Pare-feu des noeuds (firewalld, zone public)

A appliquer en root sur **chaque** noeud (`k8scn0`, `k8swn2`, et `k8swn0`/`k8swn1`
quand ils sont rallumes) :

```bash
firewall-cmd --permanent --zone=trusted --add-source=172.16.0.0/16   # pods (Calico)
firewall-cmd --permanent --zone=trusted --add-source=10.96.0.0/12    # Services
firewall-cmd --permanent --zone=trusted --add-source=10.0.0.1/32     # venus seul
firewall-cmd --permanent --add-rich-rule='rule protocol value="4" accept'   # tunnel IP-in-IP de Calico
firewall-cmd --permanent --add-port=7946/tcp --add-port=7946/udp     # speakers MetalLB
firewall-cmd --reload
```

| Regle | Sans elle |
|---|---|
| sources pods et Services | CoreDNS injoignable (« no route to host » vers 10.96.0.1) |
| source `10.0.0.1/32` | venus ne joint ni les NodePorts ni les adresses MetalLB |
| protocole IP n° 4 | pas de communication entre pods de noeuds differents (Calico utilise IP-in-IP : `ip route` montre `dev tunl0 proto bird`) ; `ipencap` est inconnu de `/etc/protocols` sur ces VM, d'ou la regle par numero |
| port 7946 | les speakers MetalLB ne se coordonnent pas |
