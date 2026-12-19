---
title: "I.2.2 Du sinistre à l'indemnité"
weight: 2
---

# I.2.2 Du sinistre à l'indemnité

## Le parcours d'un sinistre

Un **sinistre** est la réalisation de l'événement couvert : la fuite, le vol,
l'incendie. Son parcours dans la compagnie suit presque toujours les mêmes
étapes.

| Étape | Qui | Ce qui est décidé |
|---|---|---|
| Déclaration | l'assuré | quoi, où, quand ; dans un délai fixé par le contrat |
| Ouverture du dossier | le gestionnaire de sinistres | le contrat était-il en vigueur ? la garantie est-elle souscrite ? |
| Expertise | l'expert | les causes, la liste des dommages, leur chiffrage |
| Décision | le gestionnaire | prise en charge ou refus, et le montant |
| Règlement | la comptabilité | le virement à l'assuré ou au réparateur |
| Recours | le service des recours | récupérer la somme auprès du responsable, ou de son assureur |

Le **délai de déclaration** est fixé par le contrat, mais le Code des
assurances (article L113-2) lui impose un minimum : cinq jours ouvrés, deux
pour un vol, comptés à partir du jour où l'assuré a eu connaissance du
sinistre. Une déclaration tardive ne fait perdre la garantie que si le
contrat le prévoit et si la compagnie prouve que le retard lui a causé un
préjudice. La [page suivante](../vocabulaire/) montre pourquoi la date de
départ de ce délai est un piège.

## Le décompte d'indemnité

L'indemnité n'est pas le prix des objets abîmés. Elle sort d'un **décompte**,
une suite d'étapes que le gestionnaire présente à l'assuré. Sur le dossier
H-2087 ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
Canapé et livres, valeur à neuf                     4000,00 €
  vétusté 25 %                                     -1000,00 €
Peintures du séjour, valeur à neuf                  1200,00 €
Mobilier, valeur d'usage                            3000,00 €
  règle proportionnelle 15000,00 € / 25000,00 €    -1200,00 €
Immobilier, valeur d'usage                          1200,00 €
Dommages indemnisables                              3000,00 €
  franchise                                         -300,00 €
Indemnité                                           2700,00 €
```

Chaque ligne est une règle du métier.

- **Valeur à neuf** : le prix de remplacement par un bien neuf équivalent,
  chiffré par l'expert.
- **Vétusté** : la dépréciation due à l'âge et à l'usage. Un canapé de six
  ans ne vaut plus le prix d'un neuf ; l'expert retient ici 25 %. Certains
  contrats garantissent la valeur à neuf et rendent tout ou partie de la
  vétusté, souvent sur présentation de la facture de remplacement.
- **Règle proportionnelle de capitaux** : l'assuré avait déclaré 15 000 € de
  mobilier ; l'expert en constate 25 000 €. La prime a été calculée sur 60 %
  de la valeur réelle, l'indemnité du mobilier est donc réduite à 60 %
  (article L121-5 du Code des assurances). Le bâtiment n'est pas concerné.
- **Franchise** : retirée une fois, sur le total.
- **Plafond** : 5 000 € pour le dégât des eaux ; il ne joue pas ici.

## Une règle que le contrat peut écarter

La règle proportionnelle n'est pas d'ordre public : le contrat peut y
renoncer, et beaucoup de contrats habitation le font, en évaluant le mobilier
par le nombre de pièces plutôt que par un capital. Le même dossier donne
alors un autre montant :

```text
Même décompte, règle proportionnelle écartée        3900,00 €
```

1 200 € d'écart, pour une seule case cochée dans les conditions générales.
C'est le genre de règle qui finit codée en dur dans un programme, et oubliée
dans un autre.

> [!TIP]
> Un décompte est une suite d'étapes nommées, pas une formule. Le programme
> les garde séparées (`exemples/assurance/decompte`) parce que l'assuré, le
> gestionnaire et le médiateur ont besoin de voir chacune : une indemnité qui
> ne s'explique pas est une réclamation assurée.

Suite : [Le vocabulaire qui piège](../vocabulaire/).
