---
title: "VII.3.1 Les rôles ne suffisent pas"
weight: 1
---

# VII.3.1 Les rôles ne suffisent pas

## Ce que dit le jeton, et ce qu'il ne dit pas

Depuis le chapitre VII.2, chaque appel qui atteint Sinistres porte une
identité vérifiée. Le sidecar transmet au service le courriel de la
personne, et ses **rôles** : Keycloak les copie dans la revendication
`groups` du jeton, et oauth2-proxy dans l'en-tête `X-Forwarded-Groups`.

| Personne | Rôles (realm `assurance`) |
|---|---|
| Mme Martin, M. Durand | `assure` |
| M. Lefebvre | `gestionnaire` |
| Mme Garnier | `gestionnaire`, `gestionnaire-senior` |
| M. Roussel, Mme Petit | `expert` |

La tentation est d'écrire l'autorisation avec ces rôles seuls : « un expert
peut expertiser », « un assuré peut lire un dossier ». C'est ce que ferait
une règle dans le sidecar, ou une annotation sur la route. Mais les
questions du métier ne portent jamais sur un rôle seul. Elles portent sur
**une personne et un dossier** :

- un assuré lit *ses* dossiers, ceux de *son* contrat ;
- un expert chiffre les dommages *des dossiers qu'on lui a confiés* ;
- personne n'expertise *son propre* sinistre ;
- seul *le titulaire* change l'IBAN où l'on versera *son* indemnité.

Le jeton ne sait rien de tout cela. Le titulaire d'un contrat, l'expert
missionné sur un dossier sont des **faits du domaine** : ils vivent dans la
base de Sinistres, et changent au fil du dossier. C'est l'exigence E3 du
chapitre VII.1 : *autoriser selon le domaine*.

## La politique d'accès, dans le domaine

Sinistres reçoit un paquet de plus, `internal/domain/acces`. Il ne connaît
ni HTTP ni les jetons. Il connaît un **acteur** (son identifiant, son
courriel, ses rôles), les **faits d'un dossier**, et une fonction par geste
du métier :

```go
// Dossier : ce que le domaine sait du dossier, pour décider.
type Dossier struct {
	Titulaire string // le courriel du titulaire du contrat (la couverture)
	Expert    string // l'expert missionné, s'il y en a un
}

// Expertiser : l'expert missionné sur ce dossier, et lui seul ; jamais sur
// un dossier dont il est lui-même le titulaire.
func Expertiser(a Acteur, d Dossier) error {
	if err := Voir(a, d); err != nil {
		return err
	}
	switch {
	case a.titulaire(d):
		return Refus{"l'assuré n'expertise pas son propre dossier"}
	case !a.Est(Expert):
		return Refus{"seul un expert chiffre les dommages"}
	case d.Expert == "":
		return Refus{"aucun expert n'est missionné sur ce dossier"}
	case !a.missionne(d):
		return Refus{"ce dossier est confié à un autre expert"}
	}
	return nil
}
```

Chaque règle rend l'une de trois réponses :

- **oui** (`nil`) : la commande peut partir vers l'agrégat ;
- **refusé**, avec un motif dans les mots du métier (`Refus`) : la personne
  voit le dossier, mais ce geste ne lui revient pas ;
- **invisible** (`ErrInvisible`) : le dossier ne la regarde pas. Elle n'en
  saura pas plus qu'un dossier qui n'existe pas.

La distinction entre les deux refus compte. Dire « refusé » à M. Durand
quand il demande le dossier S-000001 lui apprendrait que ce dossier existe.
Un numéro de dossier se devine, puisqu'ils se suivent. Un motif lui
apprendrait même pourquoi : « ce n'est pas votre contrat ». Le refus
« introuvable » ne lui apprend rien.

Le dossier gagne un fait de plus : son **expert**. Un gestionnaire le
missionne (`missionner-expert`, `POST /v1/sinistres/{numero}/mission`) ;
l'agrégat le retient, et le trace dans l'historique : « expert missionné :
roussel ». Cette nouvelle opération a d'abord fait échouer le test du
registre des menaces (chapitre VII.1.1). Elle y est entrée avec ses deux
menaces : l'expert qui se missionne lui-même, le dossier confié à un expert
complaisant. L'API du BFF pour changer l'IBAN (page VII.3.3) a suivi le
même chemin. Le registre compte maintenant 30 menaces, au lieu de 26.

![Où se prend la décision : le sidecar dit qui appelle ; le service applicatif charge, dans la transaction de la commande, les faits du dossier ; la politique d'accès du domaine décide : oui, 403 avec un motif, ou 404](decision.svg)

## La matrice des décisions

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) lance le test de la politique. Il passe
cinq gestes pour six personnes sur le dossier S-000001 : contrat de
Mme Martin, confié à M. Roussel. Il compare chaque décision à ce que
diraient les seuls rôles : `assure`, `gestionnaire` ou `expert` pour voir ;
`assure` ou `gestionnaire` pour déclarer ; `gestionnaire` pour missionner ;
`expert` pour expertiser ; `assure` pour changer l'IBAN.

```text
== expertiser
  anonyme                  introuvable
  martin, titulaire        refusé : l'assuré n'expertise pas son propre dossier
  durand, autre assuré     introuvable
  lefebvre, gestionnaire   refusé : seul un expert chiffre les dommages
  roussel, missionné       oui
  petit, autre expert      introuvable   ← les seuls rôles diraient oui
== rectifier
  anonyme                  introuvable
  martin, titulaire        oui
  durand, autre assuré     introuvable   ← les seuls rôles diraient oui
  lefebvre, gestionnaire   refusé : seul le titulaire du contrat change l'IBAN de l'indemnité
  roussel, missionné       refusé : seul le titulaire du contrat change l'IBAN de l'indemnité
  petit, autre expert      introuvable

30 décisions, dont 5 où les seuls rôles se trompent
```

Cinq erreurs sur trente, et toujours dans le même sens : **les rôles seuls
laissent passer**. Ils laissent M. Durand lire, déclarer et changer l'IBAN
sur le contrat de Mme Martin. Ils laissent Mme Petit lire et chiffrer un
dossier qu'on ne lui a pas confié. Ce sont précisément les fraudes jouées
au chapitre VII.1.2, et une règle par rôle ne peut pas les voir : elle ne
connaît pas le dossier.

Le cas de Mme Martin montre l'autre limite des rôles. Son rôle `assure`
lui interdit d'expertiser, et c'est juste. Mais un expert qui aurait aussi
un contrat chez l'assureur aurait les deux rôles. Pour son propre sinistre,
les rôles diraient « oui ». La règle du domaine dit « l'assuré n'expertise
pas son propre dossier », quel que soit le rôle (test
`TestPasJugeEtPartie`).

> [!NOTE]
> **Pourquoi pas un moteur de politiques ?** Des outils comme Open Policy
> Agent, Cedar ou Casbin sortent les règles du code, dans un langage à
> part. Ils ont leur place quand les règles changent plus vite que le code,
> ou quand un même moteur sert de nombreux services. Ici, les règles
> parlent le langage du domaine (titulaire, missionné, délégation). Elles
> ont besoin des faits que seul le service connaît, et changent avec lui.
> Elles restent donc dans son domaine, en Go, testées comme le reste.
