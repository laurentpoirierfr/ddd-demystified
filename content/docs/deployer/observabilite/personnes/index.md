---
title: "VIII.5.2 Ce que la trace ne doit pas dire"
weight: 2
---

# VIII.5.2 Ce que la trace ne doit pas dire

## Les attributs posés d'office

Une trace est faite pour être lue par beaucoup de monde : les
développeurs, l'exploitation, parfois un prestataire. Elle part dans un
autre système que les bases du livre, avec ses propres droits, ses propres
sauvegardes, sa propre durée de conservation. Tout ce qu'elle contient
échappe donc aux protections des parties VI et VII : le coffre, les
comptes par contexte, l'oubli (chapitre VII.5).

Or les instrumentations ajoutent des attributs d'office. Celle de HTTP
pose l'adresse IP du client (`client.address`), son navigateur
(`user_agent.original`) et la chaîne de requête (`url.query`). Sur le
retour de connexion du BFF, cette chaîne contient le code d'autorisation
d'OpenID Connect. Et un développeur pressé peut écrire dans un attribut
ce qu'il a sous la main : le courriel de l'assurée, son IBAN.

## Nettoyer dans le collecteur

Le nettoyage se fait dans le collecteur, à un seul endroit, quel que soit
le service ou la bibliothèque qui a produit le span. Deux processeurs s'y
succèdent :

```yaml
# Les attributs qui désignent une personne ou sa machine, posés d'office
# par l'instrumentation HTTP : l'adresse IP, le navigateur, la chaîne de
# requête. Ils ne servent pas à comprendre le système.
attributes/personnes:
  actions:
    - {key: client.address, action: delete}
    - {key: network.peer.address, action: delete}
    - {key: user_agent.original, action: delete}
    - {key: url.query, action: delete}
    …
# Le filet : une valeur qui ressemble à un courriel ou à un IBAN, quel que
# soit l'attribut, est masquée.
redaction:
  allow_all_keys: true
  blocked_values:
    - '[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}'
    - '\b[A-Z]{2}[0-9]{2}[A-Z0-9]{11,30}\b'
  summary: info
```

Le premier processeur supprime des attributs connus par leur nom. Le
second est un filet : il cherche des valeurs, et ne sait pas ce que
l'attribut voulait dire. L'ordre a son importance : `url.query` est
supprimé avant d'être examiné.

Pour vérifier le nettoyage, la démonstration envoie elle-même au
collecteur un span piégé, avec tout ce qu'il ne faut pas :

```text
== Un span piégé, envoyé au collecteur
  envoyé au collecteur : HTTP 200
  ce que Jaeger en garde :
    assure.courriel = ****
    http.route = /v1/sinistres
    note = virement sur ****
    redaction.masked.count = 2
    sinistre.numero = S-000042
```

L'adresse IP, le navigateur et la chaîne de requête ont disparu. Le
courriel et l'IBAN sont masqués, et le span porte
`redaction.masked.count = 2`. Ce compteur est le vrai service rendu par le
filet : il signale un défaut à corriger dans le service qui a écrit ces
valeurs. Un filet n'attrape que ce qu'on sait décrire par un motif. Un nom
de famille, une adresse postale passent au travers. La première règle
reste de ne pas les écrire.

## Fouiller les traces réelles

Le span piégé montre que le collecteur fonctionne. Il reste à vérifier que
les vraies traces ne contiennent rien. La démonstration rassemble toutes
les traces des dix dernières minutes, y compris celles des démonstrations
de la page précédente, et cherche Mme Martin :

```text
== Les traces réelles des dix dernières minutes
  traces                             : 61
  spans                              : 626
  attributs différents               : 24
  « martin@example.com »             : 0 fois
  « FR7630006000011234567890189 »    : 0 fois
  « Claire Martin »                  : 0 fois
  « Mozilla »                        : 0 fois
  « code= »                          : 0 fois
```

Vingt-quatre attributs différents, c'est peu, et cela se relit en entier.
C'est ce qu'il faut faire à chaque nouvelle bibliothèque instrumentée :
lister les clés, et se demander pour chacune si elle désigne une personne.

Le SQL est tracé, mais sans les valeurs : otelpgx écrit le texte de la
requête, avec ses paramètres `$1`, `$2`. Les valeurs, elles, ne quittent
pas la base. Les requêtes générées par sqlc portent même leur nom, ce qui
rend la trace lisible :

```text
  le SQL tracé, par exemple :
    -- name: LireSinistre :one
    SELECT numero, document, version FROM sinistres WHERE numero = $1
```

## Un numéro de dossier n'est pas un nom

Les URL tracées gardent les numéros de contrat et de sinistre :

```text
  les URL des API tracées :
    /api/contrats
    /api/espace/H-1042/sinistres
    /api/menu/espace
    /api/moi
    /v1/contrats
    /v1/sinistres
    /v1/sinistres/S-…
    /v1/sinistres/S-…/expertise
    /v1/sinistres/S-…/mission
```

C'est un choix, et il se discute. Au sens du RGPD, un numéro de contrat
est une donnée personnelle : il désigne une personne, pour qui a accès au
système de gestion. Mais il ne la désigne pas pour qui ne lit que les
traces, et c'est lui qui permet de répondre à « où en est le dossier
S-000010 ? ». Le livre le garde. Il exclut ce qui identifie la personne
sans passer par le système : le nom, le courriel, l'IBAN, l'adresse IP.

Ce choix a une conséquence : quand Mme Martin exerce son droit à l'oubli
(chapitre VII.5), les traces qui portent ses numéros doivent disparaître
aussi. La réponse la plus simple est une durée de conservation courte :
des jours, pas des mois. Ici, Jaeger garde ses traces en mémoire, et
elles disparaissent avec son pod.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt).
