---
title: "VII.3.2 Sinistres décide"
weight: 2
---

# VII.3.2 Sinistres décide

## Décider sur l'état que la commande modifie

La politique de la page précédente a besoin de faits : le titulaire du
contrat, l'expert missionné. Le service applicatif les lit **dans la même
transaction** que la commande, juste avant de la passer à l'agrégat :

```go
func (s *SinistreService) modifier(ctx context.Context, numero string, regle func(acces.Acteur, acces.Dossier) error,
	f func(*sinistre.Sinistre) error) (*sinistre.Sinistre, error) {
	var sin *sinistre.Sinistre
	err := s.uow.Do(ctx, func(ctx context.Context, r Repositories) error {
		var err error
		if sin, err = r.Sinistres.Lire(ctx, numero); err != nil {
			return err
		}
		if s.autoriser {
			d, err := faits(ctx, r, sin) // titulaire (la couverture), expert (le dossier)
			if err != nil {
				return err
			}
			if err := s.controler(ctx, regle, d, "sinistre "+numero); err != nil {
				return err
			}
		}
		if err := f(sin); err != nil {
		…
```

L'ordre compte. Décider *avant* d'ouvrir la transaction, sur une lecture
séparée, laisserait une fenêtre : un gestionnaire confie le dossier à
Mme Petit entre la vérification et l'expertise de M. Roussel, et M. Roussel
chiffre un dossier qui n'est plus le sien. Lue dans la transaction, avec le
verrou optimiste du chapitre V.2, la décision porte sur l'état même que la
commande modifie.

Trois autres choix, chacun dans sa couche :

- **L'adaptateur HTTP** traduit les en-têtes du sidecar en `acces.Acteur`,
  posé dans le contexte de la requête (`httpapi.Identite`). Il ne décide
  rien.
- **`controler`** traduit « invisible » en `ErrIntrouvable`, *avec le
  message d'un dossier qui n'existe pas* ; l'adaptateur en fait un 404. Un
  refus devient un 403 dont le détail est le motif du domaine.
- **La configuration** active le contrôle par défaut
  (`AUTORISATION_ENABLED=true`). Le désactiver est un choix explicite,
  annoncé au démarrage par un avertissement : seules les démonstrations des
  parties V et VI le font, car elles tournent sans identité.

Contrats reçoit le même traitement, avec ses propres faits et ses propres
mots (paquet `acces` de Contrats). L'assuré lit et résilie son contrat. Le
gestionnaire gère le portefeuille. La page suivante y ajoute la délégation.
Les deux paquets ne partagent rien : « titulaire » n'a pas la même source
dans les deux contextes. Pour Contrats, c'est l'assuré du contrat ; pour
Sinistres, c'est le courriel de la couverture, reçu par les événements de
Contrats.

## Le dossier de Mme Martin, rejoué par chacun

La démonstration ([`demo.sh`](demo.sh), sortie complète dans
[`resultats.txt`](resultats.txt)) démarre le système avec le contrôle
activé, Keycloak et les sidecars. Chaque personne appelle avec son propre
jeton, à travers le sidecar. Mme Martin déclare un dégât des eaux, avec
l'IBAN d'un compte clos, et M. Durand tente de s'en mêler :

```text
== Mme Martin déclare un dégât des eaux, avec l'IBAN d'un compte clos
  Mme Martin déclare                                 : 201 S-000001, en_expertise
  M. Durand déclare sur le contrat de Mme Martin     : 404 « contrat H-1042 : couverture H-1042 : introuvable »
  M. Durand déclare sur un contrat qui n'existe pas  : 404 « contrat H-9999 : couverture H-9999 : introuvable »
  M. Durand lit S-000001                             : 404 « sinistre S-000001 : introuvable »
  M. Durand lit S-999999, qui n'existe pas           : 404 « sinistre S-999999 : introuvable »
  M. Durand liste les dossiers de H-1042             : 404 « couverture H-1042 : introuvable »
  Mme Martin liste les dossiers de H-1042            : 200
```

Pour M. Durand, le dossier de Mme Martin et un dossier qui n'existe pas
répondent de la même façon : même code, même phrase. Au chapitre VII.2.3,
avec son propre jeton, il lisait ce dossier : 200.

Puis l'expertise. Au chapitre VII.2.3, Mme Martin chiffrait elle-même son
dossier à un million d'euros, avec un vrai jeton. Désormais, l'expertise
suit le métier :

```text
== L'expertise : qui chiffre les dommages ?
  M. Roussel, expert, avant toute mission            : 404 « sinistre S-000001 : introuvable »
  Mme Martin se missionne M. Roussel                 : 403 « seul un gestionnaire missionne un expert »
  M. Lefebvre, gestionnaire, missionne M. Roussel    : 200
    expert du dossier                                : roussel
  Mme Martin expertise son dossier, 1 000 000 €      : 403 « l'assuré n'expertise pas son propre dossier »
  M. Lefebvre expertise                              : 403 « seul un expert chiffre les dommages »
  Mme Petit, une autre experte                       : 404 « sinistre S-000001 : introuvable »
  M. Roussel lit le dossier                          : 200
  M. Roussel expertise, 3 450 €                      : 200
```

Avant sa mission, M. Roussel ne voit pas le dossier. Un expert ne parcourt
pas les sinistres de tous les assurés : il reçoit ceux qu'on lui confie.

Indemnisation refuse ensuite le virement : le compte est clos. Le dossier
attend un nouvel IBAN, et c'est le geste le plus convoité du chapitre
VII.1, celui qui détourne l'indemnité :

```text
== Indemnisation refuse le virement : le compte est clos
  état du dossier                                    : coordonnees_a_rectifier
  M. Lefebvre change l'IBAN de l'indemnité           : 403 « seul le titulaire du contrat change l'IBAN de l'indemnité »
  M. Roussel change l'IBAN de l'indemnité            : 403 « seul le titulaire du contrat change l'IBAN de l'indemnité »
  M. Durand change l'IBAN de l'indemnité             : 404 « sinistre S-000001 : introuvable »
```

Même le gestionnaire ne le peut pas : l'argent va au titulaire, et à lui
seul. Le tableau de bord et les couvertures, enfin, sont des outils de
pilotage :

```text
== Le pilotage
  Mme Martin lit le tableau de bord                  : 403 « réservé aux gestionnaires »
  Mme Martin lit la couverture de H-1042             : 403 « réservé aux gestionnaires »
  M. Lefebvre lit le tableau de bord                 : 200
```

## Ce qui reste ouvert

Le service croit les en-têtes `X-Forwarded-*`. C'est juste quand ils
viennent du sidecar, qui écrase ceux de l'appelant (chapitre VII.2.3).
Mais la démonstration tourne sur une seule machine, et le port du service
reste joignable sans passer par lui :

```text
== Sans le sidecar, sur le port du service
  sans en-tête d'identité (anonyme), lire S-000001   : 404
  avec des en-têtes forgés (gestionnaire)            : 200
```

Sans en-tête, l'appelant est anonyme et ne voit rien : le contrôle refuse
par défaut. Mais quiconque atteint le port peut se déclarer gestionnaire.
La règle ne change pas : **le sidecar doit être le seul chemin vers le
service**. En Kubernetes (partie VIII), le service n'écoutera que sur
l'interface locale du pod, et une politique réseau n'ouvrira que le port
du sidecar. Le chapitre VII.6 ajoutera l'identité des services eux-mêmes,
pour que l'en-tête ne soit plus cru sur sa seule présence.
