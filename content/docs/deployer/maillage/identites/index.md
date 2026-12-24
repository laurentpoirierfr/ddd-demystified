---
title: "VIII.10.2 Une identité plutôt qu'une étiquette"
weight: 2
---

# VIII.10.2 Une identité plutôt qu'une étiquette

## L'imposteur revient

Le chapitre VIII.4 a fini sur un imposteur : un pod qui prend l'étiquette
de l'API Contrats joint le coffre des clés et Redpanda, parce que les
politiques réseau choisissent l'appelant par son étiquette. Cette page le
fait revenir trois fois : hors du maillage, dans le maillage sans rien
d'autre, puis avec des politiques qui nomment l'appelant par son identité.

Il a deux tours. Avec l'étiquette du menu, il appelle l'API Contrats par
son port 8080, derrière le sidecar, avec de faux en-têtes `X-Forwarded-*`
(le geste que le chapitre VIII.4 a fermé). Avec l'étiquette de l'API
Contrats, il frappe au coffre et à Redpanda.

Ses sondes attendent une **réponse du protocole** (PostgreSQL, Kafka,
HTTP), et non une simple connexion : dans le maillage, ztunnel accepte la
connexion TCP dans le pod, puis l'envoie, ou la ferme si une politique la
refuse. Un test de port dirait « ouvert » à tort.

## Le piège du port 15008

La démonstration, [`demo.sh`](demo.sh) :

```text
== Hors du maillage : les politiques réseau du chapitre VIII.4
  un pod avec l'étiquette du menu :
    H-1042 par le port 8080          : pas de réponse
  un pod avec l'étiquette de l'API Contrats :
    le coffre                        : répond
    Redpanda                         : répond
```

Hors du maillage, c'est le résultat du chapitre VIII.4 : le port 8080 est
fermé, l'étiquette ouvre le coffre et Redpanda.

```text
== Dans le maillage, sans politique d'autorisation
  un pod avec l'étiquette du menu :
    H-1042 par le port 8080          : 200, "nom":"Claire Martin"
  un pod avec l'étiquette de l'API Contrats :
    le coffre                        : répond
    Redpanda                         : répond
```

Dans le maillage, le port 8080 **se rouvre**, et l'imposteur lit le contrat
de Mme Martin. Le maillage n'y est pour rien directement : ce sont les
politiques réseau qu'il a fallu ouvrir pour lui (page
[VIII.10.1](../chiffrer/)). Toutes les connexions arrivent maintenant sur
le port 15008 de ztunnel, qui les remet ensuite au port demandé. Une
politique réseau qui ouvre 15008 ouvre donc tous les ports à la fois, et
ne sait plus distinguer 8080 de 4180. Entrer dans un maillage sans
politique d'autorisation **affaiblit** le cluster.

## Des politiques par identité

La précision perdue passe aux politiques d'autorisation d'Istio, que
ztunnel applique sur le port d'origine, après le déchiffrement. Elles
reprennent la matrice des flux du chapitre VIII.4, règle par règle, en
nommant l'appelant par son compte de service
([`autorisations.yaml`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/istio/autorisations.yaml)) :

```yaml
# Rien n'est permis par défaut.
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata:
  name: rien
  namespace: assurance
spec: {}
---
# Comme la politique réseau vers-coffre.
apiVersion: security.istio.io/v1
kind: AuthorizationPolicy
metadata: {name: coffre, namespace: assurance}
spec:
  selector:
    matchLabels: {app.kubernetes.io/name: coffre}
  action: ALLOW
  rules:
  - from:
    - source:
        principals:
        - cluster.local/ns/assurance/sa/contrats-api
        - cluster.local/ns/assurance/sa/contrats-worker
        - cluster.local/ns/assurance/sa/sinistres-api
        - cluster.local/ns/assurance/sa/sinistres-worker
        - cluster.local/ns/assurance/sa/sauvegarde-coffre
    to:
    - operation:
        ports: ['5432']
```

Le système entier, vu par le maillage : chaque service sous son compte de
service, chaque flèche une règle qui le nomme, et ztunnel sur le chemin de
toutes.

![Le système dans le maillage : istiod, le plugin CNI et ztunnel dans istio-system ; dans assurance, chaque service sous son compte de service, les flux permis par identité, et l'imposteur sous sa/default refusé devant le coffre](../maillage.svg)

```text
== Avec les politiques d'autorisation par identité
  politiques d'autorisation          : 15
  un pod avec l'étiquette du menu :
    H-1042 par le port 8080          : pas de réponse
  un pod avec l'étiquette de l'API Contrats :
    le coffre                        : pas de réponse
    Redpanda                         : pas de réponse
  ce que ztunnel a refusé, et à qui :
    spiffe://cluster.local/ns/assurance/sa/default → coffre:5432
    spiffe://cluster.local/ns/assurance/sa/default → contrats-api:8080
    spiffe://cluster.local/ns/assurance/sa/default → redpanda:9092
  le même pod, sous le compte de service de l'API Contrats :
    le coffre                        : répond
    Redpanda                         : répond
    H-1042 par le port 8080          : pas de réponse
```

Le port 8080 est refermé : aucune identité n'y a droit, seul oauth2-proxy
l'appelle, depuis le même pod, sans passer par ztunnel. L'étiquette ne sert
plus à rien : ztunnel a refusé l'imposteur sous son vrai nom,
`sa/default`, le compte de service qu'il a reçu en naissant.

Les politiques réseau restent : elles filtrent les sorties (Internet, les
autres espaces de noms), et elles valent pour les pods qui sortiraient du
maillage. Les deux couches se complètent ; la matrice des flux s'écrit
deux fois, une fois par étiquette, une fois par identité.

## Ce que l'identité ne règle pas

Le même pod, sous le compte de service de l'API Contrats, joint de
nouveau le coffre et Redpanda. L'identité vient du compte de service, et
quiconque peut créer un pod dans l'espace de noms peut choisir n'importe
lequel de ses comptes. Le maillage déplace la question : il ne s'agit plus
de surveiller les étiquettes, mais **qui peut créer des pods**, et sous
quel compte. C'est le travail des droits de Kubernetes (RBAC), et d'une
politique d'admission qui lierait chaque compte à son Deployment ; le livre
ne les écrit pas.

Le maillage prouve aussi qui **appelle**, pas ce que l'appel **contient**.
Redpanda garde ses comptes et ses ACL (chapitre VIII.4.2) : un message
publié sur le journal `contrats` doit venir de Contrats, et c'est Redpanda
qui le sait, pas ztunnel. Le registre des menaces (chapitre VII.1.2)
demandait « une identité de service, sur les appels comme sur les
messages » ; le maillage répond pour les appels.

## Les services, eux, passent

```text
== Les services, eux, passent : un sinistre jusqu'au règlement
  déclaré par Mme Martin             : S-1285307
  expertisé                          : reglement_demande, indemnité 3150 €
  après Indemnisation, par NATS      : regle
```

Le sinistre va de la déclaration au règlement : Sinistres, Redpanda,
Indemnisation et NATS se parlent sous leurs identités, que les politiques
nomment.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt).
