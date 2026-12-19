---
title: "I.2 Le domaine de l'assurance"
bookCollapseSection: true
weight: 2
---

# Chapitre I.2 — Le domaine de l'assurance

Le fil rouge du livre est une compagnie d'assurance de biens, fictive, qui
assure des habitations et des voitures. Pour modéliser un domaine, il faut
d'abord le connaître un peu : ses objets, ses acteurs, ses calculs, et les
mots qui ne veulent pas dire ce qu'on croit. Ce chapitre donne le minimum de
culture métier pour suivre le reste du livre. Il ne remplace pas un expert :
c'est justement ce que la partie II apprend à interroger.

> [!NOTE]
> Les règles de la compagnie (taux de vétusté, franchises, plafonds) sont
> inventées pour les exemples. Les rares règles de droit citées viennent du
> Code des assurances ; ce livre n'est pas un conseil juridique.

## Le fil rouge : deux dossiers de mars

Deux dossiers arrivent sur le bureau d'un gestionnaire au début de mars 2026.

- Le **contrat H-1042**, résilié au 28 février : la fuite du
  [chapitre I.1](../pourquoi-ddd/), découverte le 27 février en vidant
  l'appartement, déclarée le 3 mars.
- Le **contrat H-2087** : un dégât des eaux le 9 mars, un canapé, des livres
  et les peintures du séjour abîmés. L'expert constate que le mobilier vaut
  bien plus que le capital déclaré à la souscription.

| Situation | Ce qui peut mal tourner |
|---|---|
| Un sinistre a quatre dates (survenance, connaissance, déclaration, saisie) | Le programme prend la mauvaise et refuse un sinistre couvert, ou le déclare hors délai |
| Le mobilier est sous-assuré | L'indemnité est réduite d'un coup, et l'assuré ne comprend pas pourquoi |
| Le même mot désigne deux choses (« souscripteur », « contrat ») | Deux équipes parlent sans se comprendre |

Résultats clés de la démonstration (Go 1.27.4) :

| Calcul | Résultat |
|---|---|
| Décompte H-2087, règle proportionnelle appliquée | 2 700,00 € |
| Même décompte, règle proportionnelle écartée par le contrat | 3 900,00 € |
| H-1042 couvert, selon la date de survenance | oui |
| H-1042 couvert, selon la date de saisie | non |
| Délai de déclaration, compté depuis la connaissance | 2 jours ouvrés : dans le délai |
| Délai de déclaration, compté depuis la survenance | 7 jours ouvrés : hors délai |

## Plan du chapitre

1. [Le contrat et ses garanties](contrat/) : qui signe, qui est assuré, ce
   que couvre une garantie, la prime, et la vie d'un contrat du devis à la
   résiliation.
2. [Du sinistre à l'indemnité](sinistre/) : déclaration, expertise, et le
   décompte de H-2087 étape par étape, de la valeur à neuf à l'indemnité.
3. [Le vocabulaire qui piège](vocabulaire/) : les quatre dates d'un
   sinistre, les mots à double sens, et un premier glossaire.
