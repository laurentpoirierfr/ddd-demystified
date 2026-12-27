---
title: "V.11 L'event sourcing"
bookCollapseSection: true
weight: 11
---

# Chapitre V.11 — L'*event sourcing*

Depuis le chapitre V.4, Sinistres range chaque dossier **par son état** :
une ligne de la table `sinistres`, réécrite à chaque commande. Ce qui s'est
passé avant n'en reste que dans l'historique, en phrases, et dans les
événements publiés, qui partent et s'effacent. Ce chapitre essaie l'autre
façon : ranger le dossier **par ses faits**, qui ne se modifient jamais, et
le refaire en les rejouant. La page [V.6.3](../cqrs/reconstruire/) disait
que Sinistres n'en avait pas besoin. On l'essaie quand même, avec les
mêmes tests, pour mesurer ce que cela apporte et ce que cela coûte.

## Le fil rouge : la saisine du médiateur

En juin, Mme Martin saisit le médiateur de l'assurance : son indemnité est
arrivée dix-sept jours après le rapport de l'expert. Le médiateur demande au
service : quand le premier virement est-il parti, de combien, et sur quel
compte ? Pourquoi a-t-il été rejeté ? Combien de temps le dossier est-il
resté bloqué, et où en était-il le 25 mars ? Le dossier S-000001 est
réglé. La table dit le dernier IBAN, et rien du premier.

| Situation | Ce qui peut mal tourner |
|---|---|
| L'état est réécrit à chaque commande | l'IBAN du premier virement est écrasé par le second |
| L'historique est en phrases | l'IBAN y est masqué ; une date se lit, elle ne se calcule pas |
| Les événements publiés partent et s'effacent | l'outbox est vidée par le relais ; le journal ne porte pas l'IBAN |
| Rejouer des faits avec les règles du jour | une indemnité de 2026 recalculée avec la franchise de 2030 |
| Un fait ne se modifie pas | une donnée personnelle ne peut plus être effacée en la réécrivant |

## Résultats clés

Les démonstrations sont des tests de `exemples/sinistres` (Go 1.27.5,
PostgreSQL 17 dans un conteneur Testcontainers), lancés par le
`demo.sh` de chaque page. Les durées sont celles d'un portable, et varient
d'un passage à l'autre ; les dossiers, non (graine fixe).

| Mesure | Résultat |
|---|---|
| Le dossier de Mme Martin, rangé par son état | `regle`, un seul IBAN, le dernier ; 7 lignes d'historique en phrases |
| Le même, rangé par ses faits | 7 faits, de `declare` à `regle` ; les deux IBAN, en entier |
| Le dossier au 25 mars, rejoué | 4 faits, `coordonnees_a_rectifier`, le premier IBAN |
| Six mois de sinistres, rangés des deux façons | 1 808 dossiers, 7 418 faits : 1 808 dossiers identiques |
| Les suites de tests du service et des ports, rangées par les faits | toutes passent, avec et sans instantanés |
| Deux écritures depuis la même lecture | la seconde : `fait 4 déjà écrit : modification concurrente` |
| Lire un dossier de 1 000 faits | 2 à 3 ms, comme par l'état ; un instantané n'y change rien |
| La table `sinistres` refaite à partir des seuls faits | 552 dossiers sur 552 identiques, en 0,1 s |
| Un fait de forme ancienne | relu comme un neuf ; une forme inconnue est refusée |
| La clé du contrat oubliée | l'IBAN effacé de 7 faits qui n'ont pas changé |

![En haut, rangé par son état : la commande fait décider le dossier ; la ligne sinistres est réécrite, l'outbox effacée une fois relayée ; il reste le dernier état et l'historique en phrases. En bas, rangé par ses faits : le dossier enregistre des faits, ajoutés à faits_sinistres et jamais modifiés ; le dossier se rejoue à partir d'eux, la table sinistres en est une projection, les instantanés un cache](faits.svg)

## Plan du chapitre

1. [Ce que l'état oublie](etat/) : le dossier de Mme Martin tel que la
   base le garde, ce que portent les outbox, et les mêmes questions posées
   aux faits.
2. [Le dossier rejoué](rejouer/) : décider puis appliquer, un fait qui
   porte le résultat de la décision, le dépôt d'événements dans PostgreSQL,
   six mois rejoués à l'identique, la concurrence sur le flux.
3. [Ce que cela coûte, et quand le choisir](prix/) : la relecture et les
   instantanés, la projection refaite, la migration des faits, l'effacement
   d'une donnée personnelle, et le verdict pour Sinistres.
