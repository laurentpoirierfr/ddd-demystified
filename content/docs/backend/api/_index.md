---
title: "V.3 L'API"
bookCollapseSection: true
weight: 3
---

# Chapitre V.3 — L'API

L'API est la frontière la plus visible du contexte Contrats : l'écran des
conseillers, le portail des assurés et les outils des courtiers la
consomment. Elle peut exposer des tables à modifier, ou des **commandes du
métier** ; elle peut renvoyer « 400 Bad Request », ou dire quelle règle du
contrat a refusé la demande, et pourquoi. Ce chapitre construit la seconde
API avec Huma, qui génère son contrat OpenAPI à partir du code Go.

## Le fil rouge : la conseillère et le formulaire du contrat

L'écran de la conseillère affiche le contrat de Mme Martin dans un
formulaire. La tentation est d'envoyer tout le formulaire à chaque
enregistrement, et de laisser le serveur comprendre ce qui a changé.

| Situation | Ce qui peut mal tourner |
|---|---|
| `PUT /contrats/H-1042` avec tout le contrat | Le serveur devine l'intention : déménagement, faute de frappe corrigée, ou réévaluation ? Il publie un « contrat modifié » qui ne dit rien |
| Un champ renommé dans le code | Les clients cassent en production, sans que personne ait vu le changement du contrat d'API |
| Un refus rendu en « 400, invalid request » | L'écran ne sait ni quoi afficher ni quoi proposer ; la conseillère appelle le support |
| Deux conseillers enregistrent le même contrat | La seconde efface la première, ou est relancée sur un état qu'elle n'a pas vu |

Résultats clés des démonstrations (Go 1.27.4, Huma, module
`exemples/contrats`, API sur l'adaptateur en mémoire) :

| Mesure | Résultat |
|---|---|
| Routes de modification | 6 commandes, 6 événements distincts ; la lecture n'en produit aucun |
| Contrat OpenAPI généré | 716 lignes, 8 opérations, 19 schémas, vérifié par un test |
| Un champ renommé | 4 lignes changent dans le contrat ; l'ancien client reçoit 422 (propriété requise absente, propriété inattendue) |
| Refus | 422 pour une demande mal formée, 409 pour une règle (avec son code), 412 pour une version dépassée, 404 |
| Deux écritures fondées sur la même version | la seconde reçoit 412 ; la première est conservée |

## Plan du chapitre

1. [Des commandes plutôt que du CRUD](commandes/) : une route par
   intention du métier, et un événement par route.
2. [Le contrat OpenAPI](openapi/) : généré à partir des types Go,
   versionné, et ce qu'un champ renommé fait aux clients.
3. [Les erreurs du métier en HTTP](erreurs/) : RFC 9457, un code par
   règle, et le dialogue de l'ETag.
