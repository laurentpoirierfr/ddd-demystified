---
title: "I.1.1 La complexité est dans le métier"
weight: 1
---

# I.1.1 La complexité est dans le métier

## Le même sinistre, trois réponses

La compagnie a une table des contrats, remplie par l'écran de gestion. Trois
équipes en ont besoin pour la fuite du 20 février :

- l'**espace assuré**, écrit par l'équipe web, affiche à l'assuré une
  estimation de son indemnité ;
- le **lot de règlement**, écrit par l'équipe des traitements, prépare
  chaque nuit les virements ;
- l'**export comptable**, écrit par l'équipe décisionnelle, provisionne ce
  que la compagnie devra payer.

Chaque équipe a lu les conditions générales, ou a demandé à quelqu'un, puis a
écrit son calcul. Le contrat n'est qu'une structure de données : il ne sait
rien faire.

```go
// Contrat est une ligne de la table des contrats, telle que l'écran de gestion
// la remplit. Il ne garantit rien : tous les champs sont modifiables.
type Contrat struct {
	Numero            string
	Statut            string // "actif", "resilie"
	DateEffet         time.Time
	DateFin           time.Time // zéro tant que le contrat court
	Franchise         float64   // en euros
	PlafondDegatsEaux float64   // en euros
}
```

![Trois programmes lisent la même table des contrats. L'espace assuré refuse le sinistre, le lot de règlement calcule 1 700 €, l'export comptable 2 500 €, alors que la bonne réponse est 2 000 €.](trois-calculs.svg)

## La démonstration

Le programme `exemples/pourquoi` appelle les trois calculs sur la fuite du
20 février ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) :

```text
espace assuré      refusé : contrat non actif
lot de règlement   1700.00 €
export comptable   2500.00 €
```

Les conditions générales de la compagnie disent pourtant ceci : un sinistre
est couvert s'il est survenu pendant la période de garantie ; la franchise est
retirée des dommages, puis l'indemnité est plafonnée. Soit
min(2 800 − 300, 2 000) = **2 000 €**. Aucun des trois programmes ne donne ce
montant.

## Trois erreurs qui ne sont pas des bugs de code

Chaque calcul compile, passe ses propres tests, et fait ce que son auteur
croyait juste.

| Programme | Ce qu'il fait | Ce que dit le métier |
|---|---|---|
| Espace assuré | refuse si le statut n'est pas `actif` | la couverture dépend de la date du sinistre, pas de l'état du contrat au jour du calcul |
| Lot de règlement | plafonne, puis retire la franchise | la franchise se retire d'abord, le plafond s'applique à l'indemnité |
| Export comptable | retire la franchise | le plafond existe |

Ce ne sont pas des erreurs de Go. Ce sont des **malentendus sur le métier**.
Le mot « résilié » a fait croire qu'un contrat résilié ne couvre plus rien.
L'ordre entre franchise et plafond paraît un détail, et il vaut 300 € ici.
Aucun outil ne les détecte : ni le compilateur, ni les tests écrits par
chaque équipe, ni la revue de code, puisque le relecteur a le même
malentendu.

Le programme montre aussi qu'une donnée absurde passe sans bruit :

```text
Rien n'empêche un contrat incohérent :
H-1043, fini avant d'avoir commencé, franchise -150 :
export comptable   2950.00 € (plus que les dommages)
```

## Complexité essentielle, complexité accidentelle

Fred Brooks distinguait en 1986, dans *No Silver Bullet*, deux sortes de
complexité. La complexité **accidentelle** vient des outils : le pilote de
base de données, la configuration du serveur, le format de sérialisation. On
la réduit avec de meilleurs outils, et elle a beaucoup baissé depuis. La
complexité **essentielle** vient du problème lui-même : une période de
garantie, une franchise, une résiliation qui ne remonte pas dans le temps.
Aucun outil ne la fait disparaître.

Dans un logiciel d'assurance, la complexité essentielle domine. Elle grandit
avec chaque nouvelle garantie, chaque cas limite, chaque loi. Le titre du
livre d'Eric Evans, qui a donné son nom au DDD en 2003, le dit :
*Domain-Driven Design: Tackling Complexity in the Heart of Software*,
s'attaquer à la complexité au cœur du logiciel.

> [!NOTE]
> Martin Fowler appelle ce style le **modèle anémique** (*anemic domain
> model*) : des objets qui ont les noms du métier mais aucun de ses
> comportements, et des règles dispersées dans les services qui s'en servent.
> Il n'est pas faux en soi. Il devient coûteux quand les règles sont
> nombreuses et que plusieurs programmes en ont besoin.

## Ce qui manque

Trois choses manquent à la compagnie, et ce sont les trois réponses du DDD :

1. **Un langage commun** : « résilié », « franchise », « plafond » doivent
   avoir un seul sens, partagé par le métier et par les trois équipes.
2. **Un endroit pour chaque règle** : la règle de couverture doit être écrite
   une fois, par ceux qui la comprennent, et appelée par tous.
3. **Des données qui se défendent** : un contrat qui finit avant d'avoir
   commencé ne doit pas pouvoir exister.

Suite : [Ce que le DDD apporte](../apports/).
