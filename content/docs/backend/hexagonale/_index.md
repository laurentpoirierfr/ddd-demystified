---
title: "V.1 L'architecture hexagonale"
bookCollapseSection: true
weight: 1
---

# Chapitre V.1 — L'architecture hexagonale

Le modèle de la partie IV est une bibliothèque : un agrégat `Contrat`, ses
objets-valeurs, ses événements, et des tests. Pour servir la compagnie, il
lui faut une API, une base, une messagerie, un worker. L'**architecture
hexagonale** (Alistair Cockburn l'appelle « ports et adaptateurs ») dit où
mettre chacun : le domaine au centre, qui ne dépend de rien ; autour, les cas
d'usage et les interfaces dont ils ont besoin ; à l'extérieur, la technique
qui les implémente.

## Le fil rouge : du modèle au service Contrats

Le contexte Contrats devient un service, `exemples/contrats`, construit à
partir du squelette `go-api-skeleton` : une API HTTP où le service
commercial souscrit et fait évoluer les contrats, PostgreSQL pour les
garder, un broker pour annoncer chaque changement aux autres contextes, et un
worker qui écrit à l'assuré. Le domaine est celui du chapitre IV.2, déplacé
tel quel.

| Situation | Ce qui peut mal tourner |
|---|---|
| La règle du plafond est écrite dans le gestionnaire HTTP | Le worker, qui ne passe pas par HTTP, l'ignore ; la tester demande un serveur (le devis enfoui du chapitre IV.5) |
| Le domaine importe le pilote PostgreSQL pour se charger lui-même | Tester une règle demande une base ; changer de base touche au modèle |
| Le dépôt en mémoire des tests a sa propre logique | Les tests passent, la production refuse : le verrou optimiste ou l'annulation ne se comportent pas pareil |

Résultats clés des démonstrations (Go 1.27.5, module `exemples/contrats`, relancées à la fin de la partie V) :

| Mesure | Résultat |
|---|---|
| Imports du domaine | aucune bibliothèque tierce, aucun paquet hors du domaine |
| Lignes de Go, hors tests et code généré | domaine 2 059, cas d'usage 1 431, adaptateurs 3 788, plateforme 987, programmes 610 |
| Un domaine qui importe `pgx` | refusé par un test, avec la règle enfreinte |
| Suite de contrat des dépôts (9 cas) | identique en mémoire (0,2 s) et sur PostgreSQL (7,2 s, conteneur compris) |
| Domaine, cas d'usage et API, sans base ni broker | 30 tests, moins d'une seconde |

## Plan du chapitre

1. [Le domaine au centre](couches/) : les couches du service, et la règle
   de dépendance vérifiée par un test.
2. [Ports et adaptateurs](ports/) : les interfaces écrites par le centre,
   et deux adaptateurs qui passent la même suite de contrat.
3. [Un cas d'usage de bout en bout](cas-d-usage/) : lire, décider,
   enregistrer et publier dans une transaction ; ce que fait chaque couche.
