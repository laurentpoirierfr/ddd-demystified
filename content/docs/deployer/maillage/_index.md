---
title: "VIII.10 Du sidecar au maillage"
bookCollapseSection: true
weight: 10
---

# Chapitre VIII.10 — Du sidecar au maillage

Le système protège ses API par un sidecar, oauth2-proxy, et son réseau par
des politiques réseau (chapitres VII.2 et VIII.4). Deux limites sont
restées : une politique réseau choisit l'appelant par son étiquette, que
n'importe quel pod peut prendre, et les échanges entre pods sont en clair,
jeton de l'assuré compris.

Un maillage de services promet de les lever toutes les deux : chiffrer
chaque connexion, et nommer chaque appelant par une identité qu'il prouve.
Ce chapitre fait entrer le système dans le maillage d'Istio, en mode
ambient, et mesure ce qu'il apporte, ce qu'il demande et ce qu'il ne fait
pas.

## Le fil rouge : l'espion et l'imposteur

| Depuis | Sans maillage | Ce qui le rend difficile |
|---|---|---|
| Le réseau du nœud | le jeton de Mme Martin, son courriel, son contrat, lisibles | chiffrer sans changer les services |
| Un pod qui prend l'étiquette de l'API Contrats | joint le coffre et Redpanda | prouver une identité, et non la déclarer |
| Le même pod, dans le maillage | ? | toutes les connexions passent par un seul port |
| Le jeton de l'assuré | vérifié par oauth2-proxy | le maillage peut-il le faire à sa place ? |

## Résultats clés

Les démonstrations tournent dans le cluster du livre (minikube, Kubernetes
1.37, un nœud), avec Istio 1.32.2 en mode ambient. Le système passe en
version 1.2.1, pour un défaut que la tempête du chapitre VIII.9 a révélé :
passé le millionième sinistre, les dossiers se déclaraient sans pouvoir
être relus.

| Mesure | Résultat |
|---|---|
| Le parcours de Mme Martin, écouté sur le nœud | son jeton, son courriel, son contrat en clair ; dans le maillage, rien |
| Les conteneurs d'un pod de Contrats | les mêmes quatre, dans le maillage ou non |
| Dans le maillage, sans politique d'autorisation | le port 8080 rouvert : le contrat H-1042 livré à de faux en-têtes |
| Avec 15 politiques par identité | l'imposteur refusé sous son vrai nom, `sa/default` |
| Le même pod, sous le compte de service de Contrats | le coffre et Redpanda joints : l'identité se prête à qui crée le pod |
| Un sinistre, de la déclaration au règlement | réglé, dans le maillage |
| Le jeton vérifié par un waypoint | les mêmes refus qu'oauth2-proxy, mais les rôles perdus : l'API ne voit plus rien |
| La mémoire, au repos | 30 Mio pour six sidecars ; 44 pour ztunnel et le waypoint, plus le plan de contrôle |

![Le sidecar du livre et le maillage ambient : oauth2-proxy dans le pod, en clair entre les pods ; ztunnel sur le nœud, en mTLS, et un waypoint facultatif](modeles.svg)

## Plan du chapitre

1. [Chiffrer et nommer](chiffrer/) : le mode ambient, ce que l'entrée a
   demandé, le fil écouté avant et après, une identité par compte de
   service.
2. [Une identité plutôt qu'une étiquette](identites/) : le piège du port
   15008, des politiques par identité, ce que l'identité ne règle pas.
3. [Le jeton vérifié par le maillage](jetons/) : un waypoint à côté
   d'oauth2-proxy, les mêmes appels par les deux chemins, ce que coûte
   chacun.
