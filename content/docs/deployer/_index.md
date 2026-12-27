---
title: "VIII. Déployer"
bookCollapseSection: true
weight: 8
---

# Partie VIII — Déployer

L'application dans Kubernetes : images, manifestes, dépendances, sécurité du
cluster, observabilité, livraison continue, et l'évolution du domaine.

1. **VIII.1** [Les images](images/) : l'image naïve et l'image en deux
   étapes ; les sept images du système, sans configuration, chargées dans
   minikube ; des images reproductibles.
2. **VIII.2** [Kubernetes](kubernetes/) : les manifestes, les sondes et le
   sidecar dans le pod ; Kustomize, la configuration et les secrets ;
   Traefik, une seule adresse pour Keycloak, ForwardAuth.
3. **VIII.3** [Les dépendances dans le cluster](dependances/) : des
   volumes persistants ; un propriétaire et un service par contexte, le
   coffre à part ; les sessions du BFF dans Valkey.
4. **VIII.4** [Sécuriser le cluster](securite/) : les politiques réseau,
   les bus fermés par des comptes, Pod Security, les Secrets chiffrés.
5. **VIII.5** [L'observabilité](observabilite/) : le collecteur et Jaeger,
   une trace de l'écran au règlement, sans donnée personnelle.
6. **VIII.6** [La livraison continue](livraison/) : la chaîne
   d'intégration, govulncheck et Trivy ; les images épinglées, la
   nomenclature et la signature ; Renovate.
7. **VIII.7** [Faire évoluer le domaine](evolution/) : une nouvelle
   garantie, une v2 des événements dans le bon ordre, une migration sans
   interruption.
8. **VIII.8** [La reprise après sinistre](reprise/) : restaurer
   PostgreSQL à un instant, mesurer la perte, restaurer le coffre.
9. **VIII.9** [Tenir la charge](charge/) : mesurer, monter en charge,
   refuser plutôt que tomber.
10. **VIII.10** [Du sidecar au maillage](maillage/) : Istio ambient, le
    fil chiffré, une identité plutôt qu'une étiquette, le jeton au waypoint.
11. **VIII.11** [Déployer depuis git](gitops/) : le cluster suit le dépôt,
    des secrets dans le dépôt, des images signées.

*Les chapitres suivants sont en cours de rédaction : voir la table des
matières prévue dans la [préface](../../).*
