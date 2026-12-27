---
title: "I.2.3 Le vocabulaire qui piège"
weight: 3
---

# I.2.3 Le vocabulaire qui piège

## Quatre dates pour un sinistre

Dans le [chapitre I.1](../../pourquoi-ddd/), le sinistre de H-1042 avait une
date. En réalité, il en a quatre, et chacune répond à une question
différente ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
Sinistre du contrat H-1042, résilié au sam. 28/02/2026
  survenance    ven. 20/02/2026
  connaissance  ven. 27/02/2026
  déclaration   mar. 03/03/2026
  saisie        mer. 04/03/2026
```

| Date | Ce que c'est | Ce qu'elle décide |
|---|---|---|
| Survenance | le jour où l'événement s'est produit | la couverture : le contrat était-il en vigueur ce jour-là ? |
| Connaissance | le jour où l'assuré l'a découvert | le point de départ du délai de déclaration |
| Déclaration | le jour où l'assuré l'a déclaré | le respect de ce délai |
| Saisie | le jour où le gestionnaire l'a enregistré | rien, pour le métier ; c'est une donnée d'audit |

Un programme qui confond deux de ces dates prend une mauvaise décision, sans
erreur ni avertissement :

```text
Question                           date utilisée   réponse
Couvert ?                          survenance      oui
Couvert ?                          saisie          non
Déclaré dans les 5 jours ouvrés ?  connaissance    oui (2 jours ouvrés)
Déclaré dans les 5 jours ouvrés ?  survenance      non (7 jours ouvrés)
```

La date de saisie est la plus tentante : c'est celle que la base remplit
toute seule (`created_at`). C'est aussi la seule qui ne décide rien.

> [!NOTE]
> Le calcul des jours ouvrés de la démonstration ignore les jours fériés.
> Une vraie compagnie a un calendrier, et c'est encore une règle du métier.
> Le [chapitre IV.6](../../../modeliser/) revient sur le temps dans le
> domaine : date d'effet, date de saisie, et l'avenant rétroactif.

## Les mots à double sens

| Mot | Premier sens | Second sens |
|---|---|---|
| Souscripteur | le client qui signe le contrat | le salarié de la compagnie qui accepte les risques (*underwriter*) |
| Souscription | la signature d'un contrat par le client | le service qui décide d'accepter un risque |
| Contrat | pour la souscription : un devis devenu proposition | pour la gestion : la police et ses avenants ; pour les sinistres : la version en vigueur le jour de la survenance |
| Prime | la cotisation payée par l'assuré | la prime pure, coût attendu des sinistres, pour l'actuaire |
| Assuré | la personne couverte | dans le langage courant, le client, souscripteur compris |
| Résiliation | la fin du contrat, à une date d'effet | la demande de résiliation, reçue un autre jour |
| Expert | l'expert mandaté par la compagnie | l'expert d'assuré, mandaté par le client pour défendre ses intérêts |

Aucun de ces doubles sens n'est une erreur. Ils viennent de ce que des
métiers différents regardent le même objet. Le DDD ne cherche pas à imposer
un sens unique à toute la compagnie : il trace des **frontières**, à
l'intérieur desquelles chaque mot a un seul sens. Pour la souscription,
« contrat » veut dire une chose ; pour les sinistres, une autre. Ce sont les
**contextes délimités** de la [partie III](../../../decouper/).

## Un premier glossaire

Le glossaire du livre commence ici. Il servira de base au langage omniprésent
de la [partie II](../../../explorer/), et il est devenu l'[annexe B](../../../annexes/glossaire-assurance/).

| Terme | Définition retenue |
|---|---|
| Contrat | engagement de la compagnie à couvrir un risque, pour une période, contre une prime |
| Garantie | couverture d'un type d'événement, avec sa franchise et son plafond |
| Conditions générales | règles communes à tous les contrats d'un produit |
| Conditions particulières | paramètres propres à un contrat : assuré, bien, garanties, montants |
| Avenant | modification d'un contrat en cours, à une date d'effet |
| Période de garantie | jours pendant lesquels un sinistre survenu est couvert |
| Sinistre | réalisation d'un événement couvert, à une date de survenance |
| Franchise | part du dommage qui reste à la charge de l'assuré |
| Plafond | montant maximal versé pour un sinistre |
| Vétusté | dépréciation d'un bien due à son âge et à son usage |
| Règle proportionnelle | réduction de l'indemnité quand le capital déclaré est inférieur à la valeur réelle |
| Décompte | suite d'étapes qui mène des dommages à l'indemnité |
| Indemnité | somme versée au titre d'un sinistre |

## Ce qu'il faut retenir du chapitre

- **Un contrat a trois rôles, souscripteur, assuré et bénéficiaire**, que le
  modèle distingue même quand une seule personne les tient.
- **Une garantie se définit par son événement, ses exclusions, sa franchise
  et son plafond**, répartis entre conditions générales et particulières.
- **Une indemnité sort d'un décompte en étapes nommées** : valeur à neuf,
  vétusté, règle proportionnelle, franchise, plafond ; une seule case des
  conditions générales y vaut 1 200 € sur le dossier H-2087.
- **Un sinistre a quatre dates qui décident chacune autre chose** : la date
  de saisie, la plus facile à obtenir, est la seule qui ne décide rien.
- **Les mots à double sens ne sont pas des erreurs** : ils signalent des
  métiers différents, donc des contextes différents, que le DDD apprend à
  séparer.
