---
title: "II.4 Domain Storytelling et Example Mapping"
bookCollapseSection: true
weight: 4
---

# Chapitre II.4 — Domain Storytelling et Example Mapping

L'Event Storming donne la vue large : toute l'histoire, ses phases, ses
règles. Deux autres ateliers, plus courts, zooment sur un point précis. Le
**Domain Storytelling** fait raconter un cas réel par celui qui le vit, et le
dessine phrase par phrase. L'**Example Mapping** prend une règle, et la fait
préciser par des exemples concrets, jusqu'à ce qu'il n'y ait plus de
désaccord. Les exemples deviennent ensuite des tests.

## Le fil rouge : deux points chauds à résoudre

Deux points chauds des chapitres précédents attendent une réponse :

- « Déclaration par téléphone, qui la saisit ? » : personne, autour du mur,
  ne savait vraiment comment cela se passe ;
- la politique « Si dommages estimés au-delà de 1 500 €, missionner un
  expert », dont le seuil soulevait des questions : avant ou après
  franchise ? Et le vol ?

| Situation | Ce qui peut mal tourner |
|---|---|
| Un processus décrit par ceux qui ne le pratiquent pas | Le logiciel suit la procédure officielle, pas le travail réel |
| Une règle écrite en une phrase | Chacun l'interprète, et le développeur la code à sa façon |
| Des cas limites découverts en production | « 1 500 € pile, expert ou pas ? » : la réponse arrive trop tard |

Résultats clés de la démonstration (Go 1.27.4, programme `exemples/ateliers`) :

| Atelier | Résultat |
|---|---|
| Récit de la déclaration par téléphone | 8 phrases, 5 acteurs dont 2 systèmes, 6 objets de travail |
| Carte de la règle d'expertise | 3 règles, 6 exemples, 2 questions ouvertes |
| Exemples joués contre la version 1 de la règle | ❌ 2 exemples sur 6 échouent |
| Exemples joués contre la version 2 | ✅ 6 sur 6, et les mêmes exemples servent de tests Go |

## Plan du chapitre

1. [Raconter un cas](recit/) : le Domain Storytelling sur la déclaration par
   téléphone, et ce que le récit révèle que le mur ne montrait pas.
2. [Préciser une règle par des exemples](carte/) : l'Example Mapping de la
   règle d'expertise, ses règles, ses exemples et ses questions.
3. [Des exemples aux tests](tests/) : la carte jouée contre deux versions du
   code, et devenue la source des tests.
