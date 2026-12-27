---
title: "V.12.3 Rapprocher, relancer, suspendre"
weight: 3
---

# V.12.3 Rapprocher, relancer, suspendre

## Le relevé, seule source de vérité

Que le prestataire ait accepté un prélèvement ne dit pas qu'il est payé.
La banque de l'assuré a plusieurs jours pour le rejeter. Ce qui est payé,
c'est ce que dit le **relevé** du prestataire, un fichier quotidien, une
ligne par prélèvement dont le sort est connu. Le **rapprochement**
confronte chaque ligne à ce que la compagnie attendait :

```go
func Rapprocher(a *Appel, l LigneReleve, maintenant time.Time) Issue {
	switch {
	case a == nil:
		return Inconnue
	case l.Montant != a.Montant:
		return EcartDeMontant
	case !a.Constater(Resultat{Prelevement: l.Prelevement, Paye: l.Paye, Motif: l.Motif}, maintenant):
		return Perimee
	}
	return Rapprochee
}
```

Une ligne inconnue, ou dont le montant diffère, n'est **pas appliquée** :
elle est notée avec son issue, pour qu'un gestionnaire l'examine. Appliquer
à l'aveugle un paiement de 3,04 € sur un appel de 30,42 €, ce serait
dire l'appel payé ou le laisser dû, et dans les deux cas se tromper sans
le savoir. Une ligne « périmée » parle d'une présentation qui n'est plus
la courante, `…/P1` quand l'appel en est à `…/P2` : elle est notée, et
ne change rien.

Chaque ligne s'applique dans **sa** transaction, et sa clé, l'identifiant
de ligne du prestataire, est écrite dans `lignes_releve` dans la même
transaction que l'appel. Un relevé reçu deux fois, ou rejoué après une
panne au milieu du fichier, ne compte rien deux fois : c'est la table des
messages traités du chapitre [V.4](../../integration/idempotence/),
pour un fichier au lieu d'un topic.

La démonstration ([`demo.sh`](demo.sh), [`resultats.txt`](resultats.txt))
suit cinq contrats, souscrits pour de bon dans Contrats, et leurs
appels d'avril. Le relevé du 8 avril est préparé avec soin : deux rejets,
une ligne absente, un montant faux, une ligne d'un contrat qui n'existe
pas.

```text
== TestDemoImpayes
  1. Le 05/04 : cinq appels d'avril émis et présentés
     5 prélèvements présentés, 5 débits chez le prestataire
  2. Le relevé du 08/04 : deux rejets, une ligne manquante, un montant faux, une ligne inconnue
     reçu, 5 lignes : inconnue 1, rapprochée 3, écart de montant 1
     reçu une seconde fois, 5 lignes : déjà appliquée 5
       H-1042/2026-04  a_presenter 1 présentation(s), provision insuffisante
       H-1043/2026-04  paye        1 présentation(s)
       H-1044/2026-04  impaye      1 présentation(s), compte clos, mise en demeure le 08/04
       H-1045/2026-04  presente    1 présentation(s)
       H-1046/2026-04  presente    1 présentation(s)
```

Trois lignes rapprochées : un paiement (H-1043) et deux rejets. Le rejet
de H-1042 faute de provision est le premier : l'appel redevient « à
présenter », pour dans sept jours. Le compte clos de H-1044 ne se
représente pas : l'appel est impayé, et l'assuré mis en demeure le jour
même. La ligne de H-1045, à 3,04 €, est écartée, et l'appel reste
présenté. Le relevé reçu une seconde fois ne change rien.

## Ce que le relevé ne dit pas

Le rapprochement ne regarde pas seulement ce qui arrive : il cherche ce
qui **manque**. Un prélèvement dont aucun relevé ne parle peut s'être
perdu chez le prestataire, ou n'avoir jamais été émis. Personne ne
s'en apercevra, sauf si quelqu'un le cherche.

```text
  3. Le 12/04 : ce que le relevé n'a pas dit
     H-1045/2026-04/P1 : présenté le 05/04, aucune ligne rapprochée
     H-1046/2026-04/P1 : présenté le 05/04, aucune ligne rapprochée
```

H-1045 (la ligne écartée) et H-1046 (la ligne absente) sont présentés
depuis sept jours, sans nouvelle. La requête qui les trouve est la
symétrique du rapprochement : les appels présentés, dont le prélèvement
en cours a été noté avant une date, et qui sont toujours « présentés ».
Ce que le gestionnaire en fait, interroger le prestataire, ne
s'automatise pas ici. L'essentiel est que la liste existe.

## La représentation, puis l'impayé

Le 15 avril, la présentation reprend l'appel de H-1042 : seconde
présentation, `…/P2`, une nouvelle clé d'idempotence. Le relevé du 18
avril est complet, cette fois ; il porte aussi les lignes du 8, que le
prestataire répète, et que le rapprochement reconnaît.

```text
  4. Le 15/04 : la représentation ; le relevé du 18/04
     1 prélèvement présenté de nouveau
     reçu, 6 lignes : déjà appliquée 3, rapprochée 3
       H-1042/2026-04  impaye      2 présentation(s), provision insuffisante, mise en demeure le 18/04
       H-1043/2026-04  paye        1 présentation(s)
       H-1044/2026-04  impaye      1 présentation(s), compte clos, mise en demeure le 08/04
       H-1045/2026-04  paye        1 présentation(s)
       H-1046/2026-04  paye        1 présentation(s)
```

Le second rejet faute de provision fait de H-1042 un impayé :
`PresentationsMax` vaut 2. Le domaine le décide seul, sans savoir ce
qu'est un relevé :

```go
	switch {
	case r.Paye:
		a.Etat = Paye
	case r.Motif.Retentable() && a.Presentations < PresentationsMax:
		a.Etat, a.Motif = APresenter, string(r.Motif)
		a.PresenterLe = contrat.JourDe(maintenant.Add(DelaiRepresentation))
	default:
		a.Etat, a.Motif = Impaye, string(r.Motif)
		a.MiseEnDemeure = contrat.JourDe(maintenant)
	}
```

## Suspendre la garantie

Le Code des assurances (article L113-3) laisse à l'assureur une voie
précise : faute de paiement, une **mise en demeure**, puis la garantie
suspendue trente jours plus tard, le contrat résiliable dix jours après.
L'exemple s'arrête à la suspension, et ne fait pas de la lettre un
courrier : la date suffit au calcul.

La suspension n'est pas l'affaire de l'encaissement, mais du contrat.
Le service ne touche pas à la table `contrats` : il passe par la commande
qui existe depuis le chapitre [V.8](../../avenants/couverture/),
`Modifier(…, Suspendre(…))`, avec sa transaction, sa version, sa ligne
d'historique et son événement.

```go
		motif := fmt.Sprintf("cotisation %s impayée (%s), mise en demeure du %s", a.Ref, a.Motif, a.MiseEnDemeure.Format("02/01/2006"))
		_, err := s.contrats.Modifier(ctx, a.Contrat, nil, Suspendre(s.maintenant(), motif))
		if err != nil && !errors.Is(err, contrat.ErrDejaSuspendu) {
			return n, fmt.Errorf("suspendre %s : %w", a.Contrat, err)
		}
```

Le contrat d'abord, l'appel ensuite, dans deux transactions. Si le
traitement tombe entre les deux, le passage suivant retrouve l'appel
impayé, redemande la suspension, se voit répondre `ErrDejaSuspendu`, et
passe l'appel à « suspendu ». Dans l'ordre inverse, une panne laisserait
un appel « suspendu » sur un contrat qui couvre encore, et rien ne le
reprendrait.

```text
  5. Trente jours après la mise en demeure, la garantie est suspendue
     07/05 : 0 contrat(s) suspendu(s)
     08/05 : 1 contrat(s) suspendu(s)
     18/05 : 1 contrat(s) suspendu(s)
     H-1042 : garantie suspendue à compter du 18/05/2026
     H-1044 : garantie suspendue à compter du 08/05/2026
     événements contrat.suspendu.v1 dans l'outbox : 2
       H-1042/2026-04  suspendu    2 présentation(s), provision insuffisante, mise en demeure le 18/04
       H-1043/2026-04  paye        1 présentation(s)
       H-1044/2026-04  suspendu    1 présentation(s), compte clos, mise en demeure le 08/04
       H-1045/2026-04  paye        1 présentation(s)
       H-1046/2026-04  paye        1 présentation(s)
--- PASS: TestDemoImpayes
```

Le 7 mai, rien : la mise en demeure de H-1044 date du 8 avril. Le 8 mai,
sa garantie est suspendue, à compter du jour même ; H-1042 suit le 18 mai.
Deux événements `contrat.suspendu.v1` sont dans l'outbox, publiés comme
toute modification du contrat.

> [!IMPORTANT]
> Sinistres ne lit pas encore `contrat.suspendu.v1` : la page
> [V.8.3](../../avenants/couverture/) l'a noté, et ce chapitre le rend
> pressant. Une suspension par impayé est la plus fréquente de toutes, et
> une suspension ignorée laisse Sinistres couvrir un contrat qui ne couvre
> plus. Le contrat d'attentes de Sinistres
> ([chapitre V.10](../../tests-contrat/)) devra l'ajouter.

## Ce qu'il faut retenir du chapitre

- **Le calendrier est un déclencheur comme un autre.** Un traitement par
  lots dans un monde d'événements prend une transaction par lot, se
  relance sans dommage grâce à une clé naturelle, et produit des faits
  plutôt que de laisser les autres scruter ses tables. La clé unique
  protège des doublons ; elle ne coordonne pas deux traitements.
- **Les dates et les centimes ont leurs règles.** Une prime se répartit,
  elle ne se divise pas ; le 31 janvier plus un mois est le 28 février.
  Ces bogues ne se voient qu'avec du volume : deux mille échéanciers les
  ont trouvés.
- **Un prestataire externe se tient derrière une couche anticorruption.**
  Sa langue (codes SEPA, champs, devises) s'arrête à la frontière ; ce
  qu'elle ne comprend pas, elle le refuse ou le signale, sans le deviner.
- **Un appel réseau qui échoue a peut-être réussi.** Noter l'intention
  avant d'envoyer, renvoyer tant qu'on n'a pas la réponse, avec pour clé
  d'idempotence le nom stable de l'intention : la même panne, sans clé,
  débite Mme Martin deux fois.
- **Le relevé fait foi, et le rapprochement cherche aussi ce qui manque.**
  Chaque ligne une seule fois, les écarts examinés et non appliqués ;
  l'impayé suit une procédure datée, et la suspension passe par la
  commande du contrat, qui publie son événement.
