---
title: "V.12 Les échéances et les paiements"
bookCollapseSection: true
weight: 12
---

# Chapitre V.12 — Les échéances et les paiements

Un contrat qui couvre doit être payé. Le chapitre [III.1](../../decouper/sous-domaines/)
a rangé l'encaissement des primes parmi les sous-domaines de **support** :
il ne distingue pas la compagnie, et le chapitre III.2 l'a laissé dans le
contexte Contrats. Ce chapitre le construit sobrement, sans le négliger :
peu de règles, mais elles ne pardonnent pas. Un prélèvement en double se
voit sur un relevé de compte, un impayé oublié laisse couvrir un contrat
que personne ne paie.

Il y apparaît aussi une forme de traitement que le livre n'avait pas
encore rencontrée : le **traitement par lots**, déclenché par le
calendrier et non par un événement.

## Le fil rouge : la cotisation d'avril de Mme Martin

Mme Martin paie 365 € par an, en douze prélèvements, le 5 de chaque mois.
Le 5 avril, le prélèvement part chez le prestataire de paiement de la
compagnie. Sa réponse se perd sur le réseau. Le traitement réessaie.
Le 8 avril, le relevé du prestataire dit que le prélèvement est rejeté :
provision insuffisante. Le 15, il est présenté de nouveau, et rejeté
encore. Que doit la compagnie à Mme Martin, et que peut-elle lui
réclamer ?

| Situation | Ce qui peut mal tourner |
|---|---|
| L'émission des appels tombe en panne en cours de route | des appels manquants, ou en double à la relance |
| Le 31 janvier plus un mois | février sans échéance, deux en mars |
| La réponse du prestataire se perd | le prélèvement renvoyé, Mme Martin débitée deux fois |
| Le relevé arrive deux fois, ou porte une ligne inconnue | un paiement compté deux fois, une ligne appliquée à l'aveugle |
| Un prélèvement dont le relevé ne parle pas | personne ne s'en aperçoit |
| Un impayé définitif | la garantie continue de couvrir un contrat non payé |

## Résultats clés

Les démonstrations sont des tests de `exemples/contrats` (Go 1.27.5,
PostgreSQL 17 dans un conteneur Testcontainers), avec un prestataire de
paiement simulé et une horloge qu'on avance à la main.

| Mesure | Résultat |
|---|---|
| 365 € en douze fois | huit fois 30,42 €, quatre fois 30,41 €, 365,00 € en tout |
| Un échéancier ouvert le 31/01 | 28/02, 31/03, 30/04 ; `AddDate` aurait donné le 03/03 |
| 2 000 échéanciers, la base perdue à la 7e transaction, puis relancée | 9 338 appels, 0 en double |
| Deux émissions en même temps | 9 338 appels, 0 en double |
| La réponse perdue, sans clé d'idempotence | Mme Martin débitée deux fois : 60,84 € |
| La même, avec l'identifiant du prélèvement pour clé | un seul débit, 30,42 € |
| Le relevé du 08/04, reçu deux fois | 3 lignes rapprochées, 1 inconnue, 1 écart de montant ; puis 5 déjà appliquées |
| Deux rejets, ou un compte clos | impayé, mise en demeure ; garantie suspendue trente jours plus tard |

![La vie d'un appel de cotisation : émis par lots à partir de l'échéancier, présenté au prestataire avec une clé d'idempotence, payé, représenté sept jours après un premier rejet faute de provision, ou impayé ; trente jours après la mise en demeure, la garantie est suspendue et l'événement contrat.suspendu.v1 publié. La couche anticorruption traduit la clé et les codes de rejet SEPA](appel.svg)

## Plan du chapitre

1. [Appeler les cotisations](appels/) : l'échéancier et ses centimes, le
   dernier jour du mois, l'émission par lots, la panne et la relance, deux
   émissions en même temps ; le traitement par lots dans un monde
   d'événements.
2. [Le prestataire et ses doublons](prestataire/) : la couche
   anticorruption, la réponse perdue, la clé d'idempotence, le relevé
   traduit.
3. [Rapprocher, relancer, suspendre](impayes/) : le relevé confronté aux
   prélèvements, ce qui manque, la représentation, la mise en demeure, la
   suspension de la garantie.
