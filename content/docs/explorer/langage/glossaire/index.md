---
title: "II.5.2 Le glossaire vivant"
weight: 2
---

# II.5.2 Le glossaire vivant

## Ce qu'on y écrit

Un glossaire utile tient en peu de colonnes. Celui de la compagnie
(`exemples/langage/glossaire.yaml`) donne, pour chaque terme d'un contexte :

| Champ | Rôle |
|---|---|
| terme | le mot, tel que le métier le dit |
| définition | une phrase, validée par un expert du métier |
| code | le nom du terme dans le code, l'API et les événements |
| interdits | les mots à ne plus employer à sa place |

Pour le contexte des sinistres ([`demo.sh`](demo.sh),
[`resultats.txt`](resultats.txt)) :

```text
Contexte sinistres (6 termes)
  Dossier de sinistre  code DossierSinistre  interdits : claim, sinistre client, ticket
                       le travail de la compagnie sur un sinistre, de la déclaration à la clôture
  Survenance           code Survenance       interdits : date sinistre, date incident, occurred at
                       le jour où l'événement couvert s'est produit
  Garantie             code Garantie         interdits : couverture, coverage
                       l'engagement de la compagnie pour un type d'événement, avec sa franchise et son plafond
  Prise en charge      code PriseEnCharge    interdits : validation, accord, approval
                       la décision du gestionnaire d'indemniser le sinistre
  Assuré               code Assure           interdits : client, customer
                       la personne dont les biens sont couverts
  Réclamation          code Reclamation      interdits : plainte
                       la contestation, par l'assuré, d'une décision de la compagnie
```

Six termes seulement. Un glossaire n'est pas un dictionnaire du métier : il
ne retient que les mots qui ont posé problème, ou qui structurent le modèle.
Les autres vont de soi.

## Où il vit

Le glossaire vit **dans le dépôt du code**, à côté du modèle qu'il décrit, et
non dans un wiki à part. Trois raisons :

- il change en même temps que le code : renommer `Claim` en
  `DossierSinistre` et mettre à jour le glossaire se font dans la même
  modification, relue ensemble ;
- un programme peut le lire, et vérifier que le code le respecte (page
  suivante) ;
- son historique dit quand et pourquoi un mot a changé.

Ce choix a un coût : le métier ne lit pas un dépôt Git. Le glossaire se
publie donc aussi sous une forme lisible, page web ou document, générée à
partir du fichier. L'[annexe B](../../../annexes/glossaire-assurance/contextes/) de ce livre en est une.

## Qui le tient à jour

| Moment | Ce qui se passe |
|---|---|
| Après un atelier | les mots discutés entrent, avec leur définition validée sur place |
| Pendant le développement | un développeur qui invente un nom pose la question ; la réponse entre dans le glossaire |
| Quand un malentendu est découvert | le terme est redéfini, le code renommé, et l'ancien sens noté en interdit |
| Quand un contexte change de frontière | ses termes sont revus avec ceux du contexte voisin |

Le glossaire appartient à l'équipe du contexte, et chaque définition à un
expert du métier, qui la valide. Un glossaire écrit par les seuls
développeurs redevient vite un jargon technique.

> [!WARNING]
> Un glossaire qui n'est pas relu dérive. Le signe : des termes présents dans
> le code mais absents du glossaire, ou l'inverse. Le premier cas est le plus
> fréquent, et le plus utile à repérer : chaque nom inventé dans le code est
> une question qui n'a pas été posée au métier.

Suite : [Le même mot dans le code, l'API et l'écran](../code/).
