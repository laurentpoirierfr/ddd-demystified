---
title: "B.1 Le contrat et la prime"
weight: 1
---

# B.1 Le contrat et la prime

## Les rôles et les acteurs

| Terme | Ce que c'est | Où |
|---|---|---|
| **Souscripteur** | celui qui signe le contrat et paie la prime ; côté compagnie, le même mot désigne celui qui accepte les risques (*underwriter*) | [I.2.1](../../../comprendre/assurance/contrat/), [I.2.3](../../../comprendre/assurance/vocabulaire/) |
| **Assuré** | celui dont les biens ou la responsabilité sont couverts | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Bénéficiaire** | celui qui reçoit l'indemnité : l'assuré, ou le réparateur payé directement | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Prospect** | celui qui demande un devis, avant de souscrire | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Agent général** | le mandataire de la compagnie auprès des clients | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Courtier** | le représentant du client, qui place son risque auprès de la compagnie de son choix | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Gestionnaire de contrats** | traite les avenants, les échéances, les résiliations | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Gestionnaire de sinistres** | instruit les déclarations et décide de la prise en charge, sur son portefeuille | [I.2.1](../../../comprendre/assurance/contrat/), [VII.3](../../../securiser/autoriser/) |
| **Expert** | constate et chiffre les dommages pour le compte de la compagnie ; l'*expert d'assuré* défend, lui, les intérêts du client | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Actuaire** | mesure les risques et en tire les tarifs, à partir de la sinistralité | [V.14](../../../backend/analyse/) |
| **Réassureur** | assure la compagnie elle-même contre les sinistres de grande ampleur | [I.2.1](../../../comprendre/assurance/contrat/) |

## Le contrat et ses garanties

| Terme | Ce que c'est | Où |
|---|---|---|
| **Contrat** | l'engagement de la compagnie à couvrir un risque, pour une période, contre une prime ; son sens change d'un contexte à l'autre ([B.3](../contextes/)) | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Multirisque habitation** | le contrat qui regroupe les garanties d'un logement : incendie, dégât des eaux, vol, bris de glace, responsabilité civile | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Garantie** | la couverture d'un type d'événement, avec ses exclusions, sa franchise et son plafond | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Exclusion** | ce que la garantie ne couvre pas, bien que l'événement soit de son type | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Franchise** | la part du dommage qui reste à la charge de l'assuré, retirée une fois sur le total | [I.2.2](../../../comprendre/assurance/sinistre/), [IV.1.3](../../../modeliser/objets-valeurs/franchise/) |
| **Plafond** | le montant maximal versé pour un sinistre, au titre d'une garantie | [I.2.2](../../../comprendre/assurance/sinistre/) |
| **Capital déclaré** | la valeur des biens que l'assuré dit posséder ; s'il est trop bas, la règle proportionnelle s'applique | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Valeur du bien** | ce que vaut le bien assuré, selon l'assuré ; le plafond d'une garantie ne peut pas la dépasser, et l'entrepôt n'en garde que la tranche | [V.8](../../../backend/avenants/), [V.14.2](../../../backend/analyse/pseudonymes/) |
| **Conditions générales** | les règles communes à tous les contrats d'un produit : garanties, exclusions, calculs | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Conditions particulières** | les paramètres propres à un contrat : assuré, bien, garanties choisies, montants | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Période de garantie** | les jours pendant lesquels un sinistre survenu est couvert | [I.2.3](../../../comprendre/assurance/vocabulaire/) |
| **Attestation d'assurance** | le document qui dit qu'un contrat couvre tel bien à telle date ; tirée du contrat, scellée et archivée | [V.13](../../../backend/documents/) |

## La prime

| Terme | Ce que c'est | Où |
|---|---|---|
| **Prime**, **cotisation** | le prix de l'assurance, payé d'avance pour une période | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Prime pure** | le coût attendu des sinistres pour un risque, calculé par l'actuaire | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Chargements** | ce que la prime ajoute à la prime pure : frais de gestion, commissions, marge | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Tarification** | la règle qui calcule la prime à partir du risque : surface, étage, commune, antécédents ; un sous-domaine cœur | [III.1.2](../../../decouper/sous-domaines/types/), [V.9](../../../backend/tarif/) |
| **Devis** | un tarif proposé pour un risque décrit par le prospect, valable un temps | [I.2.1](../../../comprendre/assurance/contrat/), [V.9](../../../backend/tarif/) |

## La vie du contrat

| Terme | Ce que c'est | Où |
|---|---|---|
| **Souscription** | la signature du contrat par le prospect ; côté compagnie, le métier qui décide d'accepter un risque | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Date d'effet** | le jour à partir duquel un contrat, ou un changement, s'applique ; elle peut précéder le jour où on l'apprend | [IV.6.1](../../../modeliser/temps/dates/) |
| **Avenant** | une modification du contrat en cours, à une date d'effet : nouvelle adresse, garantie ajoutée, plafond changé | [IV.6.2](../../../modeliser/temps/retroactif/), [V.8](../../../backend/avenants/) |
| **Avenant rétroactif** | un avenant dont la date d'effet est passée au moment où on le saisit | [IV.6.2](../../../modeliser/temps/retroactif/) |
| **Échéance principale** | le jour anniversaire où le contrat se renouvelle et où la prime de l'année est appelée | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Résiliation** | la fin du contrat, à une date d'effet ; depuis la loi Hamon, un particulier peut résilier à tout moment après la première année | [I.2.1](../../../comprendre/assurance/contrat/) |
| **Suspension** | les garanties ne jouent plus, mais le contrat existe encore ; un sinistre survenu pendant la suspension n'est pas couvert | [V.8.3](../../../backend/avenants/couverture/) |
| **Remise en vigueur** | la fin de la suspension : le paiement de la prime due remet les garanties en jeu | [V.8.3](../../../backend/avenants/couverture/) |

## L'encaissement

| Terme | Ce que c'est | Où |
|---|---|---|
| **Échéancier** | comment la prime se paie : combien par an, en combien de fois, à partir de quand, sur quel mandat | [V.12.1](../../../backend/encaissement/appels/) |
| **Fractionnement** | le paiement de la prime annuelle en plusieurs fois, souvent en douze mensualités | [V.12.1](../../../backend/encaissement/appels/) |
| **Appel de cotisation** | ce que l'assuré doit à une échéance, et où en est son paiement | [V.12.1](../../../backend/encaissement/appels/) |
| **Mandat de prélèvement** | l'autorisation, donnée par l'assuré, de prélever son compte | [V.12.1](../../../backend/encaissement/appels/) |
| **Prélèvement** | la demande, faite à la banque de l'assuré par le prestataire de paiement, de payer un appel | [V.12.2](../../../backend/encaissement/prestataire/) |
| **Rejet** | la réponse de la banque qui refuse un prélèvement, avec un code normalisé : provision insuffisante, compte clos, mandat invalide | [V.12.2](../../../backend/encaissement/prestataire/) |
| **Relevé** | le fichier quotidien du prestataire, une ligne par prélèvement dont le sort est connu : la seule source de vérité sur l'argent | [V.12.3](../../../backend/encaissement/impayes/) |
| **Rapprochement** | confronter le relevé aux appels, pour marquer chacun payé ou rejeté | [V.12.3](../../../backend/encaissement/impayes/) |
| **Impayé** | un appel dont le prélèvement a été rejeté et qui reste dû | [V.12.3](../../../backend/encaissement/impayes/) |
| **Mise en demeure** | la lettre qui réclame la prime impayée ; le Code des assurances (article L113-3) suspend les garanties trente jours plus tard, et permet la résiliation dix jours après | [V.8.3](../../../backend/avenants/couverture/), [V.12.3](../../../backend/encaissement/impayes/) |
