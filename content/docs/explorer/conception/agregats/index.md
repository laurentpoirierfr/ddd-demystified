---
title: "II.3.1 Qui reçoit la commande"
weight: 1
---

# II.3.1 Qui reçoit la commande

## Le post-it jaune pâle

Au niveau conception, on colle sous chaque commande un grand post-it jaune
pâle : l'**agrégat** qui la reçoit. Un agrégat est un groupe d'objets du
métier qu'on traite comme un tout : il a une **racine**, par laquelle passent
toutes les commandes, et il garantit ses règles à chaque modification. Le
[chapitre IV.2](../../../modeliser/) l'écrira en Go ; ici, il n'est encore
qu'un nom et une liste de règles.

La question posée devant chaque commande est : « Qui doit dire oui ou non ?
Qui connaît les règles qui permettent cette commande ? »

## Le premier jet

Le groupe reprend le processus de déclaration et colle ses premiers
agrégats ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

![Le premier jet du niveau conception : quatre colonnes ; « Déclarer le sinistre » est reçu par l'agrégat Sinistre, « Ouvrir le dossier » par l'agrégat Dossier, et deux commandes n'ont pas d'agrégat.](premier-jet.svg)

```text
  ÉCHEC   chaque commande est traitée par un agrégat ou un système
            colonne 3 : « Vérifier la garantie »
            colonne 4 : « Décider la prise en charge »
  ÉCHEC   chaque agrégat a au moins un invariant
            « Dossier »
```

Deux commandes n'ont pas d'agrégat : personne ne sait qui vérifie la garantie
ni qui reçoit la décision. Et l'agrégat « Dossier » n'a aucune règle : il
reçoit une commande, mais ne peut rien refuser.

## Sinistre ou dossier ?

La discussion qui suit est typique du niveau conception. Les développeurs
avaient collé deux agrégats, « Sinistre » et « Dossier », parce que le mur de
processus avait deux événements, « Sinistre déclaré » et « Dossier ouvert ».
La gestionnaire les arrête :

> « Le sinistre, c'est ce qui est arrivé chez l'assuré. Le dossier, c'est
> notre travail dessus. Mais il n'y a jamais un sinistre sans dossier, ni un
> dossier sans sinistre. Et toutes les règles portent sur le dossier : la
> garantie, l'expert, la décision. »

Le sinistre n'a qu'une règle (il a une date de survenance), et il ne change
plus après la déclaration : c'est une donnée du dossier, pas un agrégat. Les
deux se fondent en un seul agrégat, **Dossier de sinistre**, et « Ouvrir le
dossier » disparaît : déclarer un sinistre, c'est ouvrir son dossier.

> [!TIP]
> Deux événements consécutifs et toujours liés (« Sinistre déclaré »,
> « Dossier ouvert ») signalent souvent un seul agrégat, ou un seul
> événement. Demandez : « Peut-on avoir l'un sans l'autre ? »

## Le mur de conception

![Le processus de déclaration au niveau conception, en huit colonnes : cinq commandes reçues par l'agrégat Dossier de sinistre, une par l'agrégat Décompte, deux par des systèmes externes, le cabinet d'expertise et la banque.](tableau.svg)

```text
  ok      chaque commande est traitée par un agrégat ou un système
  ok      chaque agrégat a au moins un invariant
  ok      chaque agrégat décrit reçoit une commande
```

Deux agrégats suffisent pour tout le processus : le **Dossier de sinistre**,
qui reçoit cinq commandes, et le **Décompte**, qui calcule l'indemnité. Deux
commandes vont à des systèmes externes, que nous ne contrôlons pas. Le mur a
aussi perdu une colonne, « Prévenir l'assuré », que le groupe a jugée sans
règle propre : c'est une notification, qui suivra un événement.

La commande de l'expert a changé de nom : « Chiffrer les dommages » est ce
que fait l'expert, chez lui ; ce que reçoit le dossier, c'est son rapport.
La commande devient « Enregistrer le rapport ». Le niveau conception oblige à
dire ce que **le logiciel** reçoit, pas seulement ce que les gens font.

Suite : [Les invariants](../invariants/).
