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
