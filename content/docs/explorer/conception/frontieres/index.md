---
title: "II.3.3 Les frontières de cohérence"
weight: 3
---

# II.3.3 Les frontières de cohérence

## Un agrégat, une transaction

L'agrégat est une **frontière de cohérence** : tout ce qu'il contient est
cohérent à la fin de chaque commande, dans une seule transaction. Ce qui est
hors de lui ne l'est pas forcément au même instant ; il le devient un peu
plus tard, quand l'événement a été traité. On parle de **cohérence à terme**
(*eventual consistency*).

Le programme liste les endroits du mur où l'on passe d'un agrégat (ou d'un
système) à un autre ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
Passages d'un agrégat à l'autre (cohérence à terme) :
  - Dossier de sinistre → Cabinet d'expertise, par « Garantie confirmée »
  - Dossier de sinistre → Décompte, par « Prise en charge décidée »
  - Décompte → Banque, par « Décompte établi »
  - Banque → Dossier de sinistre, par « Indemnité versée »
```

À chacun de ces passages, il existe un moment où les deux côtés ne sont pas
d'accord : la prise en charge est décidée, mais le décompte n'est pas encore
établi ; le décompte est établi, mais la banque n'a pas encore viré. Le
groupe doit dire, pour chacun, si ce délai est acceptable.

| Passage | Délai acceptable ? | Ce qu'il faut prévoir |
|---|---|---|
| décision → décompte | oui, quelques secondes ou minutes | rien de visible ; un suivi si le décompte ne vient pas |
| décompte → virement | oui, la banque met un jour ou deux | un état « en cours de paiement » visible de l'assuré |
| virement → clôture | oui | un rejet bancaire doit rouvrir le circuit |
| garantie → expert | oui, le cabinet répond en heures ou en jours | une relance si la mission n'est pas acceptée |

Partout, la réponse est oui : le métier vit déjà avec ces délais, sur papier.
C'est le cas le plus fréquent, et c'est une bonne nouvelle : les agrégats
peuvent rester petits.

## Pourquoi pas un seul gros agrégat ?

Une idée vient vite : mettre le dossier et le décompte dans un même agrégat,
pour que tout soit cohérent d'un coup. Le groupe l'écarte, pour trois raisons.

1. **Aucun invariant ne porte sur les deux.** Les règles du dossier
   (décision unique, garantie vérifiée) et celles du décompte (indemnité
   positive, plafond, étapes conservées) sont indépendantes. Les réunir
   n'ajoute aucune garantie.
2. **Ce ne sont pas les mêmes personnes.** Le dossier est travaillé par les
   gestionnaires de sinistres ; le décompte, par l'indemnisation et la
   comptabilité. Un gros agrégat ferait attendre les uns pendant que les
   autres travaillent, puisqu'une modification verrouille tout l'agrégat.
3. **Ils n'appartiennent sans doute pas au même contexte.** La vue
   d'ensemble avait déjà séparé les phases Sinistre et Indemnisation. Un
   agrégat ne traverse jamais la frontière d'un contexte.

Vaughn Vernon a résumé ces principes dans une série d'articles,
*Effective Aggregate Design* : modéliser dans l'agrégat les vrais
invariants, et seulement eux ; garder les agrégats petits ; désigner les
autres agrégats par leur identifiant, pas par une référence ; et utiliser la
cohérence à terme en dehors de la frontière.

## Le contrat, hors de la frontière

Reste le premier invariant : « la garantie est vérifiée sur le contrat à la
date de survenance ». Le contrat n'est pas dans le dossier ; il appartient au
contexte des contrats. Comment le dossier peut-il garantir une règle qui
porte sur un objet qu'il ne contient pas ?

La réponse retenue : **le dossier garde une copie** des garanties du contrat
telles qu'elles étaient le jour de la survenance, obtenue au moment de la
déclaration. La règle porte alors sur une donnée du dossier, et redevient un
invariant ordinaire. La copie ne suit pas les modifications ultérieures du
contrat, et c'est voulu : un avenant signé après le sinistre ne change pas la
couverture de ce sinistre.

> [!WARNING]
> Une copie est une donnée qui peut devenir fausse. Ici, elle ne le devient
> pas, parce qu'on copie un fait passé (le contrat à une date donnée), qui ne
> change plus. Copier l'état **actuel** d'un objet d'un autre contexte est un
> piège : la copie vieillit dès le lendemain.

## Ce que le mur donne au code

À la fin des trois niveaux, le groupe a ce qu'il faut pour commencer à
modéliser :

| Produit de l'atelier | Ce qu'il devient |
|---|---|
| Les agrégats et leurs commandes | les types et les méthodes de la [partie IV](../../../modeliser/) |
| Les invariants | les vérifications de ces méthodes, et leurs tests |
| Les événements | les événements du domaine ([chapitre IV.4](../../../modeliser/)) |
| Les passages entre agrégats | les événements d'intégration et la saga ([partie V](../../../backend/)) |
| Les phases | les candidats aux contextes délimités ([partie III](../../../decouper/)) |
| Les points chauds restants | les questions à poser avant d'écrire le code |

## Ce qu'il faut retenir du chapitre

- **Le niveau conception ajoute les agrégats** : pour chaque commande, l'objet
  du métier qui la reçoit et peut la refuser.
- **Un agrégat existe pour garantir des invariants**, des règles vraies à tout
  instant ; sans invariant, ce n'est qu'un conteneur de données.
- **Un invariant se distingue d'une politique** : l'un refuse la commande,
  dans la même transaction ; l'autre déclenche la suite, plus tard.
- **L'agrégat est une frontière de cohérence** : au-delà, la cohérence est à
  terme, et le métier dit si le délai est acceptable ; il l'est presque
  toujours.
- **Les agrégats restent petits** : un seul pour le dossier, un autre pour le
  décompte, et une copie datée des garanties plutôt qu'un lien vers le
  contrat vivant.
