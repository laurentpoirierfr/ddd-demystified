---
title: "IV.3.2 Le verrou optimiste"
weight: 2
---

# IV.3.2 Le verrou optimiste

## Une version, une condition

Le principe tient en deux lignes. Chaque contrat porte une **version**,
lue avec lui. L'enregistrement n'aboutit que si la version en base est
toujours celle qui a été lue, et il l'incrémente
(`exemples/modele/depot/requetes/contrats.sql`) :

```sql
-- name: EnregistrerContrat :execrows
-- Verrou optimiste : n'écrit que si la version n'a pas bougé depuis la
-- lecture, et l'incrémente. Zéro ligne modifiée veut dire « conflit ».
UPDATE contrat
SET assure = @assure, adresse = @adresse, valeur_bien = @valeur_bien,
    fin = @fin, resilie = @resilie, version = version + 1
WHERE numero = @numero AND version = @version;
```

Le dépôt traduit « zéro ligne modifiée » en une erreur du domaine,
`ErrConflit`, et annule la transaction : les garanties ne sont pas
réécrites non plus. Le verrou est dit **optimiste** parce qu'il ne bloque
personne : il parie que les conflits sont rares, et les détecte à
l'enregistrement. Le chapitre IV.2 l'a mesuré : avec de petits agrégats,
ils le sont.

## Le scénario, protégé

([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt))

```text
1. Verrou optimiste
  départ   : version 1, bien 300 000,00 €, plafond incendie 140 000,00 €
  Alice lit le contrat ; Bruno lit le contrat
  Alice : déménagement vers un bien de 150 000 € : ok
  Bruno : plafond incendie porté à 280 000 €     : ok
  Alice enregistre : ok
  Bruno enregistre : refusé : contrat H-1042, version 1 : conflit : le contrat a changé depuis sa lecture
  conflit détecté  : true
  en base  : version 2, bien 150 000,00 €, plafond incendie 140 000,00 €
  Bruno relit et rejoue sa commande
  Bruno relit      : version 2, bien 150 000,00 €, plafond incendie 140 000,00 €
  Bruno : plafond incendie porté à 280 000 €     : refusé : contrat H-1042 : le plafond dépasse la valeur déclarée du bien : incendie, 280 000,00 € pour un bien de 150 000,00 €
```

Le conflit n'est pas la fin de l'histoire : c'est l'occasion de juger le
changement de Bruno sur l'**état réel**. Il relit le contrat, déménagé, et
rejoue sa commande ; l'agrégat la refuse, avec une raison que Bruno peut
comprendre. L'invariant a tenu, sans qu'aucune requête SQL ne le connaisse.

## Rejouer automatiquement

Quand les changements sont compatibles, la reprise peut être automatique :
relire, rejouer la commande, réenregistrer. Chloé ajoute la garantie vol
pendant qu'Alice enregistre le déménagement ([`resultats.txt`](resultats.txt)) :

```text
2. Verrou optimiste, sur des changements compatibles
…
  Chloé lit le contrat, et ajoute la garantie vol : ok
  Alice enregistre : ok
  Chloé enregistre : refusé : contrat H-1042, version 1 : conflit : le contrat a changé depuis sa lecture
  Chloé relit, rejoue et enregistre, essai 2 : ok
  en base  : version 3, bien 150 000,00 €, plafond incendie 140 000,00 €, 4 garanties
```

On rejoue la **commande** (« ajouter la garantie vol »), jamais l'état :
réenregistrer la copie de Chloé effacerait le déménagement, comme sans
verrou. La boucle se borne à quelques essais ; au-delà, le conflit remonte
à l'utilisateur.

| | Verrou optimiste | Verrou pessimiste (`SELECT … FOR UPDATE`) |
|---|---|---|
| Quand il agit | à l'enregistrement | à la lecture |
| Ce qu'il coûte | une colonne, une condition | une transaction ouverte pendant toute la modification |
| Avec un humain entre lecture et écriture | adapté | inadapté : le verrou durerait des minutes |
| Quand les conflits sont fréquents | beaucoup de reprises | attente, mais pas de travail perdu |

> [!TIP]
> La version sert aussi en dehors de la base : l'API la renvoie dans un
> en-tête `ETag`, et le client la rend dans `If-Match`. Le conflit devient
> une réponse `412 Precondition Failed`. Le chapitre V.3 le mettra en place.

Suite : [Le schéma : migrations et sqlc](../migrations/).
