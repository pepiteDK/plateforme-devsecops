# Registre d'images prive (Docker Registry)

Les images validees par le pipeline CI sont publiees dans un registre prive
heberge sur venus, et telechargees par les noeuds du cluster. Aucune image ne
sort de l'infrastructure (pas de Docker Hub).

| Element | Valeur |
|---|---|
| Adresse | `https://192.168.122.1:5000` (reseau des VM uniquement) |
| Conteneur | `registre-registre-1`, lance par Docker Compose (`cluster/registre/compose.yaml`, image officielle `registry:3`), comme SonarQube |
| Donnees | `/var/lib/registre-boutique/donnees` |
| HTTPS | certificat signe par l'autorite de certification interne (`/var/lib/registre-boutique/ca`) |
| Comptes | `jenkins` (publication par le CI), `cluster` (telechargement par les noeuds) |
| Images | `192.168.122.1:5000/boutique/<service>:<tag du build CI>` |

## Installation (une fois)

```bash
# 1. En root sur venus : registre, autorite interne, comptes, pare-feu
cluster/registre/installer-registre.sh

# 2. En ops120804 sur venus : confiance des noeuds dans l'autorite interne
cluster/registre/configurer-noeud.sh 192.168.122.22   # k8swn2 (preprod)
cluster/registre/configurer-noeud.sh 192.168.122.20   # k8swn0 (prod)
cluster/registre/configurer-noeud.sh 192.168.122.21   # k8swn1 (prod)

# 3. En ops120804 : secret de telechargement dans les 2 namespaces
cluster/registre/creer-secret-pull.sh
```

Puis, dans Jenkins : identifiant « Nom d'utilisateur et mot de passe », ID `registre`,
utilisateur `jenkins`, mot de passe choisi a l'etape 1.

## Limites (a citer dans le memoire)

- Docker Registry ne gere pas de droits par compte : `cluster` pourrait aussi
  publier. Un registre comme Harbor ajoute des droits par projet, une interface
  et un scan integre, mais demande 2 a 4 Go de memoire, indisponibles sur venus.
- Le registre depend du reseau libvirt `default` (adresse 192.168.122.1).
