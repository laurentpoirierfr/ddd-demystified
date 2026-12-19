---
title: "II.5 Le langage omniprésent"
bookCollapseSection: true
weight: 5
---

# Chapitre II.5 — Le langage omniprésent

Les ateliers de la partie II ont produit des murs, des récits, des cartes. Ils
ont surtout produit des **mots** : « survenance » plutôt que « date du
sinistre », « prise en charge » plutôt que « validation », « dossier de
sinistre » plutôt que « claim ». Le **langage omniprésent** (*ubiquitous
language*) est ce vocabulaire partagé, employé tel quel par le métier, dans
les conversations, dans le code, dans l'API et à l'écran. Eric Evans en fait
le premier outil du DDD : sans lui, chaque traduction entre le métier et le
code est une occasion de malentendu.

## Le fil rouge : « Suivi de ma demande de remboursement »

L'espace assuré, écrit avant les ateliers, affiche à l'assuré de H-2087 un
écran intitulé « Suivi de ma demande de remboursement ». Il appelle une API
qui renvoie un `claimId` et un champ `validated`, servie par un code où le
dossier s'appelle `Claim` et la date de survenance `DateSinistre`. La
gestionnaire, elle, parle de « dossier de sinistre », de « survenance » et de
« prise en charge ». Quatre vocabulaires pour une seule chose.

| Situation | Ce qui peut mal tourner |
|---|---|
| Un mot anglais traduit au hasard (« claim » → « réclamation ») | « Réclamation » veut dire contestation, en assurance : l'écran annonce un litige |
| Un mot, deux sens (« contrat » en souscription et en gestion) | Deux équipes croient parler de la même chose |
| Le code a ses propres mots | Chaque question au métier demande une traduction, et la traduction se trompe |

Résultats clés de la démonstration (Go 1.27.4, programme `exemples/langage`) :

| Vérification | Résultat |
|---|---|
| Glossaire | 12 termes dans 4 contextes, 1 homonyme (« Contrat ») |
| Dossier de sinistre écrit avant les ateliers | ❌ 13 mots interdits : 5 dans le code, 4 dans l'API, 4 à l'écran |
| Le même dossier, réécrit avec le glossaire | ✅ aucun mot interdit |

## Plan du chapitre

1. [Un mot, un sens, par contexte](sens/) : ce qu'est le langage
   omniprésent, les synonymes, les homonymes, et pourquoi le sens dépend du
   contexte.
2. [Le glossaire vivant](glossaire/) : ce qu'on y écrit, où il vit, qui le
   tient à jour, et comment il suit le modèle.
3. [Le même mot dans le code, l'API et l'écran](code/) : un dossier écrit
   avant les ateliers, vérifié contre le glossaire, puis réécrit.
