---
title: "V.3.3 Les erreurs du métier en HTTP"
weight: 3
---

# V.3.3 Les erreurs du métier en HTTP

## Un format : RFC 9457

Toutes les erreurs de l'API suivent la RFC 9457 (« Problem Details for
HTTP APIs ») : un corps `application/problem+json` avec un `type` qui
identifie le problème, un `title` et un `status`, un `detail` pour la
personne, et ici une liste `errors` pour les champs en cause. Un client
écrit une seule fois le code qui lit une erreur, quelle que soit la route.

Le choix du statut dit **qui doit agir** :

| Statut | Signifie | Qui agit |
|---|---|---|
| 422 | la demande est mal formée : un champ manque, a le mauvais format, ou est refusé par le domaine | le client corrige sa demande |
| 409 | la demande est bien formée, mais l'état du contrat la refuse : une règle, un contrat résilié, un numéro déjà pris | la personne change sa décision |
| 412 | la demande se fondait sur une version du contrat qui n'est plus la bonne | la personne relit, puis redécide |
| 404 | le contrat n'existe pas | — |
| 500 | une panne ; le détail reste dans le journal, jamais dans la réponse | l'exploitation |

## Les refus, vus du client

La démonstration envoie six demandes refusées et affiche ce que reçoit le
client ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== TestLesRefusEnHTTP
  mal formée (schéma)   422 Unprocessable Entity — demande invalide
            body.plafond_centimes : expected number >= 0
  mal formée (domaine)  422 Unprocessable Entity — demande invalide
            body.adresse : de 1 à 300 caractères
  règle du contrat      409 Règle du contrat — le plafond dépasse la valeur déclarée du bien : degat-des-eaux, 990 000,00 € pour un bien de 300 000,00 €
            type : urn:contrats:regle:plafond-superieur
  version dépassée      412 Precondition Failed — le contrat a changé depuis votre lecture : relisez-le
  contrat inconnu       404 Not Found — contrat introuvable
  déjà existant         409 Conflict — un contrat porte déjà ce numéro
```

Les deux premières lignes ont la même forme, que le refus vienne du schéma
(Huma, avant le domaine) ou du domaine (une adresse faite d'espaces) : le
client n'a pas à savoir quelle couche a refusé. Les messages du schéma
restent en anglais, ceux de Huma ; une API destinée au public les
traduirait.

## Un code par règle

La troisième ligne est la plus importante. Le premier jet de la
démonstration rendait « 409, le plafond dépasse la valeur déclarée du
bien », sans dire de quelle garantie ni de quels montants : le détail du
domaine était perdu en route, et l'écran n'avait qu'une phrase à afficher.
Deux changements l'ont corrigé :

- **chaque règle du domaine a un code stable**, à côté de son message :

  ```go
  ErrPlafondSuperieur  = regle("plafond-superieur", "le plafond dépasse la valeur déclarée du bien")
  ErrCatNatObligatoire = regle("catnat-obligatoire", "la garantie catastrophe naturelle accompagne toute garantie de dommages aux biens")
  ```

- **`contrat.Refus(err)`** rend le code et le message le plus précis, avec
  le détail du cas (« degat-des-eaux, 990 000,00 € pour un bien de
  300 000,00 € »), et l'adaptateur HTTP le place dans le problème :

  ```go
  case refus:
  	return &huma.ErrorModel{Type: TypeRegle + code, Title: "Règle du contrat",
  		Status: http.StatusConflict, Detail: motif}
  ```

Le `type`, `urn:contrats:regle:plafond-superieur`, s'adresse aux
programmes : l'écran peut réagir au code, par exemple proposer d'ajouter la
garantie catastrophe naturelle quand le refus est `catnat-obligatoire`. Le
`detail` s'adresse à la personne. Le message peut être reformulé demain
sans casser l'écran ; le code, non : il fait partie du contrat d'API, au
même titre qu'un champ. C'est le langage du domaine qui va jusqu'à l'écran,
le sujet du chapitre VI.3.

## Le dialogue de l'ETag

Chaque contrat lu porte sa version dans l'en-tête `ETag`. Un client qui
veut être sûr de modifier ce qu'il a vu la renvoie dans `If-Match`. Deux
conseillers ouvrent le contrat de Mme Martin ([`resultats.txt`](resultats.txt)) :

```text
== TestDialogueETag
  conseillère A lit           ETag "1"
  conseiller B lit            ETag "1"
  A : plafond 5 000 €         If-Match "1" → 200, ETag "2"
  B : plafond 3 000 €         If-Match "1" → 412
  B relit                     ETag "2", plafond 500000 centimes
```

Le conseiller B voulait 3 000 € en voyant 2 000 € ; il en trouve 5 000. Son
écriture ne remplace pas en silence celle de A : il reçoit 412, relit, et
décide à nouveau. C'est la différence avec la relance automatique du
chapitre V.2.3 : sans `If-Match`, le service relance une commande devancée
par une autre, parce qu'il peut refaire décider le domaine ; avec
`If-Match`, la décision était humaine, et c'est à l'humain de la reprendre.

## Ce qu'il faut retenir du chapitre

- **Une route par commande du métier** : six routes, six événements ;
  l'intention de la personne traverse le service au lieu d'être devinée à
  partir d'un document modifié.
- **Le contrat OpenAPI est généré du code et versionné** : un test refuse
  tout écart, et un champ renommé apparaît en quatre lignes dans la revue,
  avant de casser un client en production.
- **On ajoute, on ne casse pas** : un changement incompatible est une
  nouvelle version du contrat, servie à côté de l'ancienne.
- **Le statut dit qui doit agir** : 422 le client, 409 la personne, 412 la
  personne après relecture ; toujours en RFC 9457, jamais avec un détail
  interne.
- **Chaque règle du domaine a un code stable** dans le `type` du problème :
  l'écran réagit au code, la personne lit le détail.
