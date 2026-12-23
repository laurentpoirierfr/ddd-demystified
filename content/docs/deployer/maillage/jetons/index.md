---
title: "VIII.10.3 Le jeton vérifié par le maillage"
weight: 3
---

# VIII.10.3 Le jeton vérifié par le maillage

## Remplacer oauth2-proxy ?

ztunnel lit des connexions, pas des requêtes : il sait qui appelle, pas
quelle route, ni avec quel jeton. Ce que fait oauth2-proxy devant chaque
API (chapitre VII.2.3) demande de lire HTTP. Le maillage ambient le fait
dans un **waypoint** : un proxy Envoy, géré par Istio, par lequel passe le
trafic d'un service quand on le lui demande.

Peut-il remplacer oauth2-proxy ? La démonstration, [`demo.sh`](demo.sh),
place un waypoint devant l'API Sinistres, joint par un second Service,
`sinistres-maillage`, qui mène droit au port 8080, sans oauth2-proxy. Les
mêmes appels passent par les deux chemins
([`waypoint.yaml`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/kubernetes/istio/waypoint.yaml)).

Le waypoint vérifie le jeton (`RequestAuthentication`) et en tire les
en-têtes que l'API attend d'oauth2-proxy :

```yaml
apiVersion: security.istio.io/v1
kind: RequestAuthentication
metadata:
  name: sinistres-maillage
  namespace: assurance
spec:
  targetRefs:
    - {kind: Service, group: "", name: sinistres-maillage}
  jwtRules:
    - issuer: http://keycloak.localhost:18200/realms/assurance
      jwksUri: http://keycloak.localhost:18200/realms/assurance/protocol/openid-connect/certs
      audiences: [sinistres]
      outputClaimToHeaders:
        - {header: X-Forwarded-User, claim: sub}
        - {header: X-Forwarded-Preferred-Username, claim: preferred_username}
        - {header: X-Forwarded-Email, claim: email}
        - {header: X-Forwarded-Groups, claim: groups}
```

Une `AuthorizationPolicy` exige un jeton valide et l'identité du BFF
(`requestPrincipals` et `principals`), une autre refuse une expertise à
qui n'est pas expert, en lisant le tableau `groups` du jeton :

```yaml
  action: DENY
  rules:
    - to:
        - operation:
            methods: [POST]
            paths: ["/v1/sinistres/{*}/expertise"]
      when:
        - key: request.auth.claims[groups]
          notValues: [expert]
```

Un pod de test joue le BFF : il en prend le compte de service, donc
l'identité, comme l'imposteur de la page précédente.

## Les mêmes appels, deux chemins

```text
  un sinistre de Mme Martin          : S-000002
  un sinistre d'un autre assuré      : S-000001
== Les mêmes appels, par le sidecar et par le waypoint
  sans jeton                         : sidecar 401  | waypoint 403 RBAC: access denied
  de faux en-têtes, sans jeton       : sidecar 401  | waypoint 403 RBAC: access denied
  un jeton falsifié                  : sidecar 403 Forbidden | waypoint 401 Jwt verification fails
  Mme Martin, son sinistre           : sidecar 200 regle | waypoint 404 sinistre S-000002 : introuvable
  Mme Lefebvre, gestionnaire         : sidecar 200 regle | waypoint 404 sinistre S-000001 : introuvable
  Mme Martin, faux groupe en plus    : sidecar 404 sinistre S-000001 : introuvable | waypoint 404 sinistre S-000001 : introuvable
  Mme Martin expertise son sinistre  : sidecar 403 l'assuré n'expertise pas son propre dossier | waypoint 403 RBAC: access denied
  les claims du jeton de Mme Martin  : {"sub":"8d27ef4d-106d-4abf-b4ab-295a22884901","email":"martin@example.com","groups":["assure"]}
```

Le contrôle d'accès est le même : sans jeton, avec de faux en-têtes, avec
un jeton falsifié, les deux chemins refusent ; un en-tête de groupe ajouté
par le client est écrasé par les deux. Les codes diffèrent (le waypoint
dit 403 pour « pas de jeton », oauth2-proxy 401), pas la décision.

Mais par le waypoint, Mme Martin ne trouve pas son propre sinistre, ni
Mme Lefebvre, gestionnaire, celui d'un autre assuré. Le claim `groups` est
un **tableau** ; le waypoint ne recopie dans un en-tête que les claims
simples (chaîne, nombre, booléen). L'API ne reçoit aucun rôle, et le
domaine fait ce qu'il doit : à qui n'a pas de rôle, aucun sinistre n'est
montré. oauth2-proxy, lui, écrit `X-Forwarded-Groups: assure`, une liste
séparée par des virgules, la langue que l'API parle depuis le chapitre
VII.2.

L'expertise de Mme Martin sur son propre dossier est refusée par les deux,
mais pas au même endroit : par le domaine derrière oauth2-proxy (« l'assuré
n'expertise pas son propre dossier », chapitre VII.3), par le waypoint
avant même d'atteindre l'API. Le waypoint ne connaît que des rôles ; le
domaine sait qu'un expert n'expertise que les dossiers qu'on lui a confiés
(chapitre VII.3). La règle du waypoint double la règle du domaine, elle ne
la remplace pas.

Pour passer au waypoint, il faudrait que l'API lise elle-même les rôles
dans le jeton (que le waypoint lui transmettrait), ou que Keycloak émette
un claim de rôles en chaîne. Le livre ne le fait pas : oauth2-proxy reste
devant les API, pour l'identité de la **personne** ; le maillage s'occupe
de celle du **service**, et du chiffrement.

## Ce que coûte chacun

```text
== Ce que coûte chacun, au repos (metrics-server)
  oauth2-proxy, dans chaque pod      : 30 Mio, 6 conteneur(s)
  ztunnel, un par nœud               : 17 Mio, 1 conteneur(s)
  le waypoint                        : 27 Mio, 1 conteneur(s)
  istiod, le plan de contrôle        : 54 Mio, 1 conteneur(s)
  le plugin CNI, un par nœud         : 28 Mio, 1 conteneur(s)
```

Au repos, sur ce système, les ordres de grandeur sont proches : 30 Mio
pour les six sidecars, 44 pour ztunnel et le waypoint, et en plus le plan
de contrôle et le plugin CNI. La différence est
dans la manière de grandir : un sidecar par pod, un ztunnel par **nœud**,
un waypoint par espace de noms ou par service. Cent pods d'API, ce sont
cent oauth2-proxy, mais toujours un ztunnel par nœud.

Le prix d'Istio est ailleurs : un plan de contrôle à faire tourner et à
mettre à jour, des CRD, et quatre retouches au système pour y entrer (page
[VIII.10.1](../chiffrer/)), plus une matrice des flux à écrire une seconde
fois (page [VIII.10.2](../identites/)). Le reste du livre tourne hors du
maillage, pour que les démonstrations des autres chapitres restent
comparables ; `maillage.sh entrer` l'y remet.

| | oauth2-proxy (le livre) | Istio ambient |
|---|---|---|
| Chiffrement entre pods | non | mTLS, partout |
| Identité du service appelant | une étiquette | un certificat SPIFFE |
| Jeton de la personne | vérifié, rôles en en-tête | vérifié ; rôles en tableau perdus |
| Contrôle par route | dans le domaine | au waypoint, en plus |
| Ce qu'il faut faire tourner | un conteneur par pod | istiod, ztunnel et CNI par nœud, un waypoint |

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt).

## Ce qu'il faut retenir du chapitre

- **Le mode ambient chiffre sans toucher aux pods** : ztunnel, un par
  nœud, met chaque connexion en mTLS ; le jeton, le courriel et le contrat
  de Mme Martin ne se lisent plus sur le nœud, et Pod Security reste au
  niveau « restricted ».
- **Une identité est un certificat, pas une étiquette** : un compte de
  service par service, un certificat SPIFFE signé par istiod et renouvelé
  chaque jour. L'imposteur à l'étiquette volée est refusé sous son vrai
  nom.
- **Entrer dans le maillage sans politique d'autorisation affaiblit le
  cluster** : tout arrive sur le port 15008, et la politique réseau qui
  l'ouvre rouvre le port 8080. La matrice des flux doit être réécrite par
  identité, refus par défaut compris.
- **L'identité se prête à qui peut créer un pod** : elle déplace la garde
  vers les droits de Kubernetes ; et elle dit qui appelle, pas ce que
  contient un message, que Redpanda contrôle toujours.
- **Le maillage et oauth2-proxy font deux métiers** : le maillage
  l'identité du service et le chiffrement, oauth2-proxy celle de la
  personne dans la langue de l'API ; le waypoint vérifie bien le jeton,
  mais perd les rôles en tableau.
