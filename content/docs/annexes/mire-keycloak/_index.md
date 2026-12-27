---
title: "D. Personnaliser la mire de connexion Keycloak"
bookCollapseSection: true
weight: 4
---

# Annexe D — Personnaliser la mire de connexion Keycloak

Au [chapitre VII.2](../../securiser/authentifier/), Mme Martin se connecte
à l'espace assuré par Keycloak. L'espace parle français, aux couleurs des
schémas du livre ; un clic sur « Se connecter », et elle arrive sur une page
en anglais, « Sign in to your account », sous un titre en capitales sur un
fond de polygones gris. Rien ne lui dit qu'elle est encore chez son
assureur. C'est exactement ce qu'imite une page d'hameçonnage : une mire
qui ne ressemble pas au site qui l'envoie habitue l'assuré à saisir son mot
de passe sur une page qu'il ne reconnaît pas.

Cette annexe donne à la mire l'allure de l'espace assuré, en clair et en
sombre, en français, avec l'icône de l'espace. Elle s'impose une règle :
**ne surcharger que la feuille de style et les messages, jamais les
gabarits**. Un gabarit recopié est un morceau de Keycloak qu'on maintient
à sa place, et qui casse à la montée de version suivante.

## Ce qu'on obtient

| | Avant | Après |
|---|---|---|
| Bandeau | « ASSURANCE HABITATION », en capitales | l'icône de l'espace et « Espace assuré » |
| Titre | Sign in to your account | Se connecter |
| Champs | Username or email ; Password | Identifiant ; Mot de passe |
| Refus | Invalid username or password. | Identifiant ou mot de passe incorrect. |
| Fichiers du thème | — | quatre : propriétés, feuille de style, messages, icône |
| Gabarits recopiés | — | aucun |

## Plan de l'annexe

1. [Un thème qui ne recopie rien](theme/) : ce qu'est un thème Keycloak,
   l'héritage de keycloak.v2, et les quatre fichiers du thème `assurance`.
2. [Monter le thème, le choisir](monter/) : le thème dans le conteneur, le
   choix dans le realm, et ce qui change en production.
3. [Avant, après](avant-apres/) : les captures, et un contrôle qui dit si
   la feuille vise encore quelque chose après une montée de version.
