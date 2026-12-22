---
title: "VIII.2.3 L'entrée : Traefik"
weight: 3
---

# VIII.2.3 L'entrée : Traefik

## Une porte pour tout le cluster

Les services ont des adresses internes au cluster : `espace-assure`,
`keycloak`. Le navigateur de Mme Martin ne les connaît pas. Il faut une
entrée, qui reçoive les appels de l'extérieur et les mène au bon service
selon le nom demandé. C'est le rôle d'un **contrôleur d'Ingress** ; le
livre prend **Traefik**, installé par son chart Helm
([`traefik/values.yaml`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/traefik/values.yaml)).

Les routes sont des **Ingress**, des manifestes standard de Kubernetes, que
Traefik lit :

```yaml
rules:
  - host: espace.localhost
    http:
      paths:
        - {path: /, pathType: Prefix, backend: {service: {name: espace-assure, port: {name: http}}}}
  - host: keycloak.localhost
    …
```

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) remet le système à zéro, ouvre Traefik
sur le port 18200 du poste (`kubectl port-forward`), puis le parcourt :

```text
== Les routes de Traefik
  api.localhost/v1/contrats → contrats-api, après verifier-jeton
  espace.localhost → espace-assure
  keycloak.localhost → keycloak
  un autre nom : 404
```

Un nom qui n'est pas déclaré ne mène nulle part. Comme le BFF (chapitre
VI.1), l'entrée n'est pas un proxy ouvert.

## Une seule adresse pour Keycloak

Le piège de ce chapitre est l'**émetteur** des jetons. Keycloak écrit dans
chaque jeton l'adresse d'où il vient (`iss`), et les services (le menu, les
sidecars) refusent un jeton dont l'émetteur n'est pas celui qu'ils
attendent. Or le navigateur et les pods ne joignent pas Keycloak par le
même chemin : le navigateur passe par le poste, les pods par le réseau du
cluster. Avec deux adresses, Mme Martin se connecterait chez
`keycloak.localhost`, et le menu attendrait des jetons de
`keycloak.assurance.svc` : il les refuserait tous.

Le livre donne à Keycloak **une seule adresse**,
`http://keycloak.localhost:18200`, et fait en sorte qu'elle mène à Traefik
des deux côtés :

- sur le poste, les noms en `.localhost` désignent la machine elle-même
  (les navigateurs et curl le font sans rien demander au DNS) ; le
  port-forward y ouvre Traefik ;
- dans le cluster, une règle ajoutée au DNS du cluster
  ([`coredns.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/coredns.sh))
  répond, pour tout nom en `.localhost`, l'adresse du service de Traefik.

```conf
rewrite name regex ^([^.]+)\.localhost\.$ traefik.traefik.svc.cluster.local. answer auto
```

```text
== Une adresse, deux chemins
  sur le poste : keycloak.localhost → ::1 (la boucle locale), où port-forward ouvre Traefik
  dans un pod  : keycloak.localhost → 10.111.88.34, le service de Traefik (10.111.88.34)
  émetteur vu du poste : http://keycloak.localhost:18200/realms/assurance
  émetteur vu d'un pod : http://keycloak.localhost:18200/realms/assurance
```

Le service Traefik écoute sur le port 18200, le même que le port-forward :
l'adresse est identique au port près. Keycloak l'annonce lui-même
(`KC_HOSTNAME`), quel que soit le chemin par lequel on l'appelle.

> [!NOTE]
> **Constaté en écrivant ce chapitre.** Le premier essai de la règle, avec
> curl dans un pod, a échoué : curl, comme les navigateurs, envoie lui-même
> les noms en `.localhost` sur la boucle locale, sans demander au DNS. Le
> pod s'appelait donc lui-même. Les programmes Go, eux, demandent au DNS :
> les services du livre suivent la règle. La démonstration interroge le
> DNS avec les outils de busybox.

En production, le problème ne se pose pas sous cette forme : Keycloak a un
vrai nom public (`auth.compagnie.fr`), que les pods résolvent par le DNS
public ou par une règle du même genre.

## L'API des partenaires, derrière ForwardAuth

Les courtiers partenaires de la compagnie veulent lire les contrats depuis
leurs propres outils. Leurs appels ne passent pas par le BFF : ils arrivent
directement sur `api.localhost`, avec un jeton.

L'API Contrats a déjà son sidecar, qui vérifie chaque jeton. Mais l'appel
a traversé l'entrée et le réseau du cluster avant d'être refusé. Traefik
peut le refuser à la porte, par un **middleware ForwardAuth** : avant de
relayer un appel, il en envoie les en-têtes à un service de vérification,
et ne relaie que si celui-ci répond 2xx. Le service de vérification est
un oauth2-proxy de plus, la **passerelle**, qui ne relaie rien : il vérifie
et répond.

```yaml
apiVersion: traefik.io/v1alpha1
kind: Middleware
metadata:
  name: verifier-jeton
spec:
  forwardAuth:
    address: http://passerelle.assurance.svc.cluster.local/oauth2/auth
    authResponseHeaders: [X-Auth-Request-User, X-Auth-Request-Email, X-Auth-Request-Groups]
```

L'Ingress des partenaires le désigne par une annotation
(`traefik.ingress.kubernetes.io/router.middlewares`).

```text
== L'API des partenaires, derrière ForwardAuth
  sans jeton                          : 401 Unauthorized
  jeton de l'intranet, pas pour Contrats : 403 Forbidden
  M. Lefebvre souscrit H-1042         : 201
  M. Lefebvre liste les contrats      : 200, H-1042
```

Sans jeton, ou avec un jeton de l'intranet, qui n'est pas adressé à
Contrats, l'appel s'arrête à l'entrée. Avec le jeton de M. Lefebvre, il
passe la passerelle, puis le sidecar, qui vérifie à nouveau : l'API ne fait
pas confiance au réseau qui l'entoure, même derrière une entrée qui
vérifie. Puis l'API décide, selon le rôle de M. Lefebvre (chapitre VII.3).

Le sidecar et la passerelle ne font pas double emploi. La passerelle
protège l'entrée, en un seul point, pour tout ce qui vient de l'extérieur.
Le sidecar protège chaque API, quel que soit le chemin de l'appel : un
autre pod du cluster, compromis, passerait à côté de l'entrée.

## Mme Martin, dans son espace

Reste le parcours complet, dans un vrai navigateur (Chromium, piloté par
Puppeteer) :

```text
== Mme Martin, dans son espace
  page de connexion : keycloak.localhost:18200
  de retour sur     : espace.localhost:18200/contrats
  menu              : Accueil · Mes contrats · Que faire après un sinistre · Nos garanties
  contrats          : H-1042 | 12 rue des Lilas, Lyon | 2026-01-01
```

![L'espace assuré servi par le cluster : Mme Martin, connectée, voit son contrat H-1042 dans « Mes contrats », en thème sombre.](martin.png)

Le contrat souscrit par M. Lefebvre sur l'API des partenaires, Mme Martin
le voit par le BFF, le sidecar de Contrats et l'API, qui ne lui montre que
ses propres contrats (chapitre VII.7). Le chemin est celui du poste ;
chaque pièce tourne maintenant dans le cluster.

## Ce qu'il faut retenir du chapitre

- **Décrire, pas lancer** : un Deployment dit ce qui doit tourner, et
  Kubernetes corrige l'écart ; un pod supprimé est remplacé en deux
  secondes, sans personne.
- **Prêt n'est pas vivant** : la sonde de disponibilité retire un pod qui
  ne peut pas servir ; la sonde de vie redémarre un pod bloqué. La base ne
  va que dans la première.
- **Le sidecar est un conteneur du pod** : il démarre avant l'API et
  s'arrête après elle, et le service ne mène qu'à lui.
- **Une base, des variantes, des noms tirés du contenu** : Kustomize
  sépare ce qui vaut partout de ce qui change, et une configuration
  modifiée remplace les bons pods. Les secrets restent hors du dépôt ; un
  Secret Kubernetes n'est qu'encodé.
- **Une seule adresse pour l'émetteur** : le navigateur et les pods
  doivent voir Keycloak sous le même nom. L'entrée vérifie les jetons des
  partenaires (ForwardAuth), et chaque API les vérifie encore.
