---
title: "V.7.3 De bout en bout, et pas plus"
weight: 3
---

# V.7.3 De bout en bout, et pas plus

## Le test qui lance les binaires

Le service Sinistres a, depuis le chapitre V.4, un test de bout en bout
(`test/e2e`). C'est le seul qui traite le service comme on le déploie :

- il compile les binaires `api` et `worker` et les lance comme des
  processus, depuis un répertoire vide, configurés par leurs seules
  variables d'environnement ;
- il démarre PostgreSQL, Redpanda et NATS par Testcontainers ;
- il passe par l'API HTTP, comme le ferait l'espace assuré.

Le test publie la souscription de H-1042 dans le topic `contrats`, puis
déclare et fait expertiser un sinistre. Il joue ensuite Indemnisation sur
NATS : il lit la commande de règlement et répond « effectué ». Il attend
enfin que le dossier soit réglé et que le tableau de bord compte ses quatre
événements. Un seul parcours traverse ainsi tous les composants des
chapitres V.4 à V.6.

## La pyramide, mesurée

La démonstration lance tous les tests du module, sauf les démonstrations des
chapitres (`-skip '^TestDemo'`). Elle les range par niveau
([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== Tous les tests, démonstrations des chapitres exclues
durée totale, compilation comprise : 45 s (les paquets tournent en parallèle)
domaine                                   3 paquet(s)  32 tests  0 échec(s)  0.01 s
service et adaptateurs, sans conteneur    11 paquet(s)  63 tests  0 échec(s)  2.97 s
adaptateurs, avec conteneurs              2 paquet(s)  27 tests  0 échec(s)  53.3 s
de bout en bout, binaires et conteneurs   1 paquet(s)  1 tests  0 échec(s)  18.76 s
```

Le tableau a la forme qu'on attend d'une **pyramide des tests**. En bas, des
dizaines de tests qui ne coûtent presque rien : 32 tests du domaine en un
centième de seconde. Au milieu, les adaptateurs face à de vrais serveurs,
quelques secondes chacun. En haut, un test qui coûte à lui seul autant que
les 95 tests sans conteneur, multiplié par six. Les durées sont celles de
chaque paquet, additionnées : les paquets tournant en parallèle, le tout
prend 45 s.

Ces chiffres guident ce qu'on lance, et quand. Les deux premiers niveaux
tournent à chaque sauvegarde, avec `go test -short`, qui saute tout ce qui
demande un conteneur. Le reste tourne avant de pousser, et dans la CI.

## Ce que seul l'assemblage montre

Le worker du chapitre V.6 démarre huit composants : le serveur de ses
sondes, le consommateur de `contrats`, le relais du journal, les deux
projections, le relais des commandes vers NATS, le consommateur des
réponses et l'échéancier. Chacun a ses tests. Mais rien, à part le test de bout en bout,
ne vérifie qu'ils sont **tous démarrés**.

La démonstration glisse une erreur d'assemblage plausible, du genre qu'on
introduit en résolvant un conflit de fusion. Le relais du journal est
construit, mais il ne figure plus dans la liste des composants lancés :

```text
== Le relais du journal n'est plus démarré
   -	journal, err := messaging.JournalForwarder(pool, broker.Publisher(), wmLogger, cfg.Saga.OutboxPollInterval)
   +	_, err = messaging.JournalForwarder(pool, broker.Publisher(), wmLogger, cfg.Saga.OutboxPollInterval)
   -		consumer, journal, tableau, delais, forwarder, reponses, echeancier(sinistres, cfg.Saga.EcheancierInterval, log),
   +		consumer, tableau, delais, forwarder, reponses, echeancier(sinistres, cfg.Saga.EcheancierInterval, log),
domaine                                   3 paquet(s)  32 tests  0 échec(s)  0.01 s
service et adaptateurs, sans conteneur    11 paquet(s)  63 tests  0 échec(s)  2.98 s
adaptateurs, avec conteneurs              2 paquet(s)  27 tests  0 échec(s)  50.87 s
de bout en bout, binaires et conteneurs   1 paquet(s)  1 tests  1 échec(s)  47.9 s
e2e_test.go:274: tableau : map[a_jour_au:<nil> compteurs:[] escalades:[] evenements:0 …]
```

Les 122 tests des trois premiers niveaux restent verts, et ils ont raison :

- le relais est correct, et ses tests le montrent ;
- les projections sont correctes ;
- le test `TestRun` du worker vérifie que le binaire démarre et répond à
  ses sondes de santé, et c'est le cas.

Rien ne manque dans aucune pièce. Ce qui manque, c'est un fil entre deux
pièces. Seul le test de bout en bout le voit : la saga va jusqu'au
règlement, puisque le relais des commandes, lui, tourne, mais le tableau
reste à 0 événement.

C'est un vrai risque de production, et le plus sournois. Le service répond,
les sondes sont vertes, les sinistres se déclarent et se règlent. Seul le
tableau de bord ne bouge plus, et la responsable du service le remarquera
peut-être le lundi suivant.

## Ce qu'on ne teste pas de bout en bout

Le test de bout en bout a trouvé l'erreur d'assemblage, mais son message
montre aussi sa limite : `evenements:0`. Il dit le symptôme, pas la cause.
Pour la trouver, il faut lire le journal du worker, que le test affiche à
la suite de son échec, et savoir quoi y chercher. Comparez avec le scénario
rouge de la page V.7.1, qui nommait la règle cassée.

Le test a aussi pris 47,9 s pour échouer, au lieu de 18,76 s pour réussir :
il attend jusqu'à 30 s que le tableau se remplisse, car un système
asynchrone ne peut pas répondre « jamais » plus vite. Multiplier ces
tests, c'est multiplier ces attentes, et les occasions d'échouer pour une
mauvaise raison : un conteneur lent à démarrer, une machine de CI chargée.

On en tire une règle simple : **un test de bout en bout par parcours, pas
par règle**. Les 25 règles du dossier n'ont rien à faire de bout en bout.
Joués là, chacun de leurs scénarios demanderait des processus, des
conteneurs et des attentes, et son échec ne dirait rien d'utile. Le test de bout en bout vérifie ce
qu'aucun autre niveau ne peut voir : la configuration par l'environnement,
les binaires, la liste des composants, les noms des topics et des streams,
la sérialisation entre processus. Il le vérifie sur un parcours heureux,
qui passe par tous les composants.

| Niveau | Ce qu'il attrape | Quand le lancer |
|---|---|---|
| Domaine, en *given-when-then* | les règles du métier, dites en clair | à chaque sauvegarde |
| Service, en mémoire | transactions, idempotence, échéancier, politiques | à chaque sauvegarde |
| Adaptateurs, Testcontainers | SQL, verrous, séquences, migrations, brokers | avant de pousser, en CI |
| De bout en bout | assemblage, configuration, échanges entre processus | avant de pousser, en CI |

## Ce qu'il faut retenir du chapitre

- **Une règle du domaine s'écrit en *given-when-then*** : given, ce qui
  s'est passé ; when, la commande ou l'échéance ; then, ce que le dossier
  décide. Une petite grammaire en Go suffit, et un scénario rouge dit la
  règle cassée, avec les mots de l'atelier.
- **Un test se juge aux erreurs qu'il attrape** : glisser une erreur exprès
  et regarder qui la voit. Une erreur qui survit, comme le délai de relance
  allongé, désigne un exemple manquant, même quand la ligne est couverte.
- **Le contrat des ports se joue sur chaque adaptateur** : la même suite en
  mémoire et sur PostgreSQL. Il a trouvé un faux trop généreux, qui rendait
  un numéro que la vraie séquence ne rend jamais.
- **Testcontainers pour les adaptateurs, pas pour les règles** : environ
  5 s par paquet et 0,1 s par base neuve, le prix juste pour vérifier le
  SQL, les verrous et `SKIP LOCKED`, mais trop cher pour 25 scénarios qui
  tournent en millisecondes sans base.
- **Un test de bout en bout par parcours** : il est le seul à voir un
  composant oublié à l'assemblage, quand 122 tests restent verts. Il est
  lent, et son échec dit le symptôme, pas la cause : on n'y met pas les
  règles.
