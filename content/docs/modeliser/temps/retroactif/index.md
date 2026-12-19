---
title: "IV.6.2 L'avenant rétroactif"
weight: 2
---

# IV.6.2 L'avenant rétroactif

## Ce qu'il change

Un avenant rétroactif ne change pas seulement le contrat : il change le sens
de ce qui a été fait depuis sa date d'effet. Le dossier S-0310 a été réglé
avec le plafond connu le jour du règlement ; il doit être revu avec le
plafond réel ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== go run . retroactif
Dossier S-0310 : survenu le 10/03, 2 800 € de dommages, franchise 300 €
  réglé le 20/03 avec le plafond connu alors (2 000,00 €) : 2 000,00 €
  avenant saisi le 05/04, effet au 01/03 : plafond 5 000,00 €
  indemnité due avec le plafond réel             : 2 500,00 €
  complément à verser                            : 500,00 €
```

Le calcul est celui du chapitre IV.1 (`valeur.Indemnite`) : seul change le
plafond qu'on lui donne. La question est de savoir **lequel** donner : le
plafond qui s'appliquait le jour de la survenance, tel qu'on le connaît
au moment du calcul. Le règlement du 20 mars lisait « 10 mars, connu le
20 mars » ; la révision lit « 10 mars, connu le 5 avril ».

## Une politique, déclenchée par un événement

Le complément ne doit pas dépendre de la mémoire d'un gestionnaire. C'est
une politique réactive, au sens du chapitre IV.5 :

> **Quand** un avenant prend effet avant sa date de saisie,
> **alors** revoir les dossiers survenus depuis sa date d'effet.

Pour qu'elle puisse s'écrire, l'événement doit porter les deux dates :
l'avenant émis le 5 avril, à effet au 1er mars. Un événement qui ne porte
qu'une date (« plafond modifié le 5 avril ») ne permet pas de savoir
qu'il est rétroactif. C'est l'enveloppe du chapitre IV.4 : `survenu_le`
dit quand le fait a été enregistré, le contenu dit sa date d'effet.

| Champ | Valeur | Rôle |
|---|---|---|
| `survenu_le` (enveloppe) | 2026-04-05 | quand le système l'a appris |
| `effet` (contenu) | 2026-03-01 | à partir de quand il s'applique |
| `nouveau` (contenu) | 500 000 centimes | la nouvelle valeur |

L'événement `PlafondModifie` du chapitre IV.4 n'a pas encore de champ
`effet` : l'ajouter en fait la version 2 de son schéma (`version_schema`),
que les abonnés pourront adopter à leur rythme.

> [!WARNING]
> L'inverse existe : un avenant rétroactif qui **baisse** un plafond, ou
> qui retire une garantie. Revoir les dossiers déjà réglés à la baisse
> pose une question juridique (peut-on réclamer un trop-perçu ?), que le
> modèle ne tranche pas : il doit seulement la rendre visible, avec les
> deux dates.

Suite : [La bitemporalité](../bitemporel/).
