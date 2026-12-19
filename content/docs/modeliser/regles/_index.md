---
title: "IV.5 Règles et politiques"
bookCollapseSection: true
weight: 5
---

# Chapitre IV.5 — Règles et politiques

Toutes les règles ne tiennent pas dans un agrégat. Le calcul d'une prime
n'appartient à aucun contrat : il existe avant lui. L'acceptation d'un
risque non plus. Ces règles sont des **fonctions du domaine** : un risque en
entrée, une décision en sortie, sans base ni réseau. Ce chapitre les sort
des gestionnaires HTTP, les compose, et les teste seules.

## Le fil rouge : le barème qu'on ne savait plus expliquer

Un courtier demande pourquoi la prime de Mme Petit vaut 836,58 €. Le calcul
est dans le gestionnaire HTTP du devis, mêlé à la lecture du formulaire et à
deux requêtes SQL. Personne ne sait le refaire à la main, et le tester
demande un serveur et une base.

| Situation | Ce qui peut mal tourner |
|---|---|
| La règle est dans le gestionnaire HTTP | Pour la tester, il faut un serveur, une base, un formulaire |
| Les règles d'acceptation sont des `if` imbriqués | Un refus ne sait pas dire pourquoi ; la sélection d'une offre recopie les mêmes `if` |
| Le barème change au 1er janvier | Le nouveau tarif s'applique aussi aux contrats qui prennent effet en décembre |

Résultats clés de la démonstration (Go 1.27.4, programme `exemples/modele`) :

| Mesure | Résultat |
|---|---|
| Prime de Mme Petit, barème 2026 | 836,58 €, expliquée en six lignes |
| Dépendances de la règle enfouie | `database/sql`, `net/http`, `encoding/json`, `strconv` |
| Dépendances des règles extraites | le modèle (`contrat`, `valeur`), `fmt`, `time` |
| Cinq prospects | 3 acceptés, 2 refusés avec leurs raisons |
| Portefeuille de 10 000 risques | 6 954 souscriptibles, dont 3 181 éligibles à la nouvelle offre |
| Même risque, effet au 31 décembre ou au 1er janvier | 334,80 € ou 348,84 € |

## Plan du chapitre

1. [Sortir la règle](tarification/) : la tarification en fonction pure, qui
   s'explique.
2. [Les spécifications](specifications/) : des règles d'éligibilité
   composables, pour valider, expliquer et sélectionner.
3. [Politiques et tests](politiques/) : le barème choisi par la date, une
   politique réactive, et des règles testées seules.
