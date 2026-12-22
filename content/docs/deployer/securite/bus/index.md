---
title: "VIII.4.2 Les bus fermés"
weight: 2
---

# VIII.4.2 Les bus fermés

## Le réseau ne suffit pas

Après la page précédente, seuls Contrats et Sinistres joignent Redpanda,
et seuls Sinistres et Indemnisation joignent NATS. Mais une fois la porte
réseau franchie, chacun pouvait tout faire. Sinistres pouvait écrire dans
le journal de Contrats, de faux événements « contrat résilié » que tous
les lecteurs auraient crus. Il pouvait aussi supprimer ce journal, que le
chapitre V.4 garde sans limite parce qu'il permet de reconstruire les vues.
Indemnisation pouvait purger la file des demandes de règlement.

Le chapitre VII.6 avait fermé NATS sur le poste, avec un utilisateur par
service et ses sujets. Il avait pourtant laissé ouverte toute l'API de
JetStream (`$JS.API.>`), et Redpanda n'avait pas de comptes. Ce chapitre
fait le reste.

## Redpanda : un compte, des ACL

Redpanda parle le protocole Kafka. Il authentifie ses clients par SASL ;
SCRAM-SHA-256 ne fait jamais passer le mot de passe lui-même sur le réseau.
Il applique ensuite des ACL : tel compte peut faire telle opération sur tel
topic ou tel groupe de consommateurs.

Côté Go, le client Kafka (Sarama, sous Watermill) reçoit le compte du
service. La configuration gagne deux clés, `messaging.redpanda.user` et
`messaging.redpanda.password` ; le mot de passe est marqué secret, comme les
autres. La même fonction règle le producteur, le consommateur et le client
d'administration :

```go
// authenticate ajoute le compte du service (SASL SCRAM-SHA-256) à une
// configuration Sarama : Redpanda sait alors qui écrit et qui lit, et
// applique les ACL de ce compte (chapitre VIII.4).
func (cfg RedpandaConfig) authenticate(c *sarama.Config) {
	if cfg.User == "" {
		return
	}
	c.Net.SASL.Enable = true
	c.Net.SASL.Mechanism = sarama.SASLTypeSCRAMSHA256
	c.Net.SASL.User = cfg.User
	c.Net.SASL.Password = cfg.Password
	c.Net.SASL.SCRAMClientGeneratorFunc = func() sarama.SCRAMClient { return &scramClient{} }
}
```

Sans compte, rien ne change : les tests et le poste de développement
gardent un Redpanda ouvert.

Dans le cluster, un Job crée les comptes et les ACL, puis rend
l'authentification obligatoire. Chaque contexte possède ses topics. Les
autres n'ont que la lecture :

```bash
# Contrats possède son journal ; son consommateur courriers.
acl --allow-principal User:contrats --operation all --topic contrats --topic dlq.courriers --group courriers
# Sinistres lit le journal de Contrats, sans pouvoir y écrire,
# et possède le sien et ses consommateurs.
acl --allow-principal User:sinistres --operation read --operation describe --topic contrats
acl --allow-principal User:sinistres --operation all --topic sinistres --topic dlq.couvertures \
  --topic dlq.tableau --topic dlq.delais-expertise --group couvertures --group tableau --group delais-expertise
```

Un compte `admin`, superutilisateur, sert au Job seul. Son mot de passe,
comme ceux des services, est tiré au hasard par `secrets.sh`.

```text
== Redpanda
  sans compte, lister les topics     : refusé : le broker ferme la connexion (SASL exigé)
  Sinistres lit le topic contrats    : permis
  Sinistres écrit dans contrats      : refusé : TOPIC_AUTHORIZATION_FAILED
  Sinistres supprime contrats        : refusé : TOPIC_AUTHORIZATION_FAILED
  Contrats lit le topic sinistres    : refusé : TOPIC_AUTHORIZATION_FAILED
  ACL en place                       : 14
```

Le dernier refus vient d'une ACL absente, et c'est voulu. Contrats ne lit pas le journal de Sinistres : il n'en a pas l'usage,
et la carte des contextes (chapitre III.3) ne le prévoit pas. Une ACL
écrite pour chaque relation de la carte rend la carte vérifiable : une
dépendance non déclarée échoue au premier appel.

> [!NOTE]
> **L'ordre compte, au premier déploiement.** Le Job active l'authentification
> avant de créer les ACL. Pendant les trois secondes qui séparent ces deux
> étapes, le worker de Sinistres, qui démarrait, a reçu
> `TOPIC_AUTHORIZATION_FAILED` : il avait un compte, mais pas encore de
> droits. Il a réessayé, comme pour un broker en panne (`WaitForTopology`,
> chapitre V.4), puis s'est connecté. Un service qui attend sa dépendance
> au lieu de s'arrêter rend l'ordre de démarrage indifférent.

## NATS : des gestes JetStream comptés

La configuration de NATS reprend celle du chapitre VII.6 : un utilisateur
par service, qui ne publie que sur ses sujets. JetStream passe pourtant par
des sujets, lui aussi : créer un flux, lire un consommateur ou acquitter un
message, c'est publier sur `$JS.API.…`. Autoriser `$JS.API.>` revenait donc
à tout autoriser : lire la file d'un autre service, supprimer un flux.

Chaque service n'a plus que ses gestes, sur ses flux :

```conf
publish: { allow: [
  "indemnisation.>", "dlq.sinistres.>",
  "$JS.API.INFO",
  "$JS.API.STREAM.CREATE.SINISTRES", "$JS.API.STREAM.UPDATE.SINISTRES", "$JS.API.STREAM.INFO.SINISTRES",
  …
  "$JS.API.CONSUMER.CREATE.SINISTRES.>", "$JS.API.CONSUMER.DURABLE.CREATE.SINISTRES.>",
  "$JS.API.CONSUMER.INFO.SINISTRES.>", "$JS.API.CONSUMER.MSG.NEXT.SINISTRES.>", "$JS.ACK.SINISTRES.>"
] }
```

Le premier essai écrivait `$JS.API.CONSUMER.*.SINISTRES.>`, pour couvrir
tous les gestes sur les consommateurs d'un coup. La saga s'est arrêtée :

```log
Permissions Violation for Publish to "$JS.API.CONSUMER.MSG.NEXT.SINISTRES.reglements"
```

Dans un sujet NATS, `*` vaut exactement un mot, et `MSG.NEXT` en compte
deux. Une permission trop étroite se voit vite, parce que le service
s'arrête. Une permission trop large ne se voit jamais. C'est une raison de
plus d'écrire les gestes en entier : on sait ce qu'on a permis.

Les mots de passe sont dans un Secret (`nats-comptes`). Le serveur les lit
dans son environnement, et les services les reçoivent dans leur adresse
NATS (`nats://sinistres:…@nats:4222`).

L'essai se fait avec le client `nats`, depuis un conteneur éphémère d'un
pod de Sinistres. Il a le réseau du pod, et reçoit l'adresse NATS par le
Secret du service. Il ne la reçoit que par référence : le mot de passe
n'apparaît pas dans la définition du pod.

```text
== NATS, avec le compte de Sinistres
  sans compte, lister les flux       : refusé : Authorization Violation
  lister les flux                    : refusé : publier sur "$JS.API.STREAM.LIST"
  lire la file d'Indemnisation       : refusé : publier sur "$JS.API.CONSUMER.INFO.INDEMNISATION.indemnisation"
  écouter indemnisation.>            : refusé : s'abonner à "indemnisation.>"
  supprimer son flux SINISTRES       : refusé : publier sur "$JS.API.STREAM.DELETE.SINISTRES"
```

Sinistres ne peut même pas supprimer son propre flux. Ce geste-là n'est
pas celui d'un service : c'est une opération d'administration, qui doit
passer par un autre compte.

## Ce qui doit marcher marche

Fermer les bus ne sert à rien si la saga ne passe plus. Le même essai suit
donc un sinistre de bout en bout. Mme Martin le déclare, un gestionnaire
missionne un expert, l'expert chiffre les dommages. Sinistres demande alors
le règlement à Indemnisation par NATS, et Indemnisation répond :

```text
== Un sinistre, de la déclaration au règlement
  déclaré par Mme Martin             : S-000005
  expertisé                          : reglement_demande, indemnité 3150 €
  après Indemnisation, par NATS      : regle
```

L'essai appelle l'API Sinistres par un `kubectl port-forward` vers son port
8080, en posant lui-même les en-têtes d'identité. C'est exactement l'appel
que la page précédente bloque depuis un pod, et il passe ici. Un
port-forward ne traverse pas le réseau des pods : il passe par l'API de
Kubernetes et le kubelet, et les politiques réseau ne le voient pas. C'est
un geste d'administrateur. Le droit de le faire (`pods/portforward`) se
réserve comme celui de créer des pods.

La démonstration est dans [`demo.sh`](demo.sh), et sa sortie dans
[`resultats.txt`](resultats.txt).
