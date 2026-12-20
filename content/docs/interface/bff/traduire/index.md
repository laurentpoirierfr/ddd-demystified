---
title: "VI.1.3 Traduire sans décider"
weight: 3
---

# VI.1.3 Traduire sans décider

## Le BFF parle la langue de l'écran

Contrats et Sinistres parlent la langue de leur contexte : un `assure`, un
`bien`, une `version` pour le verrou optimiste, un `historique` complet, une
`escalade` vers le gestionnaire. L'écran parle celle de l'assuré : un
titulaire, une adresse, où en est mon dossier, et depuis quand.

Le BFF traduit de l'une à l'autre. Il le fait **par construction** : ses
types ne décodent que ce que l'écran affiche. Un champ qui n'est pas dans
le type n'est pas lu, et ne peut donc pas ressortir.

```go
type contrat struct {
	Numero string `json:"numero"`
	Assure struct {
		Nom string `json:"nom"`
	} `json:"assure"`
	Bien struct {
		Adresse string `json:"adresse"`
	} `json:"bien"`
	Effet     string     `json:"effet"`
	Fin       string     `json:"fin,omitempty"`
	Statut    string     `json:"statut"`
	Garanties []Garantie `json:"garanties"`
}
```

La démonstration compare les champs reçus des deux services à ceux de la
réponse du BFF ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt)) :

```text
== Les champs, chez les services et dans la réponse du BFF
  28 champs chez Contrats et Sinistres, 18 dans la réponse du BFF
  écartés par le BFF :
    contrat.$schema
    contrat.assure.courriel
    contrat.bien.valeur_centimes
    contrat.modifie_le
    contrat.souscrit_le
    contrat.version
    sinistres.[].contrat
    sinistres.[].escalade
    sinistres.[].historique.[].quoi
    sinistres.[].iban
    sinistres.[].version
  repris sous un autre nom : assure.nom → titulaire, bien.adresse → adresse, la date de la dernière ligne de l'historique → depuis
```

Certains écarts sont du confort : la `version` ne sert qu'à écrire, et
l'écran n'écrit pas le contrat. D'autres protègent : l'IBAN complet, même
masqué ailleurs, n'a rien à faire dans une page qu'on affiche ; l'`escalade`
est une affaire interne entre Sinistres et le gestionnaire. Ce que le
navigateur ne reçoit pas, il ne peut ni l'afficher par erreur, ni le
laisser dans un cache, ni le montrer dans ses outils de développement.

> [!TIP]
> Écarter par construction, en ne décodant que l'utile, vaut mieux
> qu'écarter par liste noire, en supprimant les champs sensibles. Le jour
> où Sinistres ajoute un champ, le premier BFF l'ignore ; le second le
> laisse passer.

## Le BFF ne décide pas

La pente d'un BFF est de devenir intelligent : « l'écran sait déjà que le
contrat ne couvre pas le vol, refusons tout de suite, on évite un appel ».
C'est recopier une règle du contexte Sinistres hors de Sinistres, et il y
aurait alors deux endroits pour la changer, dont un que l'équipe des
sinistres ne connaît pas.

Le BFF de l'espace assuré relaie la déclaration et rend la réponse de
Sinistres, quelle qu'elle soit :

```text
== Déclarer depuis l'espace : le BFF relaie, Sinistres décide
  un vol, que le contrat ne couvre pas : 201 {"numero":"S-000002","etat":"refuse","motif":"contrat H-1042, vol : garantie non souscrite"}
  un IBAN dont la clé est fausse       : 422 {"detail":"IBAN invalide : clé de contrôle fausse","errors":["body.iban : IBAN invalide : clé de contrôle fausse"]}
  un sinistre survenu dans le futur    : 422 {"detail":"déclaration invalide : survenu le 2099-01-01, dans le futur","errors":["body.survenu_le : déclaration invalide : survenu le 2099-01-01, dans le futur"]}
  un contrat glissé dans la saisie     : 422 {"detail":"validation failed","errors":["body.contrat : unexpected property"]}
  requêtes reçues par Sinistres : 201 422 422
```

Le vol est déclaré, puis refusé par Sinistres, avec son motif : c'est le
domaine du chapitre V.1 qui parle. Les deux premiers `422` sont les refus du
métier, en `application/problem+json`, avec le champ qu'ils concernent ;
l'écran les affiche tels quels, sous ce champ (chapitre VI.3). Le BFF ne
vérifie ni la clé d'un IBAN ni une date : Sinistres le fait déjà, et le
fera toujours, quelle que soit l'interface.

Une seule requête est arrêtée par le BFF : celle qui glisse un champ
`contrat` dans la saisie. Ce n'est pas une règle du métier, c'est la forme
de **son** API : le contrat vient du chemin (`/api/espace/H-1042/…`), et le
schéma de la déclaration, que le BFF publie en OpenAPI, refuse tout champ
inconnu (`additionalProperties: false`, chapitre VI.3). Sinistres ne la
reçoit pas. Le BFF garde sa porte ; il ne juge pas ce qui la passe.

## Ce que le BFF importe

Un BFF qui ne décide rien n'a pas besoin des domaines qu'il compose. On le
vérifie sur ses dépendances :

```text
== Ce que le BFF importe : ni le domaine de Contrats, ni celui de Sinistres
  paquets des exemples contrats ou sinistres parmi ses dépendances : 0
  lignes de Go, tests exclus :
    internal/compose    396
    internal/proxy      134
    internal/web        130
    cmd/bff             155
```

Il connaît les **contrats d'API** de Contrats et de Sinistres, ce qu'ils
publient en OpenAPI (chapitre V.3), pas leur code. C'est ce qui permet aux
trois équipes d'avancer chacune à son rythme : Sinistres peut changer son
domaine du tout au tout, tant que `GET /v1/sinistres?contrat=` rend les
mêmes champs.

## Ce que le BFF fait, et ce qu'il ne fait pas

| Le BFF de l'espace assuré | Il le fait | Il ne le fait pas |
|---|---|---|
| Servir l'application | la page, ses fichiers, la CSP | — |
| Router | les routes déclarées, avec leurs méthodes | relayer un préfixe entier |
| Composer | deux appels en parallèle, réponse partielle ou erreur | attendre l'un après l'autre |
| Traduire | garder, renommer, assembler pour l'écran | recopier tout ce que les services renvoient |
| Décider | — | couvrir ou non, chiffrer, valider un IBAN |
| Autoriser | — | dire qui est l'assuré et ce qu'il peut voir : partie VII |

## Ce qu'il faut retenir du chapitre

- **Une passerelle par interface** : le BFF est écrit pour l'espace assuré,
  par son équipe, avec les seules API dont l'écran a besoin. Il ne sert pas
  le poste du gestionnaire ni l'outil de l'expert.
- **Rien n'est relayé sans être déclaré, jusqu'à la méthode** : un proxy qui
  relaie un préfixe entier a laissé l'assuré chiffrer ses dommages et
  résilier son contrat ; la table de routage restreinte les refuse sans
  qu'aucun service ne soit appelé.
- **Composer pour l'écran, en parallèle** : une requête au lieu de deux, le
  plus lent des appels au lieu de leur somme, et pour chaque source un choix
  explicite entre réponse dégradée et erreur.
- **Traduire par construction** : ne décoder que ce que l'écran affiche, et
  ce qui n'est pas décodé ne sort pas ; 11 champs sur 28 restent dans le
  BFF, dont l'IBAN et l'escalade.
- **Le BFF ne décide pas** : les refus du métier viennent des contextes et
  passent tels quels ; le BFF n'importe aucun de leurs paquets. Qui est
  l'assuré, et ce qu'il a le droit de voir, reste à faire : c'est la
  partie VII.
