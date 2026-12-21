---
title: "VII.2.3 Un sidecar devant chaque service"
weight: 3
---

# VII.2.3 Un sidecar devant chaque service

## Vérifier le jeton, mais pas dans le domaine

Le BFF joint maintenant le jeton d'accès de Mme Martin à chaque appel. Il
reste à le **vérifier** à l'arrivée : la signature de Keycloak, l'émetteur,
la date d'expiration, l'audience. Chaque service pourrait le faire
lui-même, avec une bibliothèque JWT. Ce serait de la cryptographie dans
chaque contexte, une configuration de plus à tenir à jour partout, et
autant de façons de se tromper (accepter `alg: none`, oublier l'audience).

L'architecture cible du chapitre VII.1.3 en décide autrement : devant
chaque service, un **sidecar**, un petit proxy déployé à côté de lui, fait
ce travail. Le service ne reçoit que des requêtes dont le jeton a été
vérifié, avec l'identité de l'appelant dans des en-têtes. Le livre a
retenu **oauth2-proxy** : un seul binaire, réglé par quelques options, qui
connaît OpenID Connect.

![Le sidecar devant Sinistres : il refuse un jeton absent, altéré, non signé ou adressé à une autre application, et transmet l'identité vérifiée ; mais le port du service reste joignable sans lui, et un jeton valide ne dit rien des droits](sidecar.svg)

La démonstration lance un sidecar devant Contrats et devant Sinistres
(fonction `sidecar` de `content/docs/backend/integration/systeme.sh`) :

```bash
oauth2-proxy --provider=oidc --oidc-issuer-url="$ISSUER" \
  --client-id=sinistres --client-secret=sinistres-secret-dev \
  --http-address=127.0.0.1:18152 --upstream=http://127.0.0.1:18142 \
  --skip-jwt-bearer-tokens=true --bearer-token-login-fallback=false --api-route='^/' \
  --email-domain='*' --cookie-secret=… --cookie-secure=false
```

- `--skip-jwt-bearer-tokens` : une requête qui porte un jeton Bearer valide
  passe, sans la connexion par cookie qu'oauth2-proxy sait aussi mener ;
- `--client-id=sinistres` : l'audience attendue. Un jeton adressé à une
  autre application est refusé ;
- `--api-route='^/'` et `--bearer-token-login-fallback=false` : une API ne
  redirige jamais vers une page de connexion ; elle répond 401 ou 403 ;
- `--email-domain='*'` : toute personne authentifiée passe. Le tri entre
  les personnes n'est pas le travail du sidecar.

Le BFF, lui, ne change que d'adresse : ses routes visent
`127.0.0.1:18151` et `127.0.0.1:18152`, les sidecars, au lieu des services.

## Ce qu'il refuse

Les gestes du chapitre VII.1.2 depuis le réseau, rejoués devant le sidecar
de Sinistres (`demo.sh`, [`resultats.txt`](resultats.txt)) :

```text
== Devant Sinistres, le sidecar vérifie le jeton
  sans jeton                                 : 401
  le jeton de Mme Martin, signature altérée  : 403
  le même contenu, sans signature (alg none) : 403
  un jeton de l'intranet, sans audience      : 403 (aud : null)
  le jeton de Mme Martin                     : 200
```

- **Sans jeton**, 401 : l'attaquant de VII.1.2 ne passe plus.
- **Signature altérée**, 403 : un seul caractère changé au milieu de la
  signature suffit. Le contenu du jeton, lui, se lit et se modifie
  librement : il est encodé, pas chiffré. C'est la signature qui fait foi.
- **Sans signature**, 403 : un jeton qui annonce `"alg": "none"` est la
  plus vieille attaque contre les JWT ; oauth2-proxy n'accepte que les
  algorithmes de Keycloak.
- **Un jeton de l'intranet**, 403 : il est bien signé par Keycloak, pour la
  même Mme Martin, mais il n'est pas adressé à Sinistres. Sans contrôle de
  l'audience, un jeton délivré à n'importe quelle application de la
  compagnie ouvrirait toutes les autres.

## Ce que le service reçoit

Pour voir ce qui arrive au service, la démonstration place un service
« écho », qui rend les en-têtes reçus, derrière un troisième sidecar :

```text
== Ce que le service reçoit de l'appelant (un service écho derrière un sidecar)
  Authorization: Bearer eyJhbG…
  X-Forwarded-Email: martin@example.com
  X-Forwarded-Preferred-Username: martin
  X-Forwarded-User: (un identifiant opaque)
  X-Forwarded-User = sub de Martin : oui
  en-têtes falsifiés par l'appelant (lefebvre, gestionnaire) : reçu martin@example.com, groupes aucun
```

Le service connaît l'appelant sans rien vérifier lui-même :
`X-Forwarded-User` porte le `sub` du jeton, l'identifiant stable de la
personne chez Keycloak, qui ne change pas si elle change de courriel. Le
jeton lui-même suit, dans `Authorization` : le chapitre VII.6 s'en servira
pour propager l'identité d'un service à l'autre.

Un appelant qui écrit lui-même ces en-têtes n'y gagne rien : oauth2-proxy
remplace ceux qu'il fournit, et retire les autres (la dernière ligne). Mais
ces en-têtes ne valent que **s'ils viennent du sidecar** : sur une requête
qui ne passe pas par lui, personne ne les remplace.

## Ce qu'il ne fait pas

```text
== Ce que le sidecar ne fait pas
  Mme Martin déclare S-000001                          : 201
  Mme Martin expertise elle-même S-000001, 1 000 000 € : 200
  M. Durand lit le dossier S-000001 de Mme Martin     : 200
  sans jeton, sur le port du service, sans le sidecar : 200
```

Trois manques, chacun confié à un chapitre :

- **Authentifié n'est pas autorisé.** Le jeton de Mme Martin est valide :
  le sidecar la laisse expertiser son propre dossier, et M. Durand lire
  celui de Mme Martin. Savoir qui est l'expert missionné, ou à qui
  appartient un dossier, est une affaire du domaine : c'est le chapitre
  VII.3, où Sinistres lira les en-têtes `X-Forwarded-*` et décidera.
- **Un sidecar contourné ne protège rien.** Sur la machine de démonstration,
  le port de Sinistres reste ouvert, et l'appel direct passe, sans jeton,
  avec tous les en-têtes qu'on voudra. En Kubernetes, le sidecar et le
  service partagent un pod : le service peut n'écouter que sur
  l'interface locale du pod, et seul le port du sidecar est exposé. Les politiques
  réseau de la partie VIII ferment le reste.
- **Les messages ne passent pas par lui.** Le faux `ContratOuvert` publié
  sur le journal au chapitre VII.1.2 n'a jamais touché un sidecar : c'est
  le chapitre VII.6.

## Ce qu'il coûte

Un sidecar ajoute un saut réseau et une vérification de signature à chaque
appel. Les clés publiques de Keycloak sont chargées une fois et gardées :
aucun appel à Keycloak par requête. Deux cents lectures du même dossier,
une à la fois :

```text
== Ce qu'il coûte : 200 lectures d'un dossier, une à la fois
  directement      : médiane 1,1 ms
  par le sidecar   : médiane 1,8 ms
```

Sur quatre passages, la médiane varie de 1,0 à 1,2 ms en direct, et de 1,5
à 2,6 ms par le sidecar : environ une milliseconde de plus par appel, sur
une seule machine, sans réseau réel. C'est peu devant les délais de 2 s des
routes du BFF, et devant une requête PostgreSQL.

## Ce qu'il faut retenir du chapitre

- **Un fournisseur d'identité, des jetons signés** : Keycloak connaît les
  trois populations ; les autres le croient sur parole, signature à
  l'appui, sans revoir le mot de passe.
- **Le flux code d'autorisation, avec PKCE** : le mot de passe ne passe
  que par Keycloak, aucun jeton ne passe par une adresse, et `state`,
  `nonce` et `code_challenge` ferment les trois façons de détourner la
  connexion.
- **Le BFF garde les jetons** : le navigateur n'a qu'un cookie HttpOnly,
  aucune des 15 réponses du BFF ne contient de jeton, et la déconnexion
  ferme aussi la session de Keycloak.
- **SameSite ne suffit pas** : une page sur un autre port du même site
  reçoit le cookie ; l'en-tête `Origin` la refuse (403).
- **Le sidecar authentifie, le domaine autorisera** : oauth2-proxy refuse
  le jeton absent, altéré, non signé ou adressé à une autre application,
  pour environ une milliseconde ; mais avec un vrai jeton, Mme Martin
  expertise encore son propre dossier. C'est le chapitre VII.3.
