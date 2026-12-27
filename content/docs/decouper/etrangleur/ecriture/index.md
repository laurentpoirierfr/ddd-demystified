---
title: "III.6.2 Un seul propriétaire"
weight: 2
---

# III.6.2 Un seul propriétaire

## Deux systèmes, un contrat

Pendant la cohabitation, un contrat repris existe deux fois : dans le
contexte Contrats, qui fait foi, et dans l'ancien système, que les éditions
et la comptabilité lisent encore. Un avenant doit donc atteindre les deux.
La façon la plus directe est la **double écriture** : l'aiguillage écrit
dans l'un, puis dans l'autre.

```go
if err = a.Ecrire(acl.VersHistorique(c)); err == nil {
	err = n.Ecrire(c)
}
```

Deux bases différentes ne partagent pas de transaction. Si la seconde
écriture échoue, la première est faite : l'appelant reçoit une erreur, et
l'ancien système a pourtant la nouvelle prime. Les deux systèmes divergent,
sans que rien ne le signale.

## Un propriétaire, une file vers l'autre

L'autre façon découle de la page précédente : chaque contrat a **un seul
propriétaire**. L'avenant s'écrit chez lui, et chez lui seul ; c'est cette
écriture qui décide du succès rendu à l'appelant. L'ancien système reçoit
ensuite le contrat par une **file**, reprise jusqu'au succès, dans l'ordre :

```go
if err := g.nouveau.Ecrire(c); err != nil {
	return err
}
if !g.SansRetour {
	g.attente = append(g.attente, acl.VersHistorique(c))
	g.Synchroniser()
}
```

C'est l'outbox du chapitre [V.2.3](../../../backend/persistance/transaction/),
tournée vers l'ancien système : dans un vrai service, la file est une table
écrite dans la même transaction que le contrat, et un worker la vide. Ici,
elle tient en mémoire, et `Synchroniser` s'arrête au premier échec pour
garder l'ordre des avenants d'un même contrat.

## Mesurer

La démonstration, [`demo.sh`](demo.sh), simule mille contrats repris et dix
mille avenants, tirés au hasard. Chaque écriture, dans l'un ou l'autre
système, échoue avec une probabilité donnée ; le tirage a une graine fixe,
et chaque exécution donne les mêmes chiffres
([`simulation.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/anticorruption/etrangleur/simulation.go)) :

```text
1000 contrats repris, 10000 avenants, graine 42
échecs   stratégie            acceptés  refusés partiels en attente  écarts
0,1 %    double écriture          9980       20        8          0       0
0,1 %    propriétaire unique      9993        7        0          0       0
1,0 %    double écriture          9813      187      100          0      14
1,0 %    propriétaire unique      9905       95        0          1       0
5,0 %    double écriture          9098      902      467          0      44
5,0 %    propriétaire unique      9517      483        0          0       0
```

- **acceptés** et **refusés** : ce que l'appelant a reçu ;
- **partiels** : refusés à l'appelant, mais déjà écrits dans l'ancien
  système ;
- **en attente** : à la fin des avenants, avenants encore dans la file ;
- **écarts** : après la dernière synchronisation, contrats dont les deux
  systèmes n'ont pas la même version.

Ce qu'on y lit :

- **la double écriture refuse deux fois plus** : deux écritures, deux
  chances d'échouer. À 1 % d'échecs, 187 refus contre 95 ;
- **elle laisse des écarts, et les cache en partie** : des 100 écritures
  partielles, 14 contrats restent différents d'un système à l'autre ; les
  autres ont été réécrits par un avenant suivant sur le même contrat, qui a
  masqué l'écart, sans que personne ne l'ait vu. À 0,1 %, aucun écart ne
  reste : c'est la chance d'un tirage, pas une garantie ;
- **le propriétaire unique n'a ni écriture partielle ni écart**, quel que
  soit le taux : son seul refus est celui du propriétaire, et rien n'a été
  écrit nulle part ;
- **il a un retard** : un avenant peut attendre dans la file que l'ancien
  système réponde. Les éditions de l'ancien système voient la nouvelle
  prime un peu plus tard ; aucune ne la perd.

Le retard se mesure et se surveille (la longueur de la file, l'âge de son
plus vieil élément) ; un écart de la double écriture ne se voit qu'en
comparant les deux bases, contrat par contrat.

## Et les lectures ?

Le même principe vaut pour les lectures : un contrat se lit chez son
propriétaire. Lire dans l'ancien système un contrat repris, c'est lire une
copie qui peut avoir un avenant de retard, le temps de la file. Les
traitements qui restent dans l'ancien système (éditions, comptabilité)
acceptent ce retard ; un écran qui vient de confirmer un avenant à l'assuré
ne le peut pas, et passe par l'aiguillage.

La sortie complète est dans [`resultats.txt`](resultats.txt).
