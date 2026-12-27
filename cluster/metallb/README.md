# MetalLB : adresses IP pour les Services LoadBalancer

Sur un cluster sans fournisseur cloud, un Service `type: LoadBalancer` reste en
`<pending>` : personne ne lui donne d'adresse. MetalLB joue ce role : il prend
une adresse dans une plage reservee et l'annonce sur le reseau.

| Element | Valeur |
|---|---|
| Version | MetalLB `v0.16.2`, manifeste `metallb-native.yaml` (namespace `metallb-system`) |
| Mode | L2 : annonce ARP, interface `enp6s0` uniquement |
| Reseau | `k8s_cluster_network0`, `10.0.0.0/24`, NAT (bridge `virbr1` sur venus) |
| Plage | `10.0.0.100` a `10.0.0.120` (hors des noeuds `.2`-`.5` et du DHCP libvirt `.128`-`.254`) |
| Acces | depuis venus et les VM ; pas depuis la box (reseau en NAT) : le relais Nginx sur venus servira de point d'entree |

## Fichiers

| Fichier | Role |
|---|---|
| `installer-metallb.sh` | installe MetalLB, ajoute la tolerance du controller, applique la plage |
| `adresses.yaml` | `IPAddressPool` (plage) et `L2Advertisement` (annonce ARP sur `enp6s0`) |
| `tester-metallb.sh` | Service LoadBalancer jetable (nginx), test HTTP depuis venus, puis suppression |

## Installation

1. **Pare-feu des noeuds** (root, sur chaque noeud : `k8scn0`, `k8swn2`, et
   `k8swn0`/`k8swn1` quand ils sont rallumes) :
   ```bash
   firewall-cmd --permanent --add-port=7946/tcp --add-port=7946/udp   # echanges entre speakers
   firewall-cmd --permanent --zone=trusted --add-source=10.0.0.1/32   # venus seul (futur Nginx)
   firewall-cmd --permanent --add-rich-rule='rule protocol value="4" accept'   # tunnel IP-in-IP de Calico
   firewall-cmd --reload
   firewall-cmd --zone=trusted --list-sources   # attendu : 172.16.0.0/16 10.96.0.0/12 10.0.0.1/32
   ```
   Sans la seconde regle, le trafic de venus vers une adresse MetalLB (ou un
   NodePort) est rejete par firewalld au moment ou kube-proxy le redirige vers
   le pod (test : `curl` repond `000`). Seule l'adresse de venus est autorisee,
   pas tout le reseau `10.0.0.0/24` (dont les adresses du DHCP).
   La troisieme regle laisse passer le tunnel **IP-in-IP** de Calico (protocole
   IP n° 4, et non un port : `ip route` montre `dev tunl0 proto bird`). Sans elle,
   les pods de deux noeuds differents ne communiquent pas : une adresse MetalLB
   annoncee par `k8scn0` n'atteint pas un pod de `k8swn2`. Le nom `ipencap` est
   absent de `/etc/protocols` sur ces VM RHEL (`--add-protocol=ipencap` echoue
   en INVALID_PROTOCOL) : d'ou la regle par numero.
2. **MetalLB** (ops120804, sur venus) :
   ```bash
   cluster/metallb/installer-metallb.sh
   cluster/metallb/tester-metallb.sh     # attendu : Reponse HTTP : 200
   ```

## Problemes rencontres a l'installation (decembre 2026)

| Symptome | Cause | Correction |
|---|---|---|
| controller `Pending` (« untolerated taint ») | tous les noeuds actifs ont une marque ; le controller n'en tolere aucune | tolerance `control-plane` (etape 2 du script) |
| speaker `ContainerCreating` (« secret memberlist not found ») | le secret est cree par le controller, qui ne demarrait pas | idem |
| plage initiale `10.0.0.200`-`.250` abandonnee | incluse dans le DHCP de libvirt (`.128`-`.254`) | plage `.100`-`.120` |
| `curl` vers l'adresse MetalLB et le NodePort : `000` | firewalld du noeud rejette le trafic venant de venus | source de confiance `10.0.0.1/32` |
| boutique (pods sur `k8swn2`) : `000` par MetalLB et par le NodePort de `k8scn0`, `200` par le NodePort de `k8swn2` | firewalld rejette le tunnel IP-in-IP de Calico entre les noeuds (seul `4789/udp`, pour VXLAN, etait ouvert) | regle `protocol value="4" accept` sur chaque noeud |

Verifier la plage DHCP du reseau (root sur venus ; `virsh` sans root ne voit pas
les reseaux du systeme) : `virsh net-dumpxml k8s_cluster_network0 | grep range`.
