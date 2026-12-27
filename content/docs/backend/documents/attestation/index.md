---
title: "V.13.1 L'attestation, une vue datée"
weight: 1
---

# V.13.1 L'attestation, une vue datée

## Un document n'est pas un agrégat

Une attestation d'assurance dit : tel jour, ce contrat couvrait ce
logement, avec ces garanties. Elle ressemble à une lecture du contrat, et
elle en est une : le paquet
[`document`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/domain/document/attestation.go)
la tire de la **couverture** du chapitre [V.8](../../avenants/dates/), la
réponse à « quelles garanties s'appliquaient tel jour, selon ce qu'on
savait à tel instant ».

```go
func Etablir(c *contrat.Contrat, jour, maintenant time.Time) (Attestation, error) {
	v, err := c.Couverture(jour, maintenant)
	if err != nil {
		return Attestation{}, fmt.Errorf("%w : %w", ErrPasDeCouverture, err)
	}
	if v.Suspendu {
```

Mais une fois remise, l'attestation n'est plus une lecture : c'est un
**fait**, comme un événement. Elle ne change pas quand le contrat change.
Ce n'est pas un agrégat : elle n'a pas d'invariant à protéger dans le
temps, pas de commande, pas de version. On l'établit, on la remet, on la
garde.

La démonstration ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt))
suit l'attestation de Mme Martin. Le PDF remis est à côté :
[`attestation.pdf`](attestation.pdf).

```text
  1. Le 15/03 à 10:00, Mme Martin télécharge son attestation, pour son propriétaire
     | ATTESTATION D'ASSURANCE HABITATION
     | 
     | La compagnie atteste que le contrat H-1042, souscrit par Mme Martin,
     | garantit le logement situé 12 rue des Lilas, Lyon,
     | le 15/03/2026, au titre des garanties suivantes :
     | 
     | - Incendie : plafond 140 000,00 €, franchise fixe 300,00 €
     | - Dégât des eaux : plafond 2 000,00 €, franchise fixe 300,00 €
     | - Catastrophe naturelle : plafond 140 000,00 €, franchise 10 % des dommages, entre 380,00 € et 1 500,00 €
     | 
     | Période du contrat : depuis le 01/01/2026.
     | Établie le 15/03/2026 à 10:00 UTC, pour valoir ce que de droit.
```

## Des octets qui ne dépendent que du contenu

Pour qu'un document se prouve, il faut pouvoir le désigner sans
ambiguïté : par son **empreinte**, le SHA-256 de ses octets. Encore
faut-il que les mêmes faits donnent les mêmes octets. Beaucoup d'outils
d'impression glissent dans le fichier la date du jour, un identifiant tiré
au hasard, la version de l'outil : deux impressions de la même
attestation n'ont alors jamais la même empreinte.

Le paquet
[`pdf`](https://github.com/laurentpoirierfr/ddd-demystified/blob/main/exemples/contrats/internal/adapters/pdf/pdf.go)
écrit le PDF à la main, une centaine de lignes : une page A4, du texte en
Helvetica. La date de création est celle de l'attestation, et
l'identifiant du fichier vient de son contenu :

```go
	// L'identifiant du fichier vient de son contenu, pas du hasard.
	id := sha256.Sum256(b.Bytes())
```

```text
     PDF de 1630 octets, sha256 2153c5cc0082a23e…
     imprimée une seconde fois : sha256 2153c5cc0082a23e…, mêmes octets : true
```

Un vrai service prendrait une bibliothèque, ou un modèle HTML rendu par
un navigateur sans tête. Il devrait alors vérifier la même propriété par
un test : imprimer deux fois, comparer les octets.

## Refaire, ou retrouver ?

En septembre, l'expert pose la question. Le contrat a changé entre-temps :
le vol a été ajouté le 21 mars, et l'avenant du 5 avril a porté le
plafond dégât des eaux à 5 000 €, rétroactivement au 1er mars.

```text
  2. Le 21/03, le vol est ajouté ; le 05/04, l'avenant du courrier égaré porte le plafond dégât des eaux à 5 000 € au 01/03
  3. Le 10/09, l'expert demande : quelle attestation Mme Martin avait-elle en main le 15/03 ?
     refaite le 10/09, pour le 15/03                Dégât des eaux : plafond 5 000,00 €, franchise fixe 300,00 € ; sha256 57a7f4fc15d0bcb4…, celle remise : false
     refaite avec ce qu'on savait le 15/03 à 10:00  Dégât des eaux : plafond 2 000,00 €, franchise fixe 300,00 € ; sha256 2153c5cc0082a23e…, celle remise : true
     la même, avec le modèle de juin                Dégât des eaux : plafond 2 000,00 €, franchise fixe 300,00 € ; sha256 7a7ce32ac06ab4b1…, celle remise : false
     l'archive                                      Dégât des eaux : plafond 2 000,00 €, franchise fixe 300,00 € ; sha256 2153c5cc0082a23e…, archivée le 15/03 10:00
```

Quatre réponses, une seule juste.

- **Refaite aujourd'hui pour le 15 mars**, l'attestation dit 5 000 € :
  c'est vrai du contrat tel qu'on le connaît maintenant, et faux de ce
  que Mme Martin avait en main. C'est l'erreur la plus facile : un
  bouton « télécharger l'attestation » qui la recalcule à chaque clic.
- **Refaite avec ce qu'on savait le 15 mars à 10:00**, elle retrouve les
  mêmes octets. L'historique bitemporel du chapitre V.8 le permet, et
  c'est remarquable. Mais seulement tant que le code n'a pas changé.
- **Avec le modèle de juin** (un titre plus grand, une ligne de pied), les
  mêmes faits donnent d'autres octets. Un libellé corrigé, une police
  changée, une bibliothèque mise à jour : chaque évolution du programme
  rend l'ancien document irreproductible.
- **L'archive** rend le document remis, tel quel.

On ne prouve pas un document en le refaisant : on le **garde**. La
bitemporalité dit ce que la compagnie savait ; seule l'archive dit ce
qu'elle a remis.

## Les attestations qu'on n'établit pas

```text
  4. Les attestations qu'on n'établit pas
     M. Durand, un autre assuré, demande celle de H-1042 : contrat H-1042 : introuvable
     pour le 20/09, après la suspension du 15/09 : pas d'attestation possible : la garantie du contrat H-1042 est suspendue au 20/09/2026
     pour le 20/12/2025, avant la souscription : pas d'attestation possible : contrat H-1042, 2025-12-20 : le contrat ne courait pas ce jour-là
```

M. Durand reçoit « introuvable », et non « interdit » : la règle du
chapitre [VII.3](../../../securiser/autoriser/roles/), qui ne dit pas à un
inconnu qu'un contrat existe. Le service d'attestation n'a pas de règle
d'accès à lui : il lit le contrat avec les droits de celui qui demande, et
n'obtient une attestation que celui qui peut lire le contrat. Un contrat
suspendu, ou un jour hors de sa période, ne donne pas d'attestation : le
document dirait une couverture qui n'existe pas.

> [!NOTE]
> L'attestation montre le nom et l'adresse de l'assuré : ce sont des
> données personnelles, et ce document va être archivé pour des années.
> La page [V.13.3](../archive/) y revient, avec la demande d'effacement de
> Mme Martin.
