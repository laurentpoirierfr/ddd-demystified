---
title: "B.3 Un mot par contexte"
weight: 3
---

# B.3 Un mot par contexte

Les deux pages précédentes donnent le sens d'un mot pour la compagnie.
Le code, lui, n'a qu'un sens par **contexte** : c'est ce que garde le
glossaire vivant du [chapitre II.5](../../../explorer/langage/), le
fichier
[`glossaire.yaml`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/langage/glossaire.yaml)
rangé dans le dépôt, à côté du code qu'il décrit. Cette page en est la
version publiée, tirée du fichier par le programme qui le vérifie
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)).

## Le glossaire du dépôt

```text
Glossaire : 12 termes dans 4 contextes
Homonyme « Contrat » :
  - contrats : l'engagement en vigueur, avec ses conditions particulières et ses avenants
  - souscription : le devis accepté, au moment de la signature
```

Le seul homonyme est voulu : pour la souscription, le contrat est un devis
qui vient d'être signé ; pour la gestion, c'est l'engagement qui vit, avec
ses avenants. Deux contextes, deux modèles, le même mot.

```text
Contexte souscription (2 termes)
  Devis                code Devis            interdits : quote, cotation
                       un tarif proposé pour un risque décrit par le prospect
  Contrat              code Contrat          interdits : police
                       le devis accepté, au moment de la signature
```

```text
Contexte contrats (2 termes)
  Contrat              code Contrat          interdits : police, policy
                       l'engagement en vigueur, avec ses conditions particulières et ses avenants
  Avenant              code Avenant          interdits : amendment, modification contrat
                       une modification du contrat, à une date d'effet
```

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

```text
Contexte indemnisation (2 termes)
  Décompte             code Decompte         interdits : settlement, calcul indemnisation
                       la suite d'étapes qui mène des dommages à l'indemnité
  Indemnité            code Indemnite        interdits : remboursement, payout
                       la somme versée au titre d'un sinistre
```

La colonne des **interdits** est la plus utile. Elle dit le mot qu'un
développeur prendra spontanément, souvent l'anglais des logiciels
d'assurance, et que le programme refuse dans le code, l'API et les
libellés de l'écran ([II.5.3](../../../explorer/langage/code/)).

## Les mots à double sens

Le glossaire du dépôt ne retient que les mots qui ont posé problème.
D'autres changent de sens sans changer de contexte dans le code, parce que
deux métiers de la compagnie les emploient
([I.2.3](../../../comprendre/assurance/vocabulaire/)) :

| Mot | Pour l'un | Pour l'autre |
|---|---|---|
| Souscripteur | le client qui signe | le salarié qui accepte les risques (*underwriter*) |
| Souscription | la signature du client | le service qui décide d'accepter un risque |
| Prime | la cotisation payée | la prime pure, coût attendu des sinistres, pour l'actuaire |
| Assuré | la personne couverte | le client, dans le langage courant |
| Résiliation | la fin du contrat, à une date d'effet | la demande, reçue un autre jour |
| Expert | l'expert de la compagnie | l'expert d'assuré, mandaté par le client |
| Réclamation | la contestation d'une décision | la déclaration d'un sinistre, pour qui traduit *claim* |

## Ce que les chapitres suivants ont ajouté

Le fichier date des ateliers de la partie II. La partie V a fait entrer
d'autres mots dans le code, qui n'y sont pas encore :

| Contexte | Terme | Dans le code | Mot à éviter | Où |
|---|---|---|---|---|
| contrats | Échéancier | `Echeancier` | *schedule*, plan de paiement | [V.12.1](../../../backend/encaissement/appels/) |
| contrats | Appel de cotisation | `Appel` | facture, *invoice* | [V.12.1](../../../backend/encaissement/appels/) |
| contrats | Prélèvement | `Prelevement` | *direct debit*, paiement | [V.12.2](../../../backend/encaissement/prestataire/) |
| contrats | Suspension | `Suspension` | blocage, gel | [V.8.3](../../../backend/avenants/couverture/) |
| contrats | Attestation | `Attestation` | certificat | [V.13.1](../../../backend/documents/attestation/) |
| entrepôt | Contrat-année | `Exposition`, en contrats-années | nombre de contrats | [V.14.1](../../../backend/analyse/entrepot/) |

C'est le sort ordinaire d'un glossaire : il prend du retard sur le code
dès qu'on cesse de le relire avec lui. La règle du [chapitre
II.5](../../../explorer/langage/glossaire/) s'applique : le mot entre dans
le glossaire dans la même modification que dans le code, et l'expert du
métier valide sa définition.
