---
title: "II.4.2 Préciser une règle par des exemples"
weight: 2
---

# II.4.2 Préciser une règle par des exemples

## Le principe

L'**Example Mapping**, proposé par Matt Wynne en 2015, prend une histoire
(une fonctionnalité, une règle) et la fait préciser en vingt-cinq minutes,
avec quatre couleurs de cartes :

| Carte | Ce qu'elle porte |
|---|---|
| **Jaune** | l'histoire, en haut de la table |
| **Bleue** | une règle, sous l'histoire ; une carte par règle |
| **Verte** | un exemple concret d'une règle, sous elle ; plusieurs par règle |
| **Rouge** | une question à laquelle personne ne sait répondre |

Autour de la table : quelqu'un qui connaît le métier, quelqu'un qui va coder,
quelqu'un qui va tester. La règle du jeu : chaque règle doit avoir au moins un
exemple, et chaque désaccord devient soit un exemple de plus, soit une
question rouge.

## La règle d'expertise

L'histoire : « Missionner un expert selon les dommages estimés à la
déclaration ». La gestionnaire énonce la règle du mur : au-delà de 1 500 €,
un expert. Le testeur demande aussitôt un exemple, puis un autre :

- « 3 000 € de dégât des eaux ? — Expert. — 800 € ? — Pas d'expert. —
  1 500 € pile ? » Silence, puis : « Au-delà, c'est au-delà : pas
  d'expert. » Un exemple vert de plus, qui fixe la borne.
- La développeuse : « Les 1 500 €, c'est avant ou après la franchise ? » La
  gestionnaire : « Avant, toutes taxes comprises : c'est l'estimation de
  l'assuré. » Une **deuxième règle** est née, avec ses exemples.
- L'expert : « Et un vol avec effraction ? On y va toujours, pour constater
  l'effraction. » Une **troisième règle**, que personne n'avait mentionnée
  à l'Event Storming.

La carte, à la fin des vingt-cinq minutes ([`carte.yaml`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/ateliers/expertise/testdata/carte.yaml),
[`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

![La carte d'exemples : l'histoire en jaune ; trois règles bleues (au-delà de 1 500 €, un expert ; le seuil porte sur l'estimation TTC avant franchise ; un vol avec effraction est toujours expertisé), six exemples verts sous elles, et deux questions rouges sur la variation du seuil et sur qui peut le modifier.](carte.svg)

```text
exemples : 6
règles : 3
questions : 2
```

## Lire la carte

La forme de la carte dit si l'histoire est prête à être codée.

| Ce qu'on voit | Ce que cela signifie |
|---|---|
| beaucoup de cartes bleues | l'histoire est trop grosse : la couper |
| beaucoup de cartes rouges | le métier n'est pas prêt : poser les questions d'abord |
| une règle sans exemple | la règle n'est pas comprise |
| peu de cartes, toutes vertes | l'histoire est prête |

Ici, trois règles, six exemples, deux questions. Les deux questions (« Le
seuil change-t-il selon la garantie ? », « Qui peut modifier le seuil, et
comment ? ») n'empêchent pas de coder la règle actuelle : elles repartent
avec un responsable, comme les points chauds de l'Event Storming. La seconde
touche aux droits : modifier un seuil d'expertise change le coût des
sinistres, et ne doit pas être à la portée de tous.

> [!NOTE]
> Les exemples sont écrits avec les mots du métier : « dégât des eaux »,
> « estimation », « franchise », « vol avec effraction ». Ils enrichissent le
> glossaire du chapitre II.5, et ils serviront tels quels de noms
> de tests.

Suite : [Des exemples aux tests](../tests/).
