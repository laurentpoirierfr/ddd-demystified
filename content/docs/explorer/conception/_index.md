---
title: "II.3 Event Storming de conception"
bookCollapseSection: true
weight: 3
---

# Chapitre II.3 — Event Storming de conception

Le niveau processus a dit ce qui se passe et dans quel ordre. Il ne dit pas
**qui garde les règles**. Le niveau conception ajoute la dernière couleur,
les **agrégats** : pour chaque commande, l'objet du métier qui la reçoit,
vérifie qu'elle est permise, et produit l'événement. Avec eux viennent les
**invariants**, les règles qui doivent être vraies à tout instant, et les
**frontières de cohérence**, qui disent ce qui se décide d'un bloc et ce qui
peut attendre.

## Le fil rouge : deux gestionnaires, un dossier

Le dossier de H-2087 est ouvert sur deux écrans. La gestionnaire titulaire
décide la prise en charge ; au même moment, une collègue qui la remplace
enregistre une décision différente. Le lendemain, le dossier porte deux
décisions, et la comptabilité a reçu deux décomptes.

| Situation | Ce qui peut mal tourner |
|---|---|
| Une commande que personne ne reçoit | La règle qui devait la valider n'a pas d'endroit où vivre |
| Une règle qui porte sur deux objets à la fois | On ne peut la garantir qu'en verrouillant les deux, ou pas du tout |
| Un objet qui grossit sans fin | Tout le monde le modifie, et chaque modification bloque les autres |

Résultats clés de la démonstration (Go 1.27.4, programme `exemples/tableau`) :

| Tableau | Règles du niveau conception | Agrégats | Invariants | Passages à cohérence différée |
|---|---|---|---|---|
| Premier jet | ❌ 2 commandes sans agrégat, 1 agrégat sans invariant | 2 | 1 | 1 |
| Déclaration, conception | ✅ | 2 | 8 | 4 |

## Plan du chapitre

1. [Qui reçoit la commande](agregats/) : les agrégats sur le mur, et
   pourquoi « Sinistre » et « Dossier » sont devenus un seul objet.
2. [Les invariants](invariants/) : les règles que chaque agrégat garantit à
   tout instant, et la double décision rendue impossible.
3. [Les frontières de cohérence](frontieres/) : ce qui se décide d'un bloc,
   ce qui suit par événement, et la taille d'un agrégat.
