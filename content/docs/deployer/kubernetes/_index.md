---
title: "VIII.2 Kubernetes"
bookCollapseSection: true
weight: 2
---

# Chapitre VIII.2 — Kubernetes

Le chapitre VIII.1 a mis chaque service dans une image. Il reste à les faire
tourner ensemble ailleurs que sur un poste : à les démarrer, les redémarrer
quand ils tombent, leur donner leur configuration et leurs secrets, et
ouvrir une porte d'entrée. C'est le travail de Kubernetes.

Ce chapitre déploie le système complet dans le cluster minikube du livre
(profil `ddd-demystified`). Les manifestes sont dans
[`exemples/kubernetes`](https://github.com/laurentpoirierfr/ddd-demystified/tree/main/exemples/kubernetes),
assemblés par **Kustomize**. **Traefik** sert d'entrée.

![Le système dans le cluster : le navigateur et les partenaires joignent Traefik par port-forward ; Traefik sert keycloak.localhost, espace.localhost et api.localhost, ce dernier après la vérification du jeton par la passerelle ; dans l'espace de noms assurance, le BFF appelle le menu et les API par leurs sidecars, les workers échangent par Redpanda et NATS, chaque contexte a sa base ; CoreDNS mène les noms en .localhost à Traefik.](systeme.svg)

## Le fil rouge : Mme Martin, dans le cluster

Le même parcours que sur le poste : Mme Martin se connecte à son espace et
voit son contrat H-1042, souscrit par M. Lefebvre. Mais douze déploiements
tournent maintenant à sa place. Chacun peut tomber, recevoir une mauvaise
configuration, ou ne pas trouver les autres.

| Situation | Ce qui peut mal tourner |
|---|---|
| Un pod de l'API disparaît | les appels échouent jusqu'à ce que quelqu'un le relance |
| PostgreSQL s'arrête | l'API reçoit des appels qu'elle ne peut pas servir |
| On change une valeur de configuration | les pods gardent l'ancienne, tant qu'on ne les redémarre pas |
| Les secrets sont dans les manifestes | ils sont dans le dépôt, et dans son historique pour toujours |
| Keycloak a deux adresses, une pour le navigateur, une pour les pods | les jetons ont un émetteur que les services ne reconnaissent pas |

Résultats clés des démonstrations (minikube 1.39, Kubernetes 1.37, Traefik
3.8, sur une seule machine) :

| Mesure | Résultat |
|---|---|
| Déploiements du système | 12, tous prêts |
| Un pod de l'API supprimé | remplacé et prêt en 2 s |
| PostgreSQL arrêté | 0 pod de l'API prêt, 0 redémarrage ; tout revient avec la base |
| Une valeur de configuration changée | les pods de Contrats remplacés, ceux de Sinistres inchangés |
| Secrets dans le dépôt | 0 fichier suivi par git |
| Émetteur des jetons | le même vu du poste et vu d'un pod |
| API des partenaires sans jeton | 401, refusé par Traefik avant l'API |

## Plan du chapitre

1. [Les manifestes](manifestes/) : déploiements, services, sondes, le
   sidecar dans le pod, et l'utilisateur que le kubelet ne sait pas vérifier.
2. [La configuration et les secrets](configuration/) : Kustomize, une base
   et une variante, des noms tirés du contenu, des secrets hors du dépôt.
3. [L'entrée : Traefik](entree/) : une seule adresse pour Keycloak, les
   routes, l'API des partenaires derrière ForwardAuth.
