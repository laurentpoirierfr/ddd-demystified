---
title: "VII.1 Menaces et exigences"
bookCollapseSection: true
weight: 1
---

# Chapitre VII.1 — Menaces et exigences

Les parties V et VI ont construit un système qui marche : on souscrit, on
déclare, l'expert chiffre, la saga verse l'indemnité, l'assuré suit son
dossier à l'écran. Personne ne s'y est demandé **qui** appelle. Aucun
service ne connaît son appelant, le BFF répond à qui le joint, et chaque
service fait confiance aux messages qu'il lit.

Ce chapitre ne corrige rien encore. Il fait l'inventaire de ce que le
domaine a à perdre, dans un **registre des menaces** versionné avec le code
et vérifié contre les contrats publiés ; il montre ce que le système permet
aujourd'hui ; puis il en tire les exigences que les chapitres suivants
mettront en œuvre.

## Le fil rouge : la fraude à l'indemnisation

Un fraudeur connaît le numéro de contrat de Mme Martin. Il déclare un dégât
des eaux à sa place, avec son propre IBAN ; il chiffre lui-même les
dommages ; la saga lui vire l'indemnité. Un autre, dans le réseau de la
compagnie, publie un faux contrat sur le journal et y déclare un vol. Un
gestionnaire, lui, relève un plafond au-delà de sa délégation.

| Situation | Ce qui peut mal tourner |
|---|---|
| Un inconnu sur Internet ouvre l'espace assuré | il lit l'espace d'un autre, et la liste des assurés |
| Il déclare chez Mme Martin | l'indemnité part vers son IBAN |
| L'assuré, dans le réseau, appelle Sinistres | il expertise lui-même son dossier |
| Un service publie sur le journal contrats | Sinistres couvre un contrat qui n'existe pas |
| Un gestionnaire ajoute le vol la veille d'un vol | rien ne dit qui l'a fait, ni sur quelle base |

Résultats clés des démonstrations (le registre lu par un programme Go ; le
système complet des parties V et VI, dans des conteneurs, sur une seule
machine) :

| Mesure | Résultat |
|---|---|
| Le registre | 19 opérations publiées, 3 flux de messages, 26 menaces |
| La catégorie la plus fréquente | la divulgation : 11 menaces sur 26 |
| Une opération publiée sans entrée au registre | le test du registre échoue, en la nommant |
| Depuis Internet, sans être connecté | la liste des assurés, l'espace d'un autre, une déclaration chez un autre : 200, 200, 201 |
| Depuis le réseau, en appelant Sinistres | une expertise par l'assuré lui-même, et 2 000 € virés vers l'IBAN du fraudeur |
| Un faux contrat sur le journal | Sinistres le couvre, Contrats ne le connaît pas (404) |
| Ce que le domaine refuse déjà | l'IBAN changé en expertise, une seconde expertise, un vol non souscrit ; et il borne l'indemnité au plafond (2 000 € pour 1 000 000 € de dommages) |
| Sept exigences | E1 à E7, chacune rattachée à un chapitre ; le menu (E7) n'écarte aucune menace |

## Plan du chapitre

1. [Ce que le domaine a à perdre](registre/) : les acteurs, les opérations
   et les flux, STRIDE dans les mots du métier, un registre versionné qui
   suit les contrats publiés.
2. [Le système tel qu'il est](systeme/) : la fraude jouée de bout en bout
   sur le système des parties V et VI, et ce que le domaine refuse déjà sans
   savoir qui appelle.
3. [Exigences et sécurité dès la conception](exigences/) : les obligations
   légales, sept exigences, qui doit pouvoir faire quoi, et l'architecture
   cible de la partie VII.
