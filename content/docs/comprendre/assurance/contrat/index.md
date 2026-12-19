---
title: "I.2.1 Le contrat et ses garanties"
weight: 1
---

# I.2.1 Le contrat et ses garanties

## Trois rôles, parfois une seule personne

Un contrat d'assurance de biens met en scène trois rôles, que le code doit
distinguer même quand une seule personne les tient :

| Rôle | Qui c'est | Dans le contrat H-1042 |
|---|---|---|
| **Souscripteur** | celui qui signe le contrat et paie la prime | M. Garnier |
| **Assuré** | celui dont les biens ou la responsabilité sont couverts | M. Garnier, et les personnes vivant sous son toit |
| **Bénéficiaire** | celui qui reçoit l'indemnité | M. Garnier, ou le réparateur s'il est payé directement |

Une entreprise qui assure le véhicule de fonction d'un salarié est
souscriptrice ; le salarié qui conduit est assuré. Un modèle qui n'a qu'un
champ `client` ne peut pas le dire.

## Ce que couvre une garantie

Un contrat multirisque habitation regroupe plusieurs **garanties** :
incendie, dégât des eaux, vol, bris de glace, responsabilité civile. Chacune
a ses propres paramètres :

- l'**événement** couvert, et les **exclusions** (le dégât des eaux couvre la
  fuite accidentelle, pas le défaut d'entretien d'une toiture) ;
- la **franchise**, la part du dommage qui reste à la charge de l'assuré ;
- le **plafond**, le montant maximal versé pour un sinistre ;
- pour le mobilier, le **capital déclaré**, la valeur des biens que
  l'assuré a annoncée à la souscription.

Ces paramètres vivent dans deux documents. Les **conditions générales**,
communes à tous les assurés d'un produit, décrivent les garanties, les
exclusions et les règles de calcul. Les **conditions particulières**, propres
à un contrat, disent qui est assuré, quel bien, quelles garanties sont
choisies, et avec quels montants.

## La prime

La **prime** (ou cotisation) est le prix de l'assurance. Elle se paie
d'avance, pour une période, souvent un an, parfois fractionnée en mois. On y
distingue :

- la **prime pure**, le coût attendu des sinistres pour ce risque, calculée
  par les actuaires sur l'historique ;
- les **chargements**, qui couvrent les frais de gestion, la commission de
  l'intermédiaire et la marge ;
- les **taxes**.

La **tarification** est la règle qui calcule la prime à partir du risque :
surface, étage, commune, antécédents. C'est là que la compagnie se distingue
de ses concurrentes : le [chapitre III.1](../../../decouper/) en fera un
domaine cœur.

## La vie d'un contrat

![La vie d'un contrat sur une ligne de temps : devis, souscription, prise d'effet, avenant, échéance, résiliation. Chaque étape produit un document, et la période de garantie va de la prise d'effet à la résiliation.](vie-contrat.svg)

| Étape | Ce qui se passe |
|---|---|
| Devis | la compagnie propose un tarif pour un risque décrit par le prospect |
| Souscription | le prospect accepte, signe les conditions particulières ; il devient souscripteur |
| Prise d'effet | à la date d'effet, les garanties s'appliquent |
| Avenant | un changement en cours de contrat (nouvelle adresse, garantie ajoutée) modifie les conditions particulières et souvent la prime |
| Échéance | chaque année, à l'échéance principale, le contrat se renouvelle et un avis d'échéance appelle la prime |
| Résiliation | à l'initiative de l'assuré ou de la compagnie, le contrat prend fin à une date donnée |

Côté compagnie, la **souscription** désigne aussi le métier qui décide
d'accepter un risque, et à quelles conditions : un service entier, avec ses
règles et ses délégations.

> [!NOTE]
> Depuis la loi Hamon (2014), un particulier peut résilier son assurance
> habitation ou automobile à tout moment après la première année. La
> résiliation n'est donc plus un événement rare, lié à l'échéance : le modèle
> doit la traiter comme un cas courant.

## Les acteurs

| Acteur | Rôle |
|---|---|
| Agent général | représente la compagnie, dont il est le mandataire, auprès des clients |
| Courtier | représente le client, et place son risque auprès de la compagnie de son choix |
| Souscripteur (côté compagnie) | accepte ou refuse les risques, fixe les conditions hors norme |
| Gestionnaire de contrats | traite les avenants, les échéances, les résiliations |
| Gestionnaire de sinistres | instruit les déclarations, décide de la prise en charge |
| Expert | constate et chiffre les dommages, pour le compte de la compagnie |
| Réassureur | assure la compagnie elle-même contre les sinistres de grande ampleur |

Suite : [Du sinistre à l'indemnité](../sinistre/).
