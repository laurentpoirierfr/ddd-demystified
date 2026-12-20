---
title: "V.5 Le processus d'indemnisation"
bookCollapseSection: true
weight: 5
---

# Chapitre V.5 — Le processus d'indemnisation

Un sinistre ne se règle pas en une transaction. Entre la déclaration et le
virement, il y a l'expertise, qui prend des jours, et un autre contexte,
Indemnisation, qui paie. La banque peut refuser le virement. Contrats peut
annoncer que le contrat avait pris fin avant le sinistre. L'expert peut ne
jamais rendre son rapport. Ce chapitre construit ce processus comme une
**saga** : une suite d'étapes locales, chacune dans sa transaction, reliées
par des commandes et des réponses, avec ce qu'il faut faire quand une étape
échoue après que les précédentes ont réussi.

## Le fil rouge : le dégât des eaux de Mme Martin, jusqu'au virement

Mme Martin déclare son dégât des eaux. Son contrat le couvre, avec une
franchise de 300 € et un plafond de 2 000 €. L'expert passe et chiffre les
dommages à 3 450 €. Le virement de 2 000 € doit partir sur son compte, une
fois, et un seul.

| Situation | Ce qui peut mal tourner |
|---|---|
| Sinistres appelle Indemnisation en HTTP pour payer | Indemnisation est arrêtée : la demande est perdue, ou le gestionnaire réessaie et l'assurée est payée deux fois |
| La banque rejette le virement : le compte est clos | Le dossier reste « en paiement » pour toujours, et personne ne demande un autre IBAN |
| Contrats annonce une résiliation au 1er mars, pour un sinistre du 7 mars | Le virement est déjà parti ; « annuler la transaction » n'a plus de sens |
| L'expert ne rend pas son rapport | Rien ne se passe : un dossier oublié n'émet aucun message |
| Indemnisation ne répond pas | Faut-il renvoyer la demande, au risque de payer deux fois ? |
| Deux workers surveillent les mêmes délais | La même relance part deux fois |

Résultats clés des démonstrations (Go 1.27.4, PostgreSQL 18 pour le système
complet et 17 pour les tests, Redpanda 25.2, NATS 2.12 avec JetStream,
modules `exemples/sinistres` et `exemples/indemnisation`) :

| Mesure | Résultat |
|---|---|
| Rapport d'expertise → sinistre réglé, par NATS et Indemnisation | 110 ms, sur une seule machine |
| Indemnité de 3 450 € de dommages | 2 000 € : la franchise, puis le plafond |
| Compte clos | rejet, coordonnées à rectifier, puis une deuxième demande, payée |
| Indemnisation arrêtée | la commande attend dans son stream (1 message), et part au redémarrage |
| Après coup | 0 commande dans les streams de NATS ; les événements de Contrats restent dans le journal |
| Résiliation au 1er mars, cinq sinistres à cinq étapes | un dossier inchangé, deux refusés, deux recours |
| Une demande de règlement renvoyée trois fois | reçue 4 fois par Indemnisation, payée une fois |
| Deux workers, 100 échéances | 100 traitées, aucune en double |

## Plan du chapitre

1. [La saga](saga/) : orchestrer ou chorégraphier, le sinistre comme
   orchestrateur, les commandes par NATS, et la saga qui va jusqu'au bout.
2. [Les compensations](compensations/) : la résiliation rétroactive, et
   pourquoi une compensation n'est pas une annulation.
3. [Les délais](delais/) : les échéances, l'horloge, et ce qui arrive
   quand rien n'arrive.
