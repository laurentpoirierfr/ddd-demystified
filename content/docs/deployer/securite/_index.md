---
title: "VIII.4 Sécuriser le cluster"
bookCollapseSection: true
weight: 4
---

# Chapitre VIII.4 — Sécuriser le cluster

La partie VII a sécurisé l'application : les jetons, les sidecars, les
droits dans le domaine, l'audit, le coffre. Le cluster, lui, est resté
ouvert. Chaque pod joint tous les autres, et Internet. Les bus acceptent
n'importe quel client. Un pod peut tourner en root. Chaque pod reçoit un
jeton de l'API de Kubernetes. Les Secrets sont rangés en clair dans etcd.

Ce chapitre ferme ces portes, une par une. Il tient trois promesses des
chapitres précédents. L'API n'écoute que son sidecar : un appel direct
avec de faux en-têtes `X-Forwarded-*` échoue (VII.6). Redpanda exige un
compte, et applique ses ACL. NATS donne à chaque service ses sujets, sans
lui ouvrir toute l'API de JetStream (VII.6).

## Le fil rouge : une faille dans le menu

Le service de menu est le plus simple du système : il lit une table et
répond. Supposons qu'une faille y laisse un attaquant exécuter des
commandes. Que peut-il atteindre depuis là ?

| Depuis le pod du menu | Sans ce chapitre |
|---|---|
| Le coffre des clés, Valkey, NATS, Redpanda | tous joignables |
| L'API Contrats par son port 8080, avec de faux en-têtes | répond, et livre le contrat de Mme Martin |
| Internet | joignable : de quoi exfiltrer |
| L'API de Kubernetes | un jeton monté dans le pod |
| Une sauvegarde d'etcd | les mots de passe en clair |

## Résultats clés

Les démonstrations tournent sur minikube 1.39, avec Kubernetes 1.37,
kindnet (qui applique les politiques réseau), Redpanda 25.2 et
NATS 2.12, sur une seule machine.

| Mesure | Résultat |
|---|---|
| Depuis le menu : coffre, Valkey, NATS, Redpanda, Internet | ouverts sans politique, bloqués avec |
| Le contrat H-1042 par le port 8080 et de faux en-têtes | livré sans politique, bloqué avec |
| Un pod qui prend l'étiquette de l'API Contrats | joint le coffre et Redpanda : une étiquette n'est pas une identité |
| Redpanda : client sans compte ; Sinistres qui écrit ou supprime le journal de Contrats | refusé ; refusé |
| NATS : Sinistres qui lit la file d'Indemnisation, ou supprime son propre flux | refusé |
| Un sinistre, de la déclaration au règlement | réglé : les services ont ce qu'il leur faut |
| Un pod busybox ordinaire | refusé par Pod Security (restricted) |
| Pods avec un jeton de l'API | 10 sur 19 avant redémarrage, 0 après |
| Le mot de passe de Valkey dans etcd | absent : 34 Secrets sur 34 chiffrés |

![Les flux permis : une ligne par appelant, une colonne par destinataire](flux.svg)

## Plan du chapitre

1. [Qui parle à qui](reseau/) : refuser tout, puis ouvrir chaque flux ;
   le port 8080 fermé ; une étiquette n'est pas une identité.
2. [Les bus fermés](bus/) : Redpanda avec SASL et des ACL, NATS avec un
   utilisateur par service et des gestes JetStream comptés.
3. [Le pod et ses secrets](pods/) : Pod Security, le compte de service
   sans jeton, les Secrets chiffrés dans etcd.
