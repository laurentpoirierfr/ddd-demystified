---
title: "V.8.3 Suspendre, et répondre à Sinistres"
weight: 3
---

# V.8.3 Suspendre, et répondre à Sinistres

## La suspension, un avenant comme un autre

Une prime impayée ne met pas fin au contrat d'un coup. Le Code des
assurances (article L113-3) encadre les étapes : une mise en demeure, puis
la **suspension** des garanties trente jours plus tard, puis, si rien n'est
payé, la résiliation. Pendant la suspension, le contrat existe encore, mais
il ne couvre plus rien ; le paiement le **remet en vigueur**.

Dans le modèle, la suspension est un changement de plus, daté comme les
autres : `Suspension(motif)` et `RemiseEnVigueur()` basculent l'indicateur
`Suspendu` des versions qui suivent leur date d'effet. Rien d'autre à
inventer : l'historique dit déjà quand, et depuis quand on le sait.

La démonstration, [`demo.sh`](demo.sh), la montre d'abord dans l'agrégat :

```text
== la suspension dans l'agrégat
  suspendu au 01/05 (saisi le 02/05), remis en vigueur au 20/05
    effet du  au     saisie le    remplacée le  garanties
    01/01     —      01/01 09h    02/05 09h     degat-des-eaux 2 000,00 €
    01/01     01/05  02/05 09h    —             degat-des-eaux 2 000,00 €
    01/05     —      02/05 09h    20/05 15h     degat-des-eaux 2 000,00 €, SUSPENDU
    01/05     20/05  20/05 15h    —             degat-des-eaux 2 000,00 €, SUSPENDU
    20/05     —      20/05 15h    —             degat-des-eaux 2 000,00 €
    le 30/04 : couvert true  degat-des-eaux 2 000,00 €
    le 12/05 : couvert false degat-des-eaux 2 000,00 €, SUSPENDU
    le 20/05 : couvert true  degat-des-eaux 2 000,00 €
    remettre en vigueur une seconde fois : contrat non suspendu
--- PASS: TestLaSuspension
PASS
```

La suspension prend effet le 1er mai, et elle est saisie le 2 : elle est
rétroactive, d'un jour. La remise en vigueur, saisie le 20 mai à 15 h,
remplace la version suspendue sans fin par une version suspendue du 1er au
20 mai, suivie d'une version qui couvre. Le 12 mai, le contrat ne couvrait
pas. Remettre en vigueur un contrat qui l'est déjà est refusé.

## Par l'API

L'API s'enrichit de trois routes et d'un champ
([`avenants_test.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/adapters/httpapi/avenants_test.go)) :

- `effet`, facultatif, dans le corps de `PUT …/garanties/{nature}/plafond` :
  absent, l'avenant prend effet le jour de la saisie, comme avant ;
- `POST …/suspension` et `POST …/remise-en-vigueur`, avec leur date
  d'effet ;
- `GET …/couverture?jour=…&connu_le=…`, la question de Sinistres.

```text
== les avenants datés par l'API de Contrats
  le 05/04  PUT  /garanties/degat-des-eaux/plafond
             {"plafond_centimes":500000,"effet":"2026-03-01"}
             → 200, contrat.plafond-modifie.v1 + contrat.avenant-retroactif.v1
  le 02/05  POST /suspension
             {"effet":"2026-05-01","motif":"Prime impayée"}
             → 200, contrat.suspendu.v1 + contrat.avenant-retroactif.v1
  le 20/05  POST /remise-en-vigueur
             {"effet":"2026-05-20"}
             → 200, contrat.remis-en-vigueur.v1
  le 20/05  PUT  /garanties/degat-des-eaux/plafond
             {"plafond_centimes":600000,"effet":"2026-06-01"}
             → 409 Règle du contrat — un avenant prend effet au plus tard le jour de sa saisie : effet le 2026-06-01, saisi le 2026-05-20
                 type : urn:contrats:regle:effet-futur
  la couverture, demandée le 25/05 :
    ?jour=2026-03-10&connu_le=2026-03-20T12:00:00Z  couvert true, dégât des eaux 200000 centimes
    ?jour=2026-03-10                                couvert true, dégât des eaux 500000 centimes
    ?jour=2026-05-12                                couvert false (contrat suspendu), dégât des eaux 500000 centimes
    ?jour=2026-05-25                                couvert true, dégât des eaux 500000 centimes
    ?jour=2025-12-31                                couvert false (le contrat ne courait pas ce jour-là)
--- PASS: TestLesAvenantsDatesParLAPI
PASS
```

L'avenant du 5 avril, la suspension du 2 mai : deux saisies rétroactives,
qui publient chacune leur fait et `contrat.avenant-retroactif.v1`. La
remise en vigueur, saisie le jour de son effet, ne publie que le sien. Un
plafond qui prendrait effet le 1er juin est refusé en `409`, avec le code de
la règle, comme toute règle du contrat (chapitre V.3).

La couverture répond à une question à deux dates. Sans `connu_le`, c'est ce
qu'on sait aujourd'hui ; avec, c'est ce qu'on savait alors : le dossier
réglé le 20 mars l'a été avec un plafond de 2 000 €, que l'API sait encore
retrouver. Hors de la période du contrat, ou pendant une suspension, la
réponse n'est pas une erreur : c'est `couvert: false`, et la raison.

## Ce qu'en fait Sinistres

Sinistres ne demande rien à Contrats : il tient sa propre vue des
couvertures, nourrie par les événements (chapitre V.4). Voici ce qu'il fait
des trois faits de cette histoire
([`avenants_test.go`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/sinistres/internal/adapters/messaging/avenants_test.go)) :

```text
== ce que Sinistres fait de ces faits, tant qu'il ne les a pas appris
  contrat.plafond-modifie.v1     : appliqué
  contrat.avenant-retroactif.v1  : ignoré
  contrat.suspendu.v1            : ignoré
  dégât des eaux le 10/03 : couvert, plafond 5 000,00 €
  dégât des eaux le 12/05 : couvert, plafond 5 000,00 €
--- PASS: TestCeQueSinistresFaitDesAvenantsDates
PASS
```

Il applique le plafond modifié : sa vue du présent est juste. Il ignore les
deux faits qu'il ne connaît pas : c'est la règle du chapitre VIII.7, un nom
inconnu est ignoré, une version inconnue d'un nom connu est refusée. Et le
voilà qui couvre un dégât des eaux du 12 mai, en pleine suspension.

La règle d'ignorer les noms inconnus suppose qu'un fait nouveau ne change
pas le sens de ce qu'on sait déjà. C'est vrai d'un courrier envoyé, d'une
préférence de contact ; c'est faux d'une suspension, qui retire la
couverture que la vue affirme. Deux conséquences :

- **le consommateur apprend d'abord, le producteur publie ensuite.**
  Sinistres doit savoir lire `contrat.suspendu.v1` et
  `contrat.remis-en-vigueur.v1` avant que Contrats ne suspende un seul
  contrat en production. L'ordre de déploiement fait partie du contrat
  entre les deux contextes ;
- **`contrat.avenant-retroactif.v1` porte les versions depuis sa date
  d'effet.** Sinistres peut refaire sa vue du passé, et retrouver les
  dossiers réglés depuis cette date dont l'indemnité change : le
  complément de 500 € du chapitre IV.6.

Sinistres pourrait aussi interroger la couverture de Contrats au moment de
régler, pour en avoir le cœur net. Ce serait coupler son règlement à la
disponibilité de Contrats, ce que le chapitre V.4 a écarté ; la route sert
plutôt les gestionnaires et l'audit. Apprendre les deux faits, et revoir les
dossiers touchés par un avenant rétroactif, est le travail qui reste côté
Sinistres.

La sortie complète est dans [`resultats.txt`](resultats.txt).

## Ce qu'il faut retenir du chapitre

- **L'historique entre dans l'agrégat** : chaque version des garanties
  porte sa période d'effet et sa période de connaissance. Le service répond
  enfin à « que couvrait le contrat ce jour-là ? » et à « que savait-on le
  jour du règlement ? ».
- **Un avenant est un changement, pas une valeur** : il vaut pour toutes
  les versions qui suivent sa date d'effet, sauf celles qu'un avenant déjà
  saisi a rendues sans objet. Et les invariants sont vérifiés sur chaque
  version qu'il touche.
- **La base garde l'invariant bitemporel** : une contrainte d'exclusion sur
  deux intervalles refuse deux versions vraies au même instant pour le même
  jour, quel que soit l'auteur de l'écriture.
- **Le passé qui change est un fait à part** : le fait de l'avenant dit le
  présent, `contrat.avenant-retroactif.v1` dit le passé ; un consommateur
  qui ignore le second garde un présent juste.
- **Ignorer un nom inconnu n'est sûr que s'il ne change pas le sens** : une
  suspension ignorée laisse Sinistres couvrir un contrat qui ne couvre plus.
  Le consommateur apprend le fait avant que le producteur ne le publie.
