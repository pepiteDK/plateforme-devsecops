# Deployer Online Boutique en preproduction

Guide pour les membres du projet. Le deploiement passe par **Jenkins** :
personne n'a besoin d'identifiant du cluster ni du registre.

## 1. Ce qu'il faut

| Besoin | Comment l'obtenir |
|---|---|
| Un compte Jenkins | a demander a l'administrateur (D. KONTE) |
| Acces a Jenkins | depuis venus : `http://localhost:8080` |
| Un build CI vert | le pipeline CI publie les images dans le registre prive ; le CD ne deploie que des images publiees |

Les identifiants techniques (`registre`, `kubeconfig-preprod`) sont stockes
dans Jenkins et **ne sont jamais transmis** aux personnes : le pipeline les
utilise a votre place.

## 2. Deployer (methode normale : le pipeline)

1. Ouvrir le job **Plateforme-DevSecOps-CD**.
2. **Lancer un build avec des parametres** :
   - `IMAGE_TAG` **vide** : derniere version publiee par le CI ;
   - ou un tag precis (ex. `107-ccd94d87`, ligne « Tag des images : ... » du
     log d'un build CI vert) : pour deployer une version donnee, ou **revenir a
     une version precedente**.
3. Attendre les 3 stages au vert :

| Stage | Ce qu'il fait |
|---|---|
| Preparation | choisit la version, genere les manifestes, verifie que les 11 images sont dans le registre |
| Deploiement en preprod | test a blanc par le cluster (Pod Security, droits), deploiement, attente des 12 services |
| Test de fumee | sante, accueil et fiche produit de la boutique |

4. La boutique est sur **http://10.0.0.100** (adresse MetalLB), joignable
   depuis venus uniquement : la preprod n'est pas ouverte aux utilisateurs.

Les manifestes exacts deployes sont archives dans l'onglet **Artefacts** du
build (`cd-rapports/manifestes-preprod.yaml`).

## 3. D'ou viennent les fichiers

| Fichier | Origine | Role |
|---|---|---|
| `release/kubernetes-manifests.yaml` | dossier `release/` du projet d'origine (GoogleCloudPlatform/microservices-demo), images remplacees par celles du registre prive | les 12 services de la boutique |
| `deploy/preprod/kustomization.yaml` | ecrit pour ce projet | adaptations au cluster : namespace, secret du registre, seccomp (Pod Security), placement sur le noeud preprod, sonde de demarrage des services Python |
| `Jenkinsfile.cd` | ecrit pour ce projet | le pipeline de deploiement |
| `cd-rapports/` | **genere** par le pipeline a chaque build (pas dans le depot) | manifestes finaux = release + surcouche + tag choisi |

Pour voir ce qui serait deploye, sans rien deployer (n'importe quel poste avec
`kubectl`) :
```bash
kubectl kustomize --load-restrictor=LoadRestrictionsNone deploy/preprod
```

## 4. Modifier le deploiement

Ne jamais modifier le cluster a la main : toute modification passe par le
depot, puis par le pipeline.

1. Creer une branche, modifier `deploy/preprod/kustomization.yaml` (ou le code
   d'un service, qui passera par le CI).
2. Ouvrir une Pull Request : le CI la verifie (tests, SonarQube, Trivy).
3. Apres fusion dans `main`, relancer le CD.

## 5. En cas d'echec

| Stage en echec | Cause probable |
|---|---|
| Preparation : « Absentes du registre » | le tag ne vient pas d'un build CI vert |
| Deploiement : « provide credentials » | identifiant `kubeconfig-preprod` perime : a regenerer par l'administrateur (`ci/generer-kubeconfig.sh preprod`) |
| Deploiement : « Pod Security » | un manifeste ne respecte pas la politique « restricted » |
| Deploiement : pods `Pending` | ressources ou placement : voir les evenements affiches dans le log |
| Test de fumee | le frontend ne repond pas : voir les pods affiches au stage precedent |

Pour revenir a la version precedente : relancer le CD avec le tag de cette
version.
