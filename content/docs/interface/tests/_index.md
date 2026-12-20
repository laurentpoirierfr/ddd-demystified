---
title: "VI.4 Tester l'interface"
bookCollapseSection: true
weight: 4
---

# Chapitre VI.4 — Tester l'interface

La partie V a testé le domaine (chapitre V.7) : des scénarios given-when-then
sur l'agrégat sinistre, joués en mémoire et sur PostgreSQL. L'interface a ses
propres promesses, que le domaine ne voit pas : ne déclarer qu'une fois,
ranger un refus sous son champ, suivre un dossier qui avance seul, dire
chaque état avec son mot. Elles n'étaient vérifiées jusqu'ici que par les
démonstrations des chapitres VI.2 et VI.3, dans un navigateur, devant le
système complet.

Ce chapitre leur donne des tests, à deux niveaux : des **composants**,
rapides, devant un faux BFF typé par le contrat ; et quelques **parcours**
de bout en bout, devant le vrai système. Puis il regarde, bogue par bogue,
quel niveau attrape quoi.

## Le fil rouge : six bogues dans l'espace assuré

Mme Martin déclare un dégât des eaux, le suit jusqu'au règlement, se trompe
d'IBAN, déclare un vol que son contrat ne couvre pas. Pendant ce temps, six
bogues plausibles se glissent dans le code, un à la fois.

| Situation | Ce qui peut mal tourner |
|---|---|
| L'écran tire une clé neuve après une erreur | une réponse perdue, un nouvel essai, et deux dossiers |
| Les refus ne sont plus rangés sous leur champ | « IBAN invalide » en bas du formulaire, loin du champ à corriger |
| Le suivi s'arrête après un rechargement | « en expertise » affiché d'un dossier réglé |
| Le BFF perd le motif en traduisant | un refus sans explication |
| Le BFF renomme un champ sans régénérer son contrat | « NaN € » à la place de l'indemnité |
| Sinistres oublie la franchise | 2 000 € versés au lieu de 1 700 € pour le dégât des eaux de Mme Martin |

Résultats clés des démonstrations (Vitest 5.1 et Testing Library sur
jsdom, Playwright 1.66 et Chromium, système complet des chapitres V.4 à
VI.3 ; durées compilation comprise, sur une seule machine) :

| Mesure | Résultat |
|---|---|
| Tests de composants | 18, en 2 s, dont le suivi sur une horloge simulée (60 s simulées) |
| Un champ renommé dans le contrat | l'écran, le faux BFF et un test cessent de compiler ensemble |
| Parcours de bout en bout | 3, en 2,8 s de tests, 15,5 s avec la construction et le démarrage du système |
| Bogues de l'écran (3) | tous attrapés par les composants ; 2 échappent aux parcours |
| Bogues hors de l'écran (3) | aucun attrapé par les composants ; chacun par son niveau (domaine, BFF, contrat) et par les parcours |
| Le motif perdu par le BFF | d'abord vu par les seuls parcours ; attrapé ensuite par un test du BFF ajouté pour lui |

## Plan du chapitre

1. [Tester ce que voit l'assuré](composants/) : Vitest et Testing Library,
   chercher comme l'assuré, un faux BFF typé par le contrat, le temps
   simulé.
2. [Le parcours de bout en bout](parcours/) : Playwright devant le système
   complet, trois parcours, attendre sans dormir.
3. [Où tester quoi](pyramide/) : six bogues injectés, quatre niveaux de
   tests, et ce que chacun attrape.
