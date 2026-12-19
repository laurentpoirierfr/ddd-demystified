---
title: "III.5.3 Faire vivre la couche"
weight: 3
---

# III.5.3 Faire vivre la couche

## Tester la traduction

La couche est le seul endroit qui connaît les codes historiques : ses tests
sont la documentation de ces codes. Un test vérifie une traduction réussie,
un autre, en table, vérifie chaque refus ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
== go test -v ./acl
=== RUN   TestTraduitUnContratEnVigueur
--- PASS: TestTraduitUnContratEnVigueur
=== RUN   TestRefuseCeQuElleNeSaitPasTraduire
=== RUN   TestRefuseCeQuElleNeSaitPasTraduire/état_inconnu
=== RUN   TestRefuseCeQuElleNeSaitPasTraduire/garantie_inconnue
=== RUN   TestRefuseCeQuElleNeSaitPasTraduire/date_impossible
=== RUN   TestRefuseCeQuElleNeSaitPasTraduire/résilié_sans_date
=== RUN   TestRefuseCeQuElleNeSaitPasTraduire/prime_nulle
--- PASS: TestRefuseCeQuElleNeSaitPasTraduire
PASS
```

## L'ancien système change

Un jour, l'export contient deux valeurs nouvelles : l'état `05` et la
garantie `PJ`. Personne n'a prévenu : la gestion historique n'a aucune
influence à exercer, ni à subir (chapitre III.3). La couche ne devine pas
([`resultats.txt`](resultats.txt)) :

```text
== go run . traduire historique/export-v2.csv
ok      H-1042 habitation, en vigueur
…
REFUSÉ  H-1500 : traduction : état inconnu "05"
REFUSÉ  H-1501 : traduction : garantie inconnue "PJ"
5 traduits, 2 refusés, sur 7
```

Les cinq contrats connus passent ; les deux nouveaux sont refusés, et le
message nomme la valeur en cause. L'équipe Contrats se renseigne :

| Code | Sens dans l'ancien système | Décision de l'équipe Contrats |
|---|---|---|
| `CD_ETAT=05` | mise en demeure pour prime impayée | le contrat reste en vigueur dans le modèle ; la mise en demeure devient un fait du contrat, avec sa date, d'où se déduit la suspension à venir |
| `PJ` | protection juridique, une garantie nouvelle | une garantie de plus dans le modèle `contrats`, puis une ligne dans la table |

Dans les deux cas, la modification touche la couche, et le modèle seulement
quand le métier lui-même s'enrichit. Le reste du contexte ne voit jamais
`05` ni `PJ`. C'est la propagation arrêtée que montrait la page
[Lire la carte](../../carte/impact/) : un changement de l'ancien système,
une traduction adaptée.

> [!WARNING]
> Une table de traduction avec une valeur « par défaut » (`default:
> EnVigueur`) supprime ce refus, et fait entrer des contrats faux sans
> bruit. Une couche anticorruption n'a pas de valeur par défaut.

## Éteindre l'ancien système

La couche n'est pas éternelle. Tant que l'ancien système vit, elle traduit
son export. Quand ses contrats sont repris un à un dans le nouveau contexte
(à l'échéance, ou par lots), la part qui passe par la couche diminue. Martin
Fowler appelle cette démarche le **figuier étrangleur** (*strangler fig*) :
le nouveau système pousse autour de l'ancien jusqu'à le remplacer. Le jour
où le dernier contrat est repris, on supprime la couche et le package
`historique` : rien d'autre ne les importait.

## Ce qu'il faut retenir du chapitre

- **La couche anticorruption traduit le modèle d'un autre système dans le
  sien**, à la frontière du contexte ; c'est le seul endroit qui connaît
  l'autre modèle.
- **Elle refuse ce qu'elle ne sait pas traduire** : sur neuf
  enregistrements, quatre refus, chacun nommant la valeur en cause ; aucune
  valeur par défaut.
- **Elle traduit, le modèle valide** : les invariants restent ceux du
  contexte, que la couche applique après la traduction.
- **Un changement de l'autre système s'arrête à la couche** : un nouveau
  code ne touche que ses tables, et le modèle seulement si le métier
  s'enrichit.
- **Elle disparaît avec l'ancien système** : le figuier étrangleur reprend
  les contrats peu à peu, puis la couche se supprime d'un bloc.
