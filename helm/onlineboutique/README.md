# Chart Helm `onlineboutique`

Chart de deploiement des 11 microservices d'Online Boutique (+ Redis), construit a
partir des manifestes de `kubernetes-manifests/`. Un seul chart sert a deux
environnements, sur le meme cluster, chacun sur ses propres noeuds
(etiquette `environnement`, noeud de preprod reserve par un taint) :

| Environnement | Namespace          | Fichier de valeurs    | Acces (NodePort)       | Generateur de trafic |
|---------------|--------------------|-----------------------|------------------------|----------------------|
| Preproduction | `boutique-preprod` | `values-preprod.yaml` | aucun (tunnel `kubectl port-forward`) | oui |
| Production    | `boutique-prod`    | `values-prod.yaml`    | `http://<noeud>:30081` | non                  |

## Organisation

```
helm/onlineboutique/
├── Chart.yaml               identite et version du chart
├── values.yaml              valeurs par defaut (services, ports, ressources, securite)
├── values-preprod.yaml      ce qui change en preproduction
├── values-prod.yaml         ce qui change en production
└── templates/
    ├── _helpers.tpl         etiquettes communes, nom des images
    ├── microservices.yaml   ServiceAccount + Deployment + Service pour chaque service
    ├── redis.yaml           base Redis du panier
    ├── frontend-external.yaml  acces exterieur a la boutique
    ├── loadgenerator.yaml   generateur de trafic Locust
    └── NOTES.txt            message affiche apres le deploiement
```

## Deploiement (fait par le pipeline CD)

Le tag des images est toujours celui produit et scanne par le pipeline CI :

```bash
helm upgrade --install boutique helm/onlineboutique \
  --namespace boutique-preprod --create-namespace \
  -f helm/onlineboutique/values-preprod.yaml \
  --set image.tag=<numero de build>-<commit> \
  --atomic --timeout 10m
```

`--atomic` : si un pod ne demarre pas dans le delai, Helm revient automatiquement a la
revision precedente. Historique et retour arriere manuel :

```bash
helm history boutique -n boutique-preprod
helm rollback boutique <revision> -n boutique-preprod
```

## Securite appliquee a tous les pods

- execution sans root (UID 1000, comme `USER 1000` dans les Dockerfiles) ;
- systeme de fichiers en lecture seule, aucune capacite Linux, pas d'elevation de privileges ;
- profil seccomp `RuntimeDefault` ;
- pas de jeton d'acces a l'API Kubernetes monte dans les pods ;
- limites de CPU et de memoire sur chaque conteneur ;
- images figees : tag du build CI pour les services, version precise pour Redis,
  digest pour busybox.

Le chart est analyse a chaque build par le stage « Scan IaC et secrets du depot »
(Trivy) : une mauvaise configuration HIGH ou CRITICAL bloque le pipeline.
