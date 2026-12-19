---
title: "III.5.1 Le système historique"
weight: 1
---

# III.5.1 Le système historique

## Ce qu'il exporte

L'ancien système de gestion produit chaque nuit un fichier à point-virgule.
Le programme le lit tel quel, sans rien interpréter, et relève les valeurs
des colonnes codées ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== go run . brut historique/export.csv
9 enregistrements, 11 colonnes
Valeurs des colonnes codées :
  CD_PROD       AUTO MRH
  CD_ETAT       01 02 09
  CD_FRAC       A M T
  LST_GAR       BDG CAT DDE INC RC VOL XXX
  CD_MOTIF_RES  02
Exemple :
  NUM_POL=H-1042 CD_ETAT=01 DT_EFF=20230301 DT_ECH=0301 MT_PRIME=000041200 CD_FRAC=A
```

Rien de tout cela n'est faux : c'est le modèle de l'ancien système, cohérent
avec lui-même. Mais ce n'est pas le langage du contexte Contrats. Personne,
dans l'équipe, ne dit « un contrat en état 09 » ; on dit « un contrat
résilié ». `DT_ECH=0301` est le jour et le mois de l'échéance principale ;
`MT_PRIME` est en centimes, complété de zéros ; `MRH` veut dire
« multirisque habitation ». Et `XXX`, personne ne sait.

## Le risque : devenir conformiste sans le décider

La solution la plus rapide est de lire ces codes là où on en a besoin :

```go
// Ce qu'il ne faut pas faire : le modèle historique dans le domaine.
if contrat.CdEtat == "09" && contrat.DtRes != "" { … }
if strings.Contains(contrat.LstGar, "DDE") { … }
```

Chaque ligne de ce genre fait un pas vers le **conformisme** du chapitre
III.3 : le contexte Contrats adopte le modèle de l'ancien système, code par
code. Au bout d'un an, `"09"` est dans dix fichiers, les tests manipulent
des chaînes de zéros, et l'extinction de l'ancien système, qui devait
simplifier la vie, demande de réécrire le nouveau.

## L'alternative : une frontière qui traduit

La **couche anticorruption** (*anticorruption layer*), décrite par Eric
Evans, est un morceau de code placé à la frontière du contexte, qui traduit
le modèle de l'autre système dans le sien. Elle a trois propriétés :

| Propriété | Ce qu'elle garantit |
|---|---|
| **Seul endroit** qui connaît le modèle historique | les codes ne sortent pas de la couche ; le domaine ne les voit jamais |
| **Traduction explicite** : des tables, pas des devinettes | chaque code a un sens écrit, relu par l'équipe |
| **Refus net** de ce qu'elle ne sait pas traduire | aucun contrat faux n'entre ; l'erreur nomme la valeur en cause |

Le package `historique` lit le fichier sans l'interpréter ; le package
`contrats` ne connaît rien de l'ancien système ; le package `acl` est le
seul qui importe les deux.

Suite : [Traduire à la frontière](../traduction/).
