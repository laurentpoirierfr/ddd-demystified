---
title: "IV.1 Les objets-valeurs"
bookCollapseSection: true
weight: 1
---

# Chapitre IV.1 — Les objets-valeurs

La partie IV écrit en Go le modèle du contexte Contrats. Elle commence par
les plus petites briques : les **objets-valeurs** (*value objects*). Un
montant, une période de garantie, une franchise n'ont pas d'identité : deux
franchises de 300 € sont la même franchise. Ce qui compte, c'est leur
valeur, et qu'elle soit juste.

## Le fil rouge : la franchise et le plafond intervertis

Le dossier H-1042 du chapitre I.1 : 2 800 € de dommages, une franchise de
300 €, un plafond de 2 000 €. L'indemnité attendue est de 2 000 €. Une
fonction à trois `int64` en calcule 300, parce qu'un appel a interverti la
franchise et le plafond ; le compilateur n'y a rien vu.

| Situation | Ce qui peut mal tourner |
|---|---|
| Des montants en `int64` ou en `float64` | Deux paramètres intervertis compilent ; des dommages négatifs passent |
| Des euros en virgule flottante | Une prime répartie en mensualités perd des centimes |
| Une règle de calcul éparpillée | La franchise dépasse les dommages, et l'indemnité devient négative |

Résultats clés de la démonstration (Go 1.27.4, programme `exemples/modele`) :

| Mesure | Types primitifs | Objets-valeurs |
|---|---|---|
| Franchise et plafond intervertis | compile, 300 au lieu de 2 000 | ne compile pas |
| Dommages de 200 € sous une franchise de 300 € | indemnité de −100 | indemnité de 0,00 € |
| Prime de 412 € en 12 mensualités | 411,96 €, 4 centimes perdus | 412,00 € exactement |
| Montant « -20 € » ou « 12,345 € » | accepté | refusé à la construction |

## Plan du chapitre

1. [Le piège des types primitifs](primitifs/) : ce que laisse passer un
   `int64`, et ce qu'un type du domaine interdit.
2. [Valides, immuables, égaux par valeur](construction/) : le montant et la
   période, leurs constructeurs, leurs opérations.
3. [Un objet-valeur qui calcule : la franchise](franchise/) : fixe ou
   proportionnelle, et la règle d'indemnité qui s'en déduit.
