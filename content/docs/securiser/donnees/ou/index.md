---
title: "VII.5.1 Où vont les données de Mme Martin ?"
weight: 1
---

# VII.5.1 Où vont les données de Mme Martin ?

## Une demande d'effacement

Le contrat H-1042 de Mme Martin a pris fin. Le délai pendant lequel il
pouvait encore être contesté s'est écoulé, et Mme Martin demande que
l'assureur efface ses données. C'est un droit que lui donne le RGPD
(article 17). L'assureur doit répondre à une question simple en
apparence : **où sont-elles ?**

C'est l'exigence E5 du chapitre VII.1 : *ne publier et ne garder que les
données personnelles nécessaires*. Elle vise quatre menaces du registre :
lister tous les assurés, lire un dossier qui n'est pas le sien, lire les
IBAN des demandes de règlement, suivre l'activité de tous les dossiers.
Avant de minimiser ou de protéger quoi que ce soit, il faut l'inventaire.

## L'inventaire, lieu par lieu

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) rejoue les gestes du chapitre VII.4
(le scénario commun [`scenario.sh`](../../tracer/scenario.sh)) :
la souscription de H-1042, les changements de plafond, puis le dossier
S-000001, de sa déclaration jusqu'au règlement sur le nouvel IBAN. Elle
cherche ensuite, partout où le système écrit, le nom de Mme Martin, son
courriel, son adresse et ses deux IBAN en entier
([`inventaire.sh`](../inventaire.sh)). Elle parcourt toutes les tables des
trois bases, tous les topics de Redpanda, les fichiers des streams NATS, et
les journaux des services et des sidecars. Une table où elle ne trouve
rien ne s'affiche pas ; les autres lieux s'affichent toujours, même à zéro :

```text
== Les données personnelles de Mme Martin, lieu par lieu
  lieu (lignes trouvées)                      nom  courriel   adresse      IBAN
  base contrats, table contrats                  1         1         1         0
  base sinistres, table couvertures              0         1         1         0
  base sinistres, table sinistres                0         0         0         1
  base indemnisation, table reglements           0         0         0         2
  Redpanda, topic contrats                       1         1         1         0
  Redpanda, topic sinistres                      0         0         0         0
  NATS, fichiers des streams                     0         0         0         0
  journaux des services                          0         0         0         0
  journaux des sidecars                          0         3         0         0
```

Chaque ligne s'explique par un choix fait dans un chapitre précédent :

- **La base de Contrats** garde l'assuré et son bien : c'est son rôle.
- **Le topic `contrats`** a reçu `contrat.souscrit.v1`, avec le nom, le
  courriel et l'adresse (chapitre V.4). Sa rétention est illimitée : c'est
  le journal que chaque contexte relit à son rythme, et dont une nouvelle
  projection repart.
- **La couverture de Sinistres** garde le courriel, pour reconnaître la
  titulaire du contrat (chapitre VII.3), et l'adresse, où l'expert se rend.
  Elle ne garde pas le nom, qu'elle n'utilise pas : le lecteur tolérant du
  chapitre V.4 ne lit que les champs dont il a besoin.
- **Le dossier** garde l'IBAN de l'indemnité, en clair, dans son document.
  Un seul des deux : le nouvel IBAN a remplacé l'ancien.
- **Indemnisation** garde les deux IBAN, un par demande de règlement. C'est
  un autre contexte, avec ses propres obligations (un virement se
  justifie) ; il tient son propre registre.
- **Les journaux des sidecars** nomment par son courriel chaque personne qui
  appelle : trois appels de Mme Martin.

Les lieux à zéro comptent autant. Le topic `sinistres` publie l'état des
dossiers sans l'IBAN (le `Resume` du chapitre V.6). Les commandes vers
Indemnisation portent l'IBAN, mais leur stream NATS est une file de
travail : un message acquitté est supprimé (chapitre V.5), et l'outbox se
vide une fois le message relayé. Les journaux des services ne contiennent
ni corps de requête ni donnée métier.

> [!NOTE]
> Le journal d'audit n'apparaît pas. Il contenait le courriel de l'assuré
> dans l'entrée de souscription (« pour martin@example.com, 3 garantie(s) ») ;
> ce chapitre l'a retiré, et la page suivante dit pourquoi. Il garde
> l'identifiant de connexion des personnes qui agissent (« martin ») :
> c'est la preuve de qui a décidé, et la page 3 y revient.

## Ce que l'inventaire impose

Effacer Mme Martin, c'est donc agir en quatre lieux de natures différentes :

| Lieu | Peut-on le réécrire ? | Effacer, c'est… |
|---|---|---|
| Base de Contrats | oui : c'est son état | vider les champs |
| Couverture et dossier de Sinistres | oui, mais c'est la copie d'un autre contexte | attendre qu'on le lui demande, contexte par contexte |
| Topic `contrats` | **non** : un journal ne se réécrit pas, et ses abonnés l'ont déjà lu | ? |
| Sauvegardes des bases et du journal | non, sauf à les restaurer | ? |

Les deux dernières lignes sont le vrai problème. Supprimer un message d'un
journal d'événements, c'est casser ce qui en fait la valeur : rejouer
l'histoire à l'identique. Les sauvegardes, elles, servent justement à
garder l'état d'avant.

Le droit à l'effacement n'est d'ailleurs pas le seul en jeu. Le RGPD
demande aussi de ne collecter que le nécessaire (minimisation, article 5)
et de protéger ce qu'on garde, par exemple par chiffrement (article 32).
Le dossier de Sinistres le montre : une copie de la base, ou une sauvegarde
égarée, livre l'IBAN de chaque assuré. La page suivante traite les deux
à la fois.
