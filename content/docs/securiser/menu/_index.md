---
title: "VII.7 Le menu selon l'utilisateur"
bookCollapseSection: true
weight: 7
---

# Chapitre VII.7 — Le menu selon l'utilisateur

L'espace assuré a un seul lien dans son en-tête : « Accueil ». Le contrat
se choisit dans l'adresse. Une personne qui n'est pas connectée ne trouve
rien à faire, et une personne connectée ne trouve pas ses contrats. Il
faut un menu, différent pour chacun.

C'est l'exigence E7 du chapitre VII.1 : *n'offrir à l'écran que les
gestes permis, sans y voir une protection*. Ce chapitre ajoute un service
du menu. C'est le seul du système à lire le jeton lui-même ; les autres
sont derrière leur sidecar (chapitre VII.2). Ses entrées sont dans une
table, avec les profils qui voient chacune, anonyme compris.

## Le fil rouge : quatre personnes, quatre menus

Une visiteuse arrive sans compte : elle veut savoir quoi faire après une
fuite d'eau, et demander un devis. Mme Martin se connecte pour retrouver
son contrat. M. Lefebvre, gestionnaire, et M. Roussel, expert, travaillent
dans l'intranet de la compagnie : l'espace assuré n'est pas leur outil.

| Situation | Ce qui peut mal tourner |
|---|---|
| Le menu calculé dans l'application React | elle n'a pas le jeton, et tout ce qu'elle calcule est entre les mains du navigateur |
| Une entrée masquée prise pour une protection | une adresse tapée à la main ouvre la page, et un service qui ne revérifie pas rend les données |
| Un jeton faux traité comme une absence de jeton | une session expirée qui retombe en silence sur le menu de l'anonyme |
| Une entrée de menu sans page derrière | « Page introuvable » pour l'assuré, découvert en production |
| Un menu gardé dans un cache partagé | le menu d'une personne servi à une autre |

Résultats clés des démonstrations (le système du chapitre VII.3, plus le
service du menu : Keycloak 26.8, oauth2-proxy 7.15, PostgreSQL 18, dans
des conteneurs, sur une seule machine) :

| Mesure | Résultat |
|---|---|
| Menu de l'anonyme | Accueil · Que faire après un sinistre · Nos garanties · Demander un devis |
| Menu de Mme Martin (assurée) | Accueil · Mes contrats · Que faire après un sinistre · Nos garanties |
| Menu de M. Lefebvre, de M. Roussel | Accueil · L'intranet des gestionnaires |
| Page cachée ouverte par l'anonyme | page 200, données 401 |
| Mme Martin liste les contrats de M. Durand | 200, mais seulement H-1042, le sien |
| Jeton de l'intranet, jeton réécrit, mot de passe | 401 tous les trois, jamais le menu de l'anonyme |
| Entrée de menu sans route dans l'application | le test échoue : « ne mène à aucune route » |
| Rôle retiré dans Keycloak | ancien jeton : menu et Contrats inchangés ; nouveau : Accueil seul, Contrats 403 |

## Plan du chapitre

1. [Un menu masqué ne protège rien](masque/) : où calculer le menu, et ce
   que répondent les services aux gestes qu'il ne montre pas.
2. [Le service du menu](service/) : une table d'entrées et de profils, un
   jeton vérifié par le service lui-même, une route du BFF ouverte à
   l'anonyme.
3. [Garder le menu juste](juste/) : changer le menu par migration, avec
   un historique ; un test qui confronte le menu aux routes de
   l'application ; des droits qui changent.
