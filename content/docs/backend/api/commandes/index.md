---
title: "V.3.1 Des commandes plutôt que du CRUD"
weight: 1
---

# V.3.1 Des commandes plutôt que du CRUD

## Le formulaire entier, et l'intention perdue

Une API « CRUD » expose le contrat comme un document :
`GET /contrats/H-1042` pour le lire, `PUT /contrats/H-1042` pour le
remplacer. Mme Martin appelle ; la conseillère change l'adresse et la
valeur du bien, puis enregistre. Le serveur reçoit un contrat complet, le
compare à celui qu'il a, et voit deux champs différents. Que s'est-il
passé ?

- un **déménagement** : le contexte Sinistres doit savoir que les dossiers
  ouverts concernent l'ancienne adresse, et la tarification doit recalculer
  la prime ;
- une **faute de frappe** corrigée : rien à recalculer, rien à annoncer ;
- une **réévaluation** du bien après travaux : la prime change, l'adresse
  non.

Le serveur ne peut que deviner. Il publiera au mieux un « contrat modifié »
avec l'avant et l'après, et chaque consommateur devra deviner à son tour.
L'intention, que la conseillère connaissait, s'est perdue entre l'écran et
le serveur.

## Une route par intention

L'API du service Contrats expose les **commandes** que l'Event Storming a
fait apparaître (chapitre II.3), une route chacune. La démonstration les
joue dans l'ordre de la vie du contrat H-1042, et note l'événement que
chacune produit ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== les routes de l'API, dans l'ordre de la vie du contrat H-1042
  POST   /contrats                                            201  contrat.souscrit.v1
  POST   /contrats/H-1042/garanties                           200  contrat.garantie-ajoutee.v1
  PUT    /contrats/H-1042/garanties/degat-des-eaux/plafond    200  contrat.plafond-modifie.v1
  POST   /contrats/H-1042/changement-de-bien                  200  contrat.bien-change.v1
  DELETE /contrats/H-1042/garanties/vol                       200  contrat.garantie-retiree.v1
  POST   /contrats/H-1042/resiliation                         200  contrat.resilie.v1
  GET    /contrats/H-1042                                     200  —
```

Une route, une commande du domaine, un événement : l'intention de la
conseillère traverse le service intacte, jusqu'aux consommateurs. La faute
de frappe corrigée serait une autre commande, `corriger-adresse`, avec son
propre événement, que le contexte Sinistres pourrait ignorer. La lecture,
elle, ne produit rien.

Les commandes ont d'autres avantages que la clarté :

- **Chaque commande a son corps, et rien de plus** : la résiliation demande
  une date de fin et un motif, le changement de plafond un montant. Un
  client ne peut pas modifier en passant ce que la commande ne concerne pas
  (le statut, la version, la date de souscription).
- **Chaque commande est un droit** : résilier un contrat et relever un
  plafond ne sont pas autorisés aux mêmes personnes. Une route par commande
  donne une règle d'autorisation par route (chapitre VII.3), et l'écran peut
  n'afficher que les actions permises.
- **Chaque commande se teste par son nom**, dans le langage du domaine :
  `TestCommandes` joue les six, comme la démonstration.

## Les verbes HTTP

Le nom de la route porte l'intention ; le verbe HTTP dit comment la
rejouer sans risque :

| Route | Verbe | Pourquoi |
|---|---|---|
| `/garanties/{nature}/plafond` | `PUT` | fixe une valeur : la rejouer donne le même état |
| `/garanties/{nature}` | `DELETE` | retire une garantie ; rejouée, elle est refusée (garantie absente) |
| `/garanties`, `/changement-de-bien`, `/resiliation` | `POST` | une action sur le contrat, nommée par un nom (« la résiliation ») |
| `/contrats` | `POST` | crée le contrat, sous le numéro fourni par le service commercial |

Un `POST` rejoué après une coupure réseau n'est pas dangereux ici : le
domaine refuse une seconde résiliation ou une garantie en double, et le
numéro fourni par le client fait d'une seconde souscription un 409 « déjà
existant » plutôt qu'un doublon. Le numéro sert de clé d'idempotence
naturelle ; une API dont le serveur choisit l'identifiant doit, elle,
demander une clé au client (en-tête `Idempotency-Key`).

## Ce que rend la lecture

`GET /contrats/H-1042` ne rend pas l'agrégat, mais une **représentation**
pensée pour le client :

```json
{
  "numero": "H-1042",
  "assure": {"nom": "Mme Martin", "courriel": "martin@example.com"},
  "bien": {"adresse": "12 rue des Lilas, Lyon", "valeur_centimes": 30000000},
  "effet": "2026-01-01",
  "statut": "en-cours",
  "garanties": [{"nature": "incendie", "franchise": {"fixe_centimes": 30000}, "plafond_centimes": 14000000}, …],
  "version": 1,
  …
}
```

Le statut `en-cours` ou `resilie` est calculé, les montants sont en
centimes entiers, les dates au format ISO. Ce format (`ContratCorps`,
dans `dto.go`) est distinct du domaine : le domaine peut changer sa
représentation interne d'une franchise sans que le JSON bouge, et le JSON
peut gagner un champ calculé sans que le domaine le connaisse.
