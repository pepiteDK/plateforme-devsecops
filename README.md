# Plateforme DevSecOps sécurisée — Online Boutique

## Présentation du projet

Ce projet consiste à adapter l'application **Online Boutique**, initialement développée par Google, afin de concevoir et de mettre en œuvre une plateforme DevSecOps locale dédiée à l'automatisation et à la sécurisation du déploiement d'applications conteneurisées.

Online Boutique est une application web de commerce électronique qui permet aux utilisateurs de parcourir un catalogue de produits, d'ajouter des articles à leur panier et de simuler une commande.

L'application repose sur une architecture distribuée composée de 11 microservices développés dans différents langages et communiquant entre eux à l'aide de gRPC.

## Objectifs du projet

L'objectif principal est de mettre en place une chaîne DevSecOps permettant d'intégrer des contrôles de qualité et de sécurité tout au long du processus de déploiement.

Les objectifs spécifiques sont les suivants :

- Conteneuriser les différents microservices avec Docker.
- Automatiser les étapes d'intégration et de déploiement avec Jenkins.
- Analyser la qualité du code source avec SonarQube.
- Détecter les vulnérabilités des images conteneurisées avec Trivy.
- Centraliser les images Docker dans un registre privé local.
- Déployer les applications sur un cluster Kubernetes local.
- Renforcer la sécurité des ressources et des déploiements Kubernetes.

## Architecture de l'application

Online Boutique est composée de 11 microservices :

| Microservice | Langage | Rôle |
|---|---|---|
| [frontend](src/frontend) | Go | Expose l'interface web de l'application. |
| [cartservice](src/cartservice) | C# | Gère le panier des utilisateurs avec Redis. |
| [productcatalogservice](src/productcatalogservice) | Go | Fournit le catalogue des produits et permet leur recherche. |
| [currencyservice](src/currencyservice) | Node.js | Effectue les conversions de devises. |
| [paymentservice](src/paymentservice) | Node.js | Simule le traitement des paiements. |
| [shippingservice](src/shippingservice) | Go | Calcule les frais de livraison et simule l'expédition. |
| [emailservice](src/emailservice) | Python | Simule l'envoi des confirmations de commande. |
| [checkoutservice](src/checkoutservice) | Go | Coordonne le processus de commande. |
| [recommendationservice](src/recommendationservice) | Python | Propose des produits en fonction du panier. |
| [adservice](src/adservice) | Java | Fournit des publicités contextuelles. |
| [loadgenerator](src/loadgenerator) | Python / Locust | Génère du trafic pour simuler le comportement des utilisateurs. |

Redis est également utilisé pour le stockage des paniers.

Le diagramme ci-dessous présente l'architecture fonctionnelle de l'application.

![Architecture des microservices](docs/img/architecture-diagram.png)

Les descriptions Protocol Buffers sont disponibles dans le répertoire [protos](protos).

## Architecture de l'infrastructure DevSecOps

L'infrastructure est hébergée sur une machine physique, **venus** (RHEL 9, 8 CPU, 15 Go de mémoire), qui exécute les outils DevSecOps dans des conteneurs Docker et le cluster Kubernetes dans des machines virtuelles (KVM/libvirt).

| Machine | Rôle | Composants |
|---|---|---|
| venus (hôte) | Intégration, sécurité, registre | Jenkins, SonarQube et PostgreSQL, Trivy, OWASP ZAP, registre d'images privé (Docker Registry) |
| `k8scn0` | Control plane Kubernetes | API, planificateur, etcd, Calico, MetalLB |
| `k8swn2` | Worker **préproduction** | namespace `boutique-preprod` (label et marque `environnement=preprod`) |
| `k8swn0`, `k8swn1` | Workers **production** | namespace `boutique-prod` (label `environnement=prod`) |

| Réseau | Plage | Usage |
|---|---|---|
| Administration (`virbr0`) | `192.168.122.0/24` | SSH, API Kubernetes, registre privé (`192.168.122.1:5000`) |
| Cluster (`virbr1`) | `10.0.0.0/24` | trafic Kubernetes, tunnel IP-in-IP de Calico, adresses MetalLB (`10.0.0.100`–`10.0.0.120`) |

Kubernetes 1.36 (kubeadm, containerd), réseau Calico (IP-in-IP), répartiteur de charge MetalLB (mode L2), Pod Security « restricted » sur les namespaces de l'application.

## Chaîne DevSecOps

```text
push sur main
  └─► CI (Jenkinsfile)
        scans du dépôt (IaC, secrets, dépendances) → tests unitaires et d'intégration
        → SonarQube (Quality Gates) → construction des images → Trivy (seuil CVSS 4.0, bloquant)
        → publication dans le registre privé
        └─► CD (Jenkinsfile.cd), déclenché automatiquement avec le tag du build
              préparation → déploiement en préproduction → test de fumée → DAST (OWASP ZAP)
```

### Pipeline CI — `Jenkinsfile`

| Étape | Outil | Rôle |
|---|---|---|
| Scan du dépôt | Trivy (fs) | mauvaises configurations IaC, secrets, dépendances vulnérables |
| Tests | Go, .NET, Node.js, Python, Gradle | tests unitaires et d'intégration des 11 services |
| Qualité | SonarQube | analyse statique, deux Quality Gates bloquants |
| Images | Docker | construction des 11 images (`<build>-<commit>`) |
| Sécurité des images | Trivy | verrou : toute vulnérabilité corrigeable de score CVSS ≥ 4.0 bloque ; exceptions justifiées et datées dans `.trivyignore.yaml` |
| Publication | Docker Registry | images poussées dans `192.168.122.1:5000/boutique` (HTTPS, authentification) |
| Enchaînement | Jenkins | sur `main` uniquement : lancement du CD avec le tag du build |

### Pipeline CD — `Jenkinsfile.cd`

| Étape | Rôle |
|---|---|
| Préparation | version (tag reçu du CI, ou dernier tag publié), rendu des manifestes (`release/` + surcouche `deploy/preprod`), présence des 11 images dans le registre |
| Déploiement en préproduction | test à blanc par le cluster (Pod Security, droits), `kubectl apply`, attente des 12 services |
| Test de fumée | santé, page d'accueil et fiche produit, par l'adresse MetalLB |
| DAST | OWASP ZAP, scan passif (baseline) ; rapports HTML/JSON/Markdown en artefacts |

Le scan **actif** de ZAP (attaques : injections, XSS, XXE, Log4Shell…) est lancé manuellement chaque semaine sur la préproduction.

## Déploiement

### Préproduction (automatique)

Un build vert du CI sur `main` déploie automatiquement la préproduction. Pour la redéployer à la main, ou revenir à une version précédente : job **Plateforme-DevSecOps-CD** → **Lancer un build avec des paramètres** → `IMAGE_TAG` (vide = dernière version publiée).

Sans Jenkins, depuis venus (administrateur du cluster) :

```bash
kubectl apply -n boutique-preprod -f cd-rapports/manifestes-preprod.yaml
```

### Vérifier la préproduction

```bash
kubectl get pods -n boutique-preprod -o wide        # 12 pods en 1/1 Running sur k8swn2
kubectl get svc frontend-external -n boutique-preprod   # adresse MetalLB (EXTERNAL-IP)
curl -s -o /dev/null -w '%{http_code}\n' http://10.0.0.100/   # 200
```

La boutique est accessible depuis venus sur **http://10.0.0.100**.

### Production (à venir)

La production sera déployée après validation humaine, sur les nœuds `k8swn0` et `k8swn1`, dans le namespace `boutique-prod` (déjà créé). Vérification :

```bash
kubectl get pods -n boutique-prod -o wide           # pods sur k8swn0 et k8swn1
kubectl get svc frontend-external -n boutique-prod
```

## Technologies utilisées

| Domaine | Technologies |
|---|---|
| Gestion du code source | Git, GitHub |
| Automatisation CI/CD | Jenkins |
| Conteneurisation | Docker |
| Analyse de qualité (SAST) | SonarQube |
| Analyse de vulnérabilités (SCA, IaC, images) | Trivy |
| Analyse dynamique (DAST) | OWASP ZAP |
| Registre d'images | Docker Registry (privé, HTTPS) |
| Orchestration | Kubernetes (kubeadm), Calico, MetalLB |
| Gestion des manifestes | Kustomize |

## Organisation du dépôt

```text
plateforme-devsecops/
├── Jenkinsfile              # Pipeline CI
├── Jenkinsfile.cd           # Pipeline CD
├── .trivyignore.yaml        # Exceptions Trivy justifiées et datées
├── ci/                      # Scripts des verrous (Trivy, Quality Gate) et des accès au cluster
├── cluster/                 # Configuration du cluster : namespaces, RBAC, pare-feu,
│   ├── registre/            #   registre privé
│   └── metallb/             #   répartiteur de charge
├── release/                 # Manifestes de l'application (projet d'origine, images du registre privé)
├── deploy/preprod/          # Surcouche Kustomize de la préproduction
├── cd-rapports/             # Manifestes de la préproduction prêts à déployer
├── helm-chart/              # Chart Helm du projet d'origine (référence)
├── kubernetes-manifests/    # Manifestes d'origine, un fichier par service (référence)
├── kustomize/               # Configuration Kustomize d'origine (référence)
├── protos/                  # Descriptions Protocol Buffers
├── src/                     # Code source et tests des 11 microservices
└── docs/                    # Documentation
```

Les rapports des pipelines (Trivy, ZAP, manifestes déployés) ne sont pas versionnés : ils sont archivés par Jenkins avec chaque build (onglet **Artefacts**).

## Documentation

- [Guide de développement](docs/development-guide.md)
- [Objectif du projet](docs/purpose.md)
- [Exigences du projet](docs/product-requirements.md)
- [Configuration Kustomize](kustomize/README.md)
- [Ajout d'un microservice](docs/adding-new-microservice.md)
- [Configuration du cluster](cluster/README.md)
- [Registre privé](cluster/registre/README.md)
- [MetalLB](cluster/metallb/README.md)
- [Workflows GitHub Actions](.github/workflows/README.md)

## Captures d'écran

| Page d'accueil | Écran de commande |
|---|---|
| ![Page d'accueil](docs/img/online-boutique-frontend-1.png) | ![Écran de commande](docs/img/online-boutique-frontend-2.png) |

## Origine du projet

Ce projet est une adaptation du dépôt [GoogleCloudPlatform/microservices-demo](https://github.com/GoogleCloudPlatform/microservices-demo).

Les composants liés aux services cloud et aux solutions de déploiement non retenues ont été écartés afin de privilégier une infrastructure locale et une démarche DevSecOps centrée sur la qualité, la sécurité et l'automatisation.
