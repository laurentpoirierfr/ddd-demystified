---
title: "I.3.2 L'application vue d'avion"
weight: 2
---

# I.3.2 L'application vue d'avion

## Ce qu'on va construire

À la fin du livre, la compagnie a une application qui couvre le parcours de
l'assuré, de la souscription à l'indemnisation.

![L'application visée : le navigateur parle au BFF de l'espace assuré, qui appelle quatre services (souscription, contrats, sinistres, indemnisation), chacun avec sa base PostgreSQL. Les services publient leurs événements dans un journal Redpanda et s'envoient commandes et réponses par NATS, Keycloak authentifie, le tout dans un espace de noms Kubernetes.](application.svg)

| Composant | Rôle | Technique |
|---|---|---|
| Espace assuré | l'application web de l'assuré : ses contrats, ses déclarations | React, TypeScript, Vite |
| BFF | la seule porte d'entrée du navigateur ; compose les appels aux services | Go, React embarqué par `go:embed` |
| Souscription | devis, tarification, acceptation du risque | Go, PostgreSQL |
| Contrats | polices en vigueur, avenants, échéances, résiliations | Go, PostgreSQL |
| Sinistres | déclarations, dossiers, expertises, décisions | Go, PostgreSQL |
| Indemnisation | décomptes, règlements, recours | Go, PostgreSQL |
| Redpanda | garde le journal des événements de chaque contexte, que les autres lisent et relisent | streaming (protocole Kafka) |
| NATS JetStream | porte les commandes et les réponses des processus entre contextes | messagerie |
| Keycloak | authentifie assurés, gestionnaires et experts | OpenID Connect |

## Trois règles d'architecture

Trois règles viennent directement du DDD, et le livre s'y tient :

1. **Une base par contexte.** Le service des sinistres ne lit jamais la base
   des contrats. S'il a besoin d'un contrat, il le demande, ou il garde la
   copie que les événements lui ont apportée. Sinon, les deux modèles se
   soudent par la base, et le [chapitre I.1](../../pourquoi-ddd/) recommence.
2. **Les contextes se parlent par API ou par événements.** Une API pour une
   question qui attend une réponse ; un événement pour un fait accompli
   (« contrat résilié », « indemnité décidée »), que les autres contextes
   traitent à leur rythme.
3. **Le navigateur ne parle qu'au BFF.** Les services restent internes ; le
   BFF garde les jetons d'authentification côté serveur, et donne à l'écran
   les données sous la forme dont il a besoin.

## Ce qui peut encore changer

> [!WARNING]
> Le découpage en quatre services est une **hypothèse**, pas un résultat.
> Il vient de la lecture du domaine faite au chapitre I.2. Les ateliers de la
> partie II et le découpage de la partie III peuvent le changer : fusionner
> contrats et souscription, séparer l'expertise des sinistres, ajouter un
> contexte de tarification. Le livre dira, le moment venu, ce qui a changé et
> pourquoi.

Annoncer le découpage avant les ateliers, c'est exactement l'erreur que le
DDD cherche à éviter. On le fait ici pour donner une carte au lecteur, en
sachant qu'elle est provisoire. Dans un vrai projet, on la dessinerait après
l'Event Storming.

De même, plusieurs services ne sont pas une obligation. Les mêmes contextes
pourraient vivre en modules d'un seul binaire, un **monolithe modulaire**,
avec les mêmes règles : un modèle et des tables par module, des appels par
interfaces. Le livre déploie des services séparés pour montrer l'intégration
par événements et le déploiement de bout en bout, pas parce que le DDD
l'exige.

Suite : [Les outils et les exemples](../outils/).
