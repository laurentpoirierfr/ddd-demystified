---
title: "V.14.2 Pseudonymiser, et ce qui identifie encore"
weight: 2
---

# V.14.2 Pseudonymiser, et ce qui identifie encore

## L'empreinte n'est pas un pseudonyme

Les actuaires n'ont pas besoin de savoir que le contrat est H-1042. Ils
ont besoin de savoir que ce contrat-ci, et le sinistre de ce contrat-là,
sont le même : un identifiant **stable**, qui relie les lignes, et qui ne
dit pas à qui elles se rapportent. La première idée est de hacher le
numéro : SHA-256 de `H-1042`.

La démonstration ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt))
montre ce que vaut cette idée.

```text
  1. Une empreinte SHA-256 du numéro n'est pas un pseudonyme
     sha256("H-1042") = aadd023ae6c70ea5…
     tous les numéros de 4 à 7 chiffres essayés : 11 110 000 empreintes calculées en 3,9 s
     les 5 001 numéros du portefeuille, retrouvés depuis leur empreinte : 5 001
```

Une fonction de hachage n'a pas de secret : qui connaît le format des
numéros (une lettre, un tiret, quatre à dix chiffres) essaie tous les
numéros, et compare. Avec onze millions de valeurs jusqu'à sept chiffres,
le portefeuille entier se retrouve en quelques secondes. C'est vrai de
tout identifiant à petit espace : un numéro de téléphone, une date de
naissance, un numéro de sécurité sociale.

## Le pseudonyme du coffre

Pour qu'on ne puisse pas essayer, il faut un **secret** : un HMAC, avec
une clé que l'entrepôt n'expose pas. Et pour que l'oubli de la page
suivante fonctionne, cette clé ne doit pas être unique pour tout le
portefeuille : c'est la **clé du contrat dans le coffre**, celle que
Contrats utilise déjà pour sceller les données personnelles de ses
événements (chapitre [VII.5](../../../securiser/donnees/chiffrer/)).

```go
	m := hmac.New(sha256.New, cle)
	m.Write([]byte(usage))
	p := hmac.New(sha256.New, m.Sum(nil))
	p.Write([]byte(valeur))
	return hex.EncodeToString(p.Sum(nil))[:16], nil
```

La clé du contrat n'est pas utilisée telle quelle : on en dérive d'abord
une clé propre à un **usage**. Le même contrat a un autre pseudonyme pour
un autre usage, et deux jeux de données ne se croisent pas par leurs
pseudonymes.

```text
  2. Le pseudonyme de l'entrepôt : HMAC, avec une clé du coffre propre au contrat
     H-1042, usage « entrepot »   : 468c581738e5094a
     H-1042, usage « partenaire » : 4cb18382c1b62ff5
     ses sinistres retrouvés par le pseudonyme : 1, réglé(s) 1 640,00 €
```

Le numéro du sinistre est dérivé de la même clé, celle de son contrat :
le jour où la clé est oubliée, les deux liens tombent ensemble.

> [!WARNING]
> Dans l'exemple, l'entrepôt lit la clé dans la base du coffre et fait le
> calcul lui-même. C'est trop : qui lit la clé peut aussi ouvrir les
> données scellées avec elle. En production, la dérivation se fait **dans**
> le service de gestion de clés (une opération HMAC qui rend le résultat
> sans livrer la clé), et le compte de l'entrepôt n'a que ce droit-là.

## Ce qui identifie sans nom

Un pseudonyme ne suffit pas. Le RGPD le dit à sa manière : des données
pseudonymisées restent des **données personnelles**, parce qu'on peut
encore les rattacher à quelqu'un. Pas seulement avec la clé : avec les
autres colonnes. Ce sont les **quasi-identifiants**, des valeurs qui ne
nomment personne mais qui, croisées avec ce qu'on sait d'ailleurs,
désignent quelqu'un.

```text
  3. Ce qui identifie sans nom : la valeur exacte du bien, telle que les événements la publient
     4 942 biens sur 5 001 ont une valeur que nul autre ne partage (98,8 %)
     l'entrepôt ne garde que la tranche : moins de 200 k€ : 1 523 ; 200 à 400 k€ : 2 734 ; 400 k€ à 1 M€ : 737 ; 1 M€ et plus : 7
```

La valeur exacte d'un bien assuré est presque toujours unique dans le
portefeuille. Croisée avec une annonce immobilière, un acte de vente, ou
simplement ce que tout le village sait du château, elle désigne le bien,
donc son propriétaire. L'entrepôt ne garde donc que la **tranche** : c'est
la règle de **minimisation**, ne garder que ce que l'analyse demande, et
c'est la meilleure des protections, car ce qui n'est pas gardé ne fuit
pas.

## Les petites cases

Même généralisées, les données se publient en tableaux, et un tableau a
des cases. Le château est dans la tranche « 1 M€ et plus », avec six
autres biens.

```text
  4. La sinistralité de 2026 par tranche de valeur, cases de moins de 10 contrats masquées
     degat-des-eaux         moins de 200 k€    1 489 contrats   1 308,9 c.-a.    89 sinistres  fréq.   6,80 %  coût moyen   1 608,99 €
     degat-des-eaux         200 à 400 k€       2 679 contrats   2 349,8 c.-a.   158 sinistres  fréq.   6,72 %  coût moyen   1 445,70 €
     degat-des-eaux         400 k€ à 1 M€        713 contrats     630,7 c.-a.    34 sinistres  fréq.   5,39 %  coût moyen   1 676,72 €
     degat-des-eaux         1 M€ et plus      — moins de 10 contrats, masquée
     incendie               moins de 200 k€    1 489 contrats   1 308,9 c.-a.     4 sinistres  fréq.   0,31 %  coût moyen  32 862,25 €
     incendie               200 à 400 k€       2 679 contrats   2 349,8 c.-a.     4 sinistres  fréq.   0,17 %  coût moyen  29 140,50 €
     incendie               400 k€ à 1 M€        713 contrats     630,7 c.-a.     4 sinistres  fréq.   0,63 %  coût moyen  28 752,00 €
     incendie               1 M€ et plus      — moins de 10 contrats, masquée
     sans le masque, incendie, 1 M€ et plus : 7 contrats, 1 sinistre(s), coût moyen 180 000,00 €
```

Une case de sept contrats et d'un sinistre, c'est l'incendie du château :
son coût, 180 000 €, est une information sur une personne. La règle
appliquée ici est la plus simple : une case de moins de **k = 10**
contrats ne sort pas de l'entrepôt.

Elle ne suffit pas toujours. Le tableau de la page précédente, par
garantie seulement, compte 13 incendies en 2026 ; celui-ci en montre 12
dans les cases visibles : la différence révèle le treizième. Publier les
deux tableaux ensemble, c'est défaire le masque. Les instituts de
statistique masquent alors une seconde case pour empêcher le calcul
(le *masquage secondaire*), ou ajoutent un bruit calibré aux chiffres
publiés (la *confidentialité différentielle*). L'exemple s'arrête au
premier masque ; l'essentiel est de savoir qu'un seul ne suffit pas.
