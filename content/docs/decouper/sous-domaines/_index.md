---
title: "III.1 Les sous-domaines"
bookCollapseSection: true
weight: 1
---

# Chapitre III.1 — Les sous-domaines

La compagnie ne fait pas une seule chose : elle tarife, souscrit, gère des
contrats, instruit des sinistres, indemnise, encaisse, tient sa comptabilité,
envoie des courriers. Chacune de ces activités est un **sous-domaine** du
domaine de l'assurance. Elles ne se valent pas : certaines font la
différence face aux concurrents, d'autres sont les mêmes partout. Le DDD
stratégique commence par les distinguer, pour savoir **où investir**.

## Le fil rouge : cinq développeurs pour tout faire

La compagnie dispose de cinq développeurs et d'un budget pour un an. La
liste des besoins tirée des ateliers est longue : tarification, sinistres,
contrats, comptabilité, gestion des identités, courriers, annuaire des
agences. Si chacun reçoit le même soin, rien ne sera bien fait.

| Situation | Ce qui peut mal tourner |
|---|---|
| Tout est traité avec le même soin | La tarification, qui fait la différence, est faite aussi vite que l'annuaire |
| On construit ce qui s'achète | Une équipe passe six mois sur une gestion des identités moins sûre que Keycloak |
| On achète ce qui différencie | La compagnie tarife exactement comme ses concurrents, avec leur progiciel |

Résultats clés de la démonstration (Go 1.27.4, programme `exemples/strategie`) :

| Type | Sous-domaines | Stratégie |
|---|---|---|
| Cœur | tarification, gestion des sinistres, indemnisation, souscription | construire, DDD complet |
| Support | gestion des contrats, recours, encaissement des primes | construire, plus sobrement |
| Générique | identité et accès, comptabilité, courriers et SMS, annuaire | acheter, ou utiliser un service |

## Plan du chapitre

1. [Le problème et la solution](espaces/) : le domaine et ses
   sous-domaines, et pourquoi on les découvre plutôt qu'on ne les choisit.
2. [Cœur, support, générique](types/) : les trois types de sous-domaines,
   notés en atelier et placés sur une carte.
3. [Où investir](investir/) : construire, acheter, sous-traiter ; la
   meilleure équipe sur le cœur ; et un cœur qui se déplace.
