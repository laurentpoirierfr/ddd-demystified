---
title: "IV.2 Entités et agrégats"
bookCollapseSection: true
weight: 2
---

# Chapitre IV.2 — Entités et agrégats

Le chapitre IV.1 a construit des valeurs. Le contrat, lui, n'est pas une
valeur : il a un numéro, il déménage, il change de garanties, et c'est
toujours le même contrat. C'est une **entité**. Avec ses garanties, il
forme un **agrégat** : un groupe d'objets modifiés ensemble, derrière une
seule porte d'entrée, la **racine**, qui garde leurs invariants.

## Le fil rouge : la garantie catastrophe naturelle retirée

Un gestionnaire veut alléger un contrat : il retire la garantie
catastrophe naturelle. Le code le permet, puisque la liste des garanties
est publique. Mais la loi lie cette garantie à toute garantie de dommages
aux biens (article L125-1 du Code des assurances) : le contrat est
désormais irrégulier, et personne ne l'a vu.

| Situation | Ce qui peut mal tourner |
|---|---|
| Les garanties sont modifiables hors du contrat | Un invariant qui porte sur plusieurs garanties n'est vérifié par personne |
| Un accesseur rend la liste interne | L'appelant modifie le contrat sans le savoir |
| Le contrat contient tout : dossiers, paiements | Chaque opération charge des dizaines d'objets, et se heurte aux autres |

Résultats clés de la démonstration (Go 1.27.4, programme `exemples/modele`) :

| Mesure | Résultat |
|---|---|
| Contrat sans racine, catastrophe naturelle retirée | accepté |
| Racine aux champs privés, mais accesseur qui rend la tranche interne | plafond modifié de 2 000 € à 900 000 € de l'extérieur |
| Avec la racine | retrait refusé, copie sans effet, plafond au-delà de la valeur du bien refusé |
| Une année simulée, 10 000 contrats : un grand agrégat ou trois petits | 74 conflits contre 3 ; 82,2 entités chargées par opération contre 6,8 |

## Plan du chapitre

1. [Entités et objets-valeurs](entites/) : l'identité qui dure, les
   attributs qui changent.
2. [La racine de l'agrégat](racine/) : une seule porte d'entrée, des
   invariants gardés, tout ou rien.
3. [La taille d'un agrégat](taille/) : un grand ou trois petits, sur une
   année simulée ; les règles de Vaughn Vernon.
