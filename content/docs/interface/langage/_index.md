---
title: "VI.3 Le langage du métier jusqu'à l'écran"
bookCollapseSection: true
weight: 3
---

# Chapitre VI.3 — Le langage du métier jusqu'à l'écran

Le langage omniprésent (chapitre II.5) est né dans un atelier d'Event
Storming. La partie V l'a mis dans le code : `en_expertise`,
`reglement_demande` et `degat-des-eaux` sont des noms d'états et de
natures dans le domaine de Sinistres. Il lui reste une dernière frontière à
franchir, celle de l'écran. Au chapitre VI.2, l'application de l'espace
assuré redisait ces mots dans ses propres types, écrits à la main : un
`Sinistre` en TypeScript, une liste de natures recopiée, une table de
libellés. Trois copies du langage, que rien ne tenait à jour.

Ce chapitre remplace la copie par une **chaîne de contrats** : chaque maillon
produit le sien à partir de son code, et le maillon suivant s'arrête dès que
le précédent change sans lui.

## Le fil rouge : Sinistres change ses mots

Mme Martin regarde ses sinistres dans son espace. De l'autre côté, l'équipe
Sinistres fait évoluer son contexte, comme tout contexte vivant.

| Situation | Ce qui peut mal tourner |
|---|---|
| Le BFF renomme un champ de sa réponse | l'écran compile, et affiche « NaN € » à la place de l'indemnité |
| Sinistres ajoute un état à son cycle de vie | l'écran affiche un code brut, ou rien, pour les dossiers dans cet état |
| Sinistres publie une nature sans en donner la liste | le BFF et l'écran inventent la leur |
| Sinistres refuse une déclaration | l'écran affiche un message en bas du formulaire, sans dire quel champ corriger |
| Le BFF refuse lui-même une saisie mal formée | un deuxième format d'erreur à traiter |

Résultats clés des démonstrations (Huma v2.41.0, openapi-typescript 7.13.0,
TypeScript 7, Chromium 124 piloté par Puppeteer ; modules
`exemples/sinistres` et `exemples/espace-assure`) :

| Mesure | Résultat |
|---|---|
| Types écrits à la main dans l'application | 0 : tous générés à partir du contrat OpenAPI du BFF (298 lignes, 8 schémas) |
| Un champ renommé dans le BFF | le test du contrat échoue ; une fois le contrat régénéré, `tsc` nomme la ligne de l'écran qui lit l'ancien nom |
| Le même renommage, avec des types écrits à la main | la compilation passe, l'écran affiche « NaN € » |
| Un état ajouté par Sinistres | le test du BFF le voit sans qu'on y touche ; repris dans le contrat du BFF, l'écran ne compile plus tant que l'état n'a ni mot ni explication |
| Un IBAN faux, une date dans le futur | `urn:sinistres:regle:iban-invalide`, `…:survenu-dans-le-futur` : le message s'affiche sous le champ que le refus nomme |
| Une nature inconnue, refusée par le BFF lui-même | le même format (RFC 9457, `errors[].location`) que les refus de Sinistres |

## Plan du chapitre

1. [Un contrat, de bout en bout](contrat/) : le BFF publie son contrat à
   partir de son code, l'application en tire ses types.
2. [Le langage publié](publie/) : les états et les natures de Sinistres,
   vérifiés par le BFF et dits par l'écran, chacun avec son mot.
3. [Les refus du métier](refus/) : un type par règle, un champ par refus,
   et le message à côté du champ.
