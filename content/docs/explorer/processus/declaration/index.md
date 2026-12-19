---
title: "II.2.2 La déclaration de sinistre"
weight: 2
---

# II.2.2 La déclaration de sinistre

## L'atelier

Le groupe est plus petit qu'à la vue d'ensemble : deux gestionnaires de
sinistres, un expert, la comptable, trois développeurs et la facilitatrice.
On part des événements de la phase Sinistre déjà collés, et l'on remonte
chaque événement vers sa cause, puis vers sa suite. Deux heures suffisent
pour un premier passage ; le groupe y reviendra.

## Le processus complet

![Le processus de déclaration de sinistre en dix colonnes et quatre phases (déclaration, expertise, décision, indemnisation) : les lectures en vert, les acteurs en jaune, les commandes en bleu, les systèmes externes en rose, les événements en orange, les politiques en violet et quatre points chauds en rouge.](tableau.svg)

```text
Tableau : Déclaration de sinistre, processus (niveau processus, 10 colonnes)
  ok      chaque événement est un fait passé
  ok      chaque commande produit un événement
  ok      chaque commande a un déclencheur (acteur ou politique)
  ok      chaque événement a une cause (commande ou système externe)
  ok      chaque politique réagit à un événement
  ok      chaque politique déclenche une commande
Post-it : 10 événements, 10 commandes, 7 politiques, 3 acteurs, 3 systèmes, 4 lectures, 4 points chauds
Phases (4) : Déclaration → Expertise → Décision → Indemnisation
```

([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt))

## Ce que le mur raconte

Lu à voix haute, le mur donne l'histoire de H-2087 :

1. L'assuré consulte ses contrats en cours et **déclare le sinistre**. Dès
   qu'un sinistre est déclaré, **le dossier s'ouvre**, sans attendre
   personne.
2. Dès qu'un dossier est ouvert, la garantie est **vérifiée** sur le contrat
   *à la date de survenance* : la leçon du
   [chapitre I.2](../../../comprendre/assurance/vocabulaire/) est sur le mur.
3. Si les dommages estimés dépassent 1 500 €, un **expert est missionné**
   auprès d'un cabinet extérieur, et l'assuré est **prévenu** par SMS.
4. L'expert consulte le dossier et les photos, et **chiffre les dommages**.
5. Le gestionnaire, au vu des dommages, des garanties et de la franchise,
   **décide la prise en charge**.
6. Dès qu'une prise en charge est décidée, le **décompte est établi** ; dès
   qu'il l'est, l'**indemnité est versée** par la banque ; dès qu'elle l'est,
   le **dossier est clos**.

Le lundi perdu de l'assuré s'explique : au premier passage, aucune politique
ne suivait « Dossier ouvert ». Chacun pensait que l'autre vérifiait la
garantie. Sur le mur corrigé, la règle est écrite, et le logiciel pourra
l'appliquer.

## Ce que le niveau processus fait voir

Trois choses n'apparaissaient pas à la vue d'ensemble.

- **Les décisions humaines et les automatismes se distinguent.** Trois
  commandes ont un acteur (déclarer, chiffrer, décider) ; les sept autres
  sont déclenchées par une politique. Les premières demandent un écran ; les
  secondes, du code qui réagit aux événements.
- **Les systèmes externes sont aux frontières.** Le cabinet d'expertise, le
  service SMS et la banque ne sont pas à nous : on leur envoie une demande,
  et l'on attend une réponse qui peut ne pas venir.
- **Les phases se précisent.** La phase Sinistre de la vue d'ensemble se
  découpe en déclaration, expertise et décision, et le décompte passe dans
  l'indemnisation. C'est une indication de plus pour la
  [partie III](../../../decouper/).

> [!NOTE]
> Le mur ne montre que le chemin principal. Une garantie refusée, un expert
> qui conteste, un assuré qui ne répond pas : chaque variante mérite sa
> propre ligne de temps, souvent sous la principale. Le livre n'en dessine
> qu'une, pour rester lisible ; le point chaud « Si refusée, qui signe le
> courrier ? » rappelle que les autres existent.

Suite : [Les règles qui apparaissent](../regles/).
