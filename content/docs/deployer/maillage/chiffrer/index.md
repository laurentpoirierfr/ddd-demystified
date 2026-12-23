---
title: "VIII.10.1 Chiffrer et nommer"
weight: 1
---

# VIII.10.1 Chiffrer et nommer

## Ce que le chapitre VIII.4 a laissé ouvert

Les politiques réseau du chapitre VIII.4 ont fermé le cluster, flux par
flux. Elles ont laissé deux choses :

- **une étiquette n'est pas une identité** : un pod qui prend l'étiquette
  de l'API Contrats reçoit ses droits réseau. La politique choisit
  l'appelant par ce qu'il déclare, et non par ce qu'il prouve ;
- **les échanges entre pods sont en clair** : le BFF appelle Contrats et
  Sinistres en HTTP, avec le jeton de l'assuré dans un en-tête.

La première page de ce chapitre regarde la seconde. Un espion, un pod sur
le réseau du nœud avec `tcpdump`, écoute le trafic entre les pods pendant
que Mme Martin lit un contrat et déclare un sinistre. Ce geste demande
d'être administrateur du cluster ; c'est aussi ce que voit un attaquant qui
a pris un nœud, ou qui écoute le réseau entre deux nœuds d'un vrai cluster.

## Le maillage ambient

Un **maillage de services** (*service mesh*) prend en charge les
connexions entre les services : il les chiffre, authentifie les deux bouts,
et applique des politiques. Istio en est le plus répandu. Son mode
historique ajoute à chaque pod un conteneur Envoy (un sidecar, comme
oauth2-proxy), et un conteneur d'initialisation qui détourne le trafic du
pod vers lui. Son mode **ambient**, utilisé ici, n'ajoute rien aux pods :

- **istiod**, le plan de contrôle, signe les certificats et distribue la
  configuration ;
- le **plugin CNI**, un par nœud, détourne le trafic de chaque pod du
  maillage vers ztunnel, depuis l'intérieur du réseau du pod ;
- **ztunnel** (*zero-trust tunnel*), un par nœud, chiffre chaque connexion
  en mTLS avec le certificat du pod appelant, et la vérifie à l'arrivée ;
- un **waypoint**, facultatif, ajoute ce qui demande de lire HTTP : les
  routes, les jetons (page [VIII.10.3](../jetons/)).

Rien n'entre dans les pods : ni conteneur, ni capacité `NET_ADMIN`.
Pod Security reste au niveau « restricted » (chapitre VIII.4) sans
exception. Istio 1.32 s'installe par ses charts Helm
([`installer.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/istio/installer.sh)),
pris dans l'archive de la version publiée sur GitHub, dont l'empreinte est
vérifiée : le dépôt de charts d'Istio refusait l'accès le jour de
l'écriture.

Un espace de noms entre dans le maillage par une étiquette,
`istio.io/dataplane-mode=ambient`, posée sur `assurance` et sur `traefik`
([`maillage.sh`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/istio/maillage.sh)).
Une `PeerAuthentication` en mode `STRICT` refuse ensuite toute connexion
qui n'est pas en mTLS ([`maillage.yaml`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/istio/maillage.yaml)) :

```yaml
apiVersion: security.istio.io/v1
kind: PeerAuthentication
metadata:
  name: mtls-strict
  namespace: assurance
spec:
  mtls:
    mode: STRICT
```

## Ce que l'entrée a demandé

Le maillage se dit transparent. Il l'a été pour le code des services, pas
pour le reste du système, qui a demandé quatre retouches :

- **le DNS** : ztunnel répond lui-même aux requêtes DNS des pods, et dit
  qu'un nom en `.localhost` est la boucle locale, comme le veut la norme
  (RFC 6761). Or les pods joignent Keycloak par `keycloak.localhost`, que
  CoreDNS mène à Traefik (chapitre VIII.2.3) : plus aucun sidecar ne
  démarrait. La capture du DNS est coupée (`ambient.dnsCapture=false`) ;
- **les politiques réseau** : les connexions chiffrées arrivent sur le
  port 15008 de ztunnel, et les sondes du kubelet de l'adresse
  169.254.7.127. Il faut les ouvrir, en entrée et vers Traefik ;
- **les connexions ouvertes** : en entrant, ztunnel coupe les connexions
  déjà établies. Les pools des services se reconstituent seuls, en
  quelques secondes ; une connexion à Keycloak a d'abord échoué ;
- **un compte de service par service** : tous les pods tournaient sous le
  compte `default`, donc sous la même identité. Chacun a maintenant le
  sien, sans jeton de l'API de Kubernetes, comme avant.

## Sur le fil

La démonstration, [`demo.sh`](demo.sh), fait le même parcours hors du
maillage, puis dedans :

```text
== Hors du maillage
  conteneurs d'un pod de Contrats    : migrer droits oauth2-proxy api
  lire le contrat H-28695931         : 200
  déclarer un sinistre               : 201
  sur le fil, entre les pods :
  le jeton de Mme Martin             : 2 fois, « Bearer eyJhbGciOiJS »
  son courriel                       : 3 fois
  le numéro du contrat               : 4 fois
  paquets vers le port 15008         : 0
```

Hors du maillage, l'espion lit le jeton de Mme Martin, avec lequel il peut
appeler Contrats et Sinistres en son nom jusqu'à son expiration, son
courriel et son numéro de contrat. Le pod de Contrats a ses quatre
conteneurs : deux d'initialisation (les migrations, les droits), le sidecar
oauth2-proxy, l'API.

```text
== Dans le maillage ambient
  conteneurs d'un pod de Contrats    : migrer droits oauth2-proxy api
  lire le contrat H-28695931         : 200
  déclarer un sinistre               : 201
  sur le fil, entre les pods :
  le jeton de Mme Martin             : 0 fois
  son courriel                       : 0 fois
  le numéro du contrat               : 0 fois
  paquets vers le port 15008         : 11880
```

Le même parcours réussit ; l'espion ne voit plus que des paquets chiffrés
vers le port 15008. Le pod de Contrats n'a pas changé : aucun conteneur de
plus. Ce qui tourne en plus est ailleurs :

```text
== Ce qui tourne en plus, dans istio-system
  istio-cni-node                     : 1 pod(s)
  istiod                             : 1 pod(s)
  ztunnel                            : 1 pod(s)
```

## Une identité par compte de service

Chaque connexion porte maintenant une identité, au format SPIFFE :
`spiffe://<domaine de confiance>/ns/<espace de noms>/sa/<compte de
service>`. ztunnel la présente dans un certificat X.509, que istiod signe
à la demande, et qu'il renouvelle avant son expiration :

```text
== Les identités : un certificat par compte de service
  identités dans le maillage         : 14
  espace-assure                      : spiffe://cluster.local/ns/assurance/sa/espace-assure
  contrats-api                       : spiffe://cluster.local/ns/assurance/sa/contrats-api
  sinistres-api                      : spiffe://cluster.local/ns/assurance/sa/sinistres-api
  traefik                            : spiffe://cluster.local/ns/traefik/sa/traefik
  durée de vie d'un certificat       : 24 heures
```

Un certificat vit un jour : un certificat volé ne sert pas longtemps, et
aucune rotation n'est à organiser. L'identité ne vient pas d'une étiquette
que le pod affiche, mais du compte de service sous lequel Kubernetes l'a
lancé, et ztunnel la prouve par une clé que l'autre bout vérifie. La page
suivante s'en sert pour décider qui parle à qui.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt).
