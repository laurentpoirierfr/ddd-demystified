---
title: "VII.6.2 Un compte par service sur le bus"
weight: 2
---

# VII.6.2 Un compte par service sur le bus

## Qui se connecte, et pour faire quoi

Jusqu'ici, NATS acceptait toute connexion : c'était commode pour les
chapitres V.5 et V.6, et c'est l'origine des attaques 3 et 4. La première
réponse est d'**authentifier chaque service** auprès du bus, et de lui
donner **les seuls droits dont il a besoin**. C'est le principe du moindre
privilège, appliqué aux sujets.

Le flux des règlements a deux acteurs, et leurs droits se lisent dans la
saga du chapitre V.5 :

| Compte | Publie sur | Pourquoi |
|---|---|---|
| `sinistres` | `indemnisation.>` | les demandes de règlement, d'annulation, de recours |
| `sinistres` | `dlq.sinistres.>` | les réponses qu'il ne sait pas traiter |
| `indemnisation` | `sinistres.>` | les réponses : effectué, rejeté, annulé |

Personne d'autre ne se connecte. Les deux comptes ont aussi besoin de
l'API de JetStream (`$JS.API.>`, `$JS.ACK.>`) pour créer leurs streams,
lire leur consommateur et acquitter, et de leurs boîtes de réponse
(`_INBOX.>`). La configuration du serveur tient en quelques lignes
([`nats-comptes.conf`](../../../backend/integration/nats-comptes.conf)) :

```conf
user: indemnisation
password: $NATS_MDP_INDEMNISATION
permissions: {
  publish: { allow: ["sinistres.>", "$JS.API.>", "$JS.ACK.>"] }
  subscribe: { allow: ["_INBOX.>"] }
}
```

Côté services, rien ne change dans le code : le compte et son mot de
passe passent dans l'adresse du serveur
(`nats://sinistres:…@nats:4222`), un paramètre déjà marqué secret dans la
configuration de Sinistres. Le chapitre a pourtant trouvé un défaut, en
activant les comptes. Le worker de Sinistres ouvrait une seconde connexion
pour lire les réponses, à partir de `conn.Servers()`, qui rend les
adresses **sans** le compte. Cette connexion était donc refusée, le
consommateur s'arrêtait, et plus aucun règlement n'aboutissait. Il les
reprend maintenant de la configuration d'origine.

## Les mêmes attaques

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) rejoue les attaques 3 et 4 de la page
précédente, contre un NATS qui n'accepte que ces deux comptes. Le dossier
de Mme Martin va toujours jusqu'au règlement ; l'écoute, elle, est
refusée dès la connexion :

```text
== 3. Écouter les commandes pour Indemnisation, sans compte
  dossier S-000001 de Mme Martin : réglé
  nats: error: nats: Authorization Violation
```

```text
== 4. Demander soi-même un virement, sans compte
  nats: error: nats: Authorization Violation
  règlements de S-999999 dans Indemnisation : aucun
```

Un compte volé ne suffit pas non plus, s'il n'est pas le bon.
Indemnisation exécute les virements : elle n'a aucune raison d'en
demander. Avec son compte, la demande est refusée :

```text
== 4 bis. Le même, avec le compte d'Indemnisation (volé, ou Indemnisation compromis)
  nats: error: nats: permissions violation: Permissions Violation for Publish to "indemnisation.regler"
  règlements de S-999999 dans Indemnisation : aucun
```

Le serveur sait maintenant qui est connecté, sous quel compte :

```text
== Les comptes, vus par le serveur
      1   indemnisation : indemnisation
      1   sinistres : sinistres-worker
      1   sinistres : sinistres-worker-reglements
```

## Ce que les comptes ne font pas

**Un mot de passe dans une adresse** est la forme la plus simple, et la
plus fragile : il se copie, il se journalise par erreur, et il ne change
pas tout seul. En production, NATS identifie plutôt chaque service par une
paire de clés (NKey) ou par un jeton signé (JWT), délivrés par un
opérateur, et révocables sans redémarrer le serveur. La règle reste la
même : un compte par service, des droits par sujet.

**Les droits restent larges sur JetStream.** `$JS.API.>` permet à un
compte de créer un consommateur sur n'importe quel stream, donc de lire
les demandes de règlement s'il le veut. Restreindre ces sujets stream par
stream est possible, mais long à écrire ; le chapitre VIII.4 le fait, en
écrivant chaque geste JetStream permis, flux par flux.

**Le chiffrement du transport** manque encore : sur le réseau, le mot de
passe et l'IBAN circulent en clair. TLS entre les services et le bus
relève lui aussi du déploiement (chapitre VIII.10, le maillage).

**Redpanda** appelle la même réponse : des comptes SASL par service, et des
ACL par topic (Contrats écrit dans `contrats`, Sinistres le lit). Elle
viendra avec le cluster (chapitre VIII.4). Mais un compte dit qui s'est
**connecté**, pas qui a **écrit** chaque message. Un service légitime mais
compromis, ou un administrateur du bus, peut encore publier un faux
contrat. La page suivante répond à cette question-là, et elle n'a pas
besoin du bus pour le faire.
