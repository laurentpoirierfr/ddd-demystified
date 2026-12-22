---
title: "VIII.6 La livraison continue"
bookCollapseSection: true
weight: 6
---

# Chapitre VIII.6 — La livraison continue

Jusqu'ici, une image du livre partait du poste de l'auteur : des tests
lancés à la main, une construction, un chargement dans minikube. Rien ne
garantissait que les tests avaient tourné, ni que l'image du cluster venait
bien de ce code. Rien ne prévenait non plus quand une bibliothèque, ou Go
lui-même, publiait un correctif de sécurité.

La livraison continue répond à trois questions, posées à chaque
changement : le code est-il sain, l'image vient-elle bien de lui, et ses
dépendances sont-elles à jour ? Une machine les pose, à chaque fois, au
même endroit.

## Le fil rouge : un correctif de Go, un vendredi

Go 1.27.5 sort un vendredi avec des correctifs de sécurité, dont un dans
`net/http`. Le poste de l'auteur a encore Go 1.27.4. Les services de
l'assureur exposent des API HTTP : sont-ils touchés, lesquels, et que
faut-il reconstruire ?

| Question | Sans chaîne de livraison |
|---|---|
| Les services sont-ils vulnérables ? | on lit l'annonce, et on devine |
| Avec quel Go l'image a-t-elle été compilée ? | celui de l'étiquette `golang:1.27` ce jour-là |
| L'image du cluster vient-elle de ce code ? | on fait confiance au registre |
| Qui pense aux mises à jour ? | personne, jusqu'au prochain incident |

## Résultats clés

Les démonstrations tournent sur le poste, avec Go 1.27.4 puis 1.27.5,
govulncheck 1.10, Trivy, syft 1.58, cosign 3.1 et Renovate 45.49, tous en
conteneurs sauf Go et govulncheck.

| Mesure | Résultat |
|---|---|
| govulncheck, avec le Go du poste (1.27.4) | 6 vulnérabilités de la bibliothèque standard, dans chacun des 5 services |
| govulncheck, avec la chaîne d'outils fixée par `go.work` (1.27.5) | aucune |
| Trivy, l'image d'Indemnisation | 5 vulnérabilités hautes, dans deux modules en retard ; 0 après mise à jour |
| La nomenclature de l'image de l'API Sinistres | 83 paquets : 76 modules Go, 6 paquets Debian |
| Une autre image, poussée sous la même étiquette | refusée : aucune signature |
| La bonne image, vérifiée avec une autre clé | refusée |
| Ce que Renovate surveille | 524 dépendances, dans 35 fichiers |

![La chaîne de livraison : tests, analyse, images signées, et Renovate qui propose les mises à jour](chaine.svg)

## Plan du chapitre

1. [Une chaîne qui vérifie tout](chaine/) : les tests, la qualité, les
   vulnérabilités, à chaque poussée ; la version de Go fixée au même
   endroit pour tous.
2. [Des images dont on connaît l'origine](origine/) : les bases épinglées
   par empreinte, la nomenclature, la signature et ce qu'elle refuse.
3. [Mettre à jour sans y penser](mises-a-jour/) : Renovate, ce qu'il
   propose, et ce qui reste à relire.
