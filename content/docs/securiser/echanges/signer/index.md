---
title: "VII.6.3 Signer les faits, valider à l'entrée"
weight: 3
---

# VII.6.3 Signer les faits, valider à l'entrée

## Une identité qui voyage avec le message

Un compte sur le bus dit qui s'est connecté. Il ne dit rien de chaque
message une fois écrit : stocké dans un journal gardé sans limite, relu par
des consommateurs qui n'existent pas encore, copié d'un cluster à l'autre.
Pour qu'un consommateur sache qu'un fait **vient de Contrats**, et qu'il
**n'a pas changé depuis**, l'identité doit voyager avec le message :
Contrats le **signe**.

Contrats garde une clé privée Ed25519 ; chaque consommateur a sa clé
publique. La signature couvre ce que le message affirme : ses attributs
CloudEvents (type, source, sujet, identifiant, date) et ses données.

```go
// FormeSignee est ce que couvre la signature : les attributs CloudEvents
// qui disent ce qu'est le message, puis ses données.
func FormeSignee(msg *message.Message) []byte {
	var b strings.Builder
	for _, h := range []string{HeaderSpecVersion, HeaderID, HeaderType, HeaderSource, HeaderSubject, HeaderTime, HeaderContentType} {
		b.WriteString(msg.Metadata.Get(h))
		b.WriteByte(0x1f)
	}
	b.Write(msg.Payload)
	return []byte(b.String())
}
```

Elle part dans un attribut de plus, `ce_signature` :
`ed25519:<clé>:<signature>`. La clé y est désignée par un identifiant
(les premiers octets de son empreinte). Un consommateur peut ainsi accepter
deux clés pendant que Contrats change la sienne, puis retirer l'ancienne.
La commande `cles` de Contrats crée une paire. La clé privée va dans
`SIGNATURE_CLE` de Contrats, la clé publique dans `SIGNATURE_CONTRATS` de
Sinistres.

Signer n'est pas chiffrer : les données restent lisibles, et le
chapitre VII.5 a déjà scellé ce qui devait l'être. Une signature n'est pas
non plus un code partagé (HMAC) : avec une clé publique, un consommateur
peut vérifier sans pouvoir signer à son tour. Sinistres, même compromis,
ne publiera pas de faux contrat.

## Valider à l'entrée de Sinistres

Le consommateur de Sinistres contrôle chaque événement avant de
l'appliquer, dans cet ordre :

1. **la signature** : présente, faite par une clé connue, et juste ;
2. **la cohérence** : le sujet du message désigne le contrat de ses
   données ;
3. **le contenu** : ce qui existait déjà, le lecteur du chapitre V.4
   (montants, dates), et les règles de la couverture, dans le domaine.

Un message refusé ne se réessaie pas : relivré, il serait refusé encore.
Il part dans la DLQ des couvertures, avec son motif, pour qu'un humain
regarde. Sans clé publique configurée, Sinistres accepte tout, comme dans
les chapitres précédents, et le dit dans son journal au démarrage.

## Les attaques, contre un système qui signe

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) démarre le système avec la signature et
les comptes NATS. Un vrai événement porte maintenant sa signature :

```text
== Un vrai événement de Contrats, signé
  ce_signature : ed25519:90ca5a24:EXi6C7EvZGMt8qfJ…
  ce_subject : H-1042
  ce_type : contrat.souscrit.v1
```

Le faux contrat de la page 1 n'est plus appliqué, et M. Durand ne peut
rien déclarer dessus :

```text
== 2. Publier un contrat dans le journal contrats
  publié dans contrats : contrat.souscrit.v1 de H-6666, au nom de M. Durand
  couverture H-6666 dans Sinistres : 404
  M. Durand déclare un incendie sur H-6666 : 404
```

Une cinquième attaque essaie de contourner la signature. Elle reprend
**un vrai événement signé**, la souscription de H-1042, et le republie avec
un autre numéro et M. Durand pour assuré, en gardant la signature
d'origine :

```text
== 5. Copier un vrai événement, et le modifier
  republié : la souscription signée de H-1042, devenue H-7777 au nom de M. Durand
  couverture H-7777 dans Sinistres : 404
```

La DLQ dit pourquoi chacun a été refusé :

```text
== La DLQ des couvertures : ce que Sinistres a refusé
  H-6666 : événement non signé
  H-7777 : signature fausse : le message a été modifié, ou ne vient pas de cette clé
```

Republier le vrai message **sans le modifier** ne mène à rien non plus :
il garde son identifiant, et la boîte de réception du chapitre V.4 l'écarte
comme un doublon. Le bilan des quatre attaques de la page 1, avec la
signature et les comptes NATS :

```text
== Le bilan des attaques de VII.6.1
  1. appeler l'API sans son sidecar
  PUT direct sur contrats-api, en-têtes de Mme Garnier : 200, toujours (le réseau : chapitre VIII.4)
  3. écouter les commandes pour Indemnisation
  dossier S-000001 de Mme Martin : réglé
  nats: error: nats: Authorization Violation
  4. demander soi-même un virement
  nats: error: nats: Authorization Violation
  règlements de S-999999 dans Indemnisation : aucun
```

La première reste ouverte, comme prévu : elle se ferme dans le déploiement.

## Et l'identité de la personne ?

Un fait signé dit quel **service** l'a publié, pas quelle **personne** l'a
voulu. Faut-il propager cette identité dans les événements ? Le
chapitre VII.4.1 a répondu non, et l'inventaire du chapitre VII.5 l'a
confirmé. Le nom du gestionnaire n'est d'aucune utilité à Sinistres, et le
publier dans un journal gardé sans limite, c'est le confier à tous ses
abonnés, pour toujours. Le journal d'audit du contexte qui décide garde
cette réponse. Si un consommateur doit remonter à la décision, l'événement
lui en donne le moyen : le contrat, la version et la date.

Dans les **appels**, en revanche, l'identité de la personne voyage déjà :
le BFF joint le jeton de l'utilisateur, et chaque sidecar le vérifie
(chapitre VII.2). C'est l'appel direct, sans jeton, qui reste à fermer.

> [!NOTE]
> **Signer aussi les commandes ?** Les demandes de règlement vers
> Indemnisation se protégeraient de la même façon : Sinistres signe,
> Indemnisation vérifie. Ici, Indemnisation est un simulateur extérieur au
> système ; les comptes NATS de la page 2 suffisent à la démonstration. Une
> vraie banque exigerait les deux, et plus encore : un canal chiffré et
> authentifié par certificats, et des plafonds de virement de son côté.

## Ce qu'il faut retenir du chapitre

- **Entre services, la confiance est implicite** : une API croit les
  en-têtes de son sidecar, un consommateur croit ce qui est dans le topic,
  un exécutant croit ce qui arrive sur son sujet. Chaque confiance
  implicite est une attaque possible depuis le réseau des services.
- **Un compte par service sur le bus, des droits par sujet** : personne
  d'autre ne se connecte, et chacun ne publie que ce que son rôle exige.
  Indemnisation exécute les virements, elle ne peut pas en demander.
- **Un compte dit qui s'est connecté ; une signature dit qui a écrit** :
  elle voyage avec le message, survit au stockage et aux copies, et se
  vérifie avec une clé publique, qui ne permet pas de signer.
- **Valider à l'entrée, dans l'ordre** : la signature, la cohérence des
  attributs et des données, puis le contenu. Un message refusé part en DLQ
  avec son motif ; il ne se réessaie pas.
- **Chaque protection a sa place** : le réseau dans le déploiement, les
  comptes sur le bus, la signature dans le code. L'identité de la personne
  reste dans les appels et dans le journal d'audit, pas dans les
  événements.
