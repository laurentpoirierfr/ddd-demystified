---
title: "VII.3 Autoriser selon le domaine"
bookCollapseSection: true
weight: 3
---

# Chapitre VII.3 — Autoriser selon le domaine

À la fin du chapitre VII.2, chaque appel porte une identité vérifiée. Avec
un vrai jeton, Mme Martin expertisait pourtant encore son propre dossier,
et M. Durand lisait celui de Mme Martin. Savoir *qui* appelle ne dit pas ce
qu'il peut faire, ni sur quoi. C'est l'exigence E3, la plus large du
registre du chapitre VII.1 (16 menaces sur 26) : **autoriser selon le domaine**.

Ce chapitre met la décision là où sont les faits : dans le domaine de
chaque contexte. Une politique d'accès, écrite dans les mots du métier,
décide sur le dossier ou le contrat lu dans la transaction de la commande.
Il ajoute la délégation des gestionnaires. Il traite enfin à part le geste
qui déplace de l'argent : changer l'IBAN de l'indemnité.

## Le fil rouge : le dossier S-000001, de main en main

Mme Martin déclare un dégât des eaux, avec l'IBAN d'un compte clos.
M. Lefebvre, gestionnaire, confie le dossier à M. Roussel, expert, qui
chiffre les dommages. Indemnisation refuse le virement. Mme Martin donne un
nouvel IBAN, après avoir confirmé son identité. Entre-temps, chacun tente
ce qui ne lui revient pas.

| Situation | Ce qui peut mal tourner |
|---|---|
| M. Durand demande le dossier S-000001 | il le lit, ou apprend qu'il existe |
| Mme Petit, experte, ouvre un dossier qu'on ne lui a pas confié | elle le chiffre |
| Mme Martin chiffre ses propres dommages | elle est juge et partie |
| M. Lefebvre relève un plafond à 200 000 € | il engage la compagnie au-delà de sa délégation |
| Quelqu'un change l'IBAN de l'indemnité | avec une session volée, il détourne l'argent |

Résultats clés des démonstrations (Keycloak 26.8, oauth2-proxy 7.15,
Chromium ; le système complet des parties V et VI, dans des conteneurs, sur
une seule machine) :

| Mesure | Résultat |
|---|---|
| La politique de Sinistres, 6 personnes × 5 gestes | 30 décisions, dont 5 où les seuls rôles se trompent, toutes en laissant passer |
| M. Durand et le dossier de Mme Martin | 404, la même réponse qu'un dossier qui n'existe pas |
| Mme Martin expertise son dossier, 1 000 000 € | 403 « l'assuré n'expertise pas son propre dossier » (200 au chapitre VII.2) |
| Mme Petit, experte non missionnée | 404 ; M. Roussel, missionné : 200 |
| Changer l'IBAN : gestionnaire, expert | 403 « seul le titulaire du contrat change l'IBAN de l'indemnité » |
| Un plafond à 200 000 € | gestionnaire : 403 ; gestionnaire senior : 200 |
| Mme Martin change l'IBAN, session de plus de 10 s | 401 ; après avoir ressaisi son mot de passe : 200, puis le dossier est réglé |
| Sur le port du service, en-têtes forgés | 200 : le sidecar doit être le seul chemin (partie VIII) |

## Plan du chapitre

1. [Les rôles ne suffisent pas](roles/) : ce que dit le jeton et ce qu'il
   ne dit pas ; une politique d'accès dans le domaine ; la matrice des
   décisions.
2. [Sinistres décide](decider/) : décider dans la transaction de la
   commande ; refusé ou introuvable ; le dossier de Mme Martin rejoué par
   chacun ; ce qui reste ouvert.
3. [La délégation et les gestes sensibles](delegation/) : le plafond de
   délégation dans Contrats ; changer l'IBAN après avoir confirmé son
   identité.
