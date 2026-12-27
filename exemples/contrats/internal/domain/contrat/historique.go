package contrat

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// L'historique des garanties d'un contrat est bitemporel (chapitre IV.6,
// porté dans le service au chapitre V.8) : chaque version dit quelles
// garanties s'appliquaient sur une période d'effet, et pendant quelle
// période on l'a tenue pour vraie. Un avenant n'efface jamais une version :
// il la remplace, et la version remplacée reste lisible à la date où on la
// croyait.

// Version : les garanties du contrat du jour Du inclus au jour Au exclu (Au
// nul : sans fin), telles qu'on les a tenues pour vraies de SaisieLe à
// RemplaceeLe exclu (RemplaceeLe nul : on les tient toujours pour vraies).
// Suspendu : le contrat ne couvre rien sur la période, faute de prime payée.
type Version struct {
	ID          int64 // identifiant en base ; 0 : pas encore enregistrée
	Du, Au      time.Time
	Garanties   []Garantie
	Suspendu    bool
	SaisieLe    time.Time
	RemplaceeLe time.Time
}

// Courante dit si on tient encore la version pour vraie.
func (v Version) Courante() bool { return v.RemplaceeLe.IsZero() }

func (v Version) sappliqueLe(jour time.Time) bool {
	return !jour.Before(v.Du) && (v.Au.IsZero() || jour.Before(v.Au))
}

func (v Version) connueLe(t time.Time) bool {
	return !t.Before(v.SaisieLe) && (v.RemplaceeLe.IsZero() || t.Before(v.RemplaceeLe))
}

func (v Version) copie() Version {
	v.Garanties = slices.Clone(v.Garanties)
	return v
}

func cloner(h []Version) []Version {
	res := make([]Version, len(h))
	for i, v := range h {
		res[i] = v.copie()
	}
	return res
}

// JourDe ramène un instant au jour, à 0 h UTC : une date d'effet est un
// jour, pas un instant.
func JourDe(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// Erreurs de lecture de la couverture : ce ne sont pas des règles enfreintes
// par une demande, mais des réponses.
var (
	ErrHorsPeriode = errors.New("le contrat ne courait pas ce jour-là")
	ErrPasEncore   = errors.New("le contrat n'était pas encore souscrit à cette date de connaissance")
)

// Couverture rend la version des garanties qui s'appliquait le jour jour,
// telle qu'on la connaissait à l'instant connuLe. C'est la question de
// Sinistres : « quelles garanties couvraient H-1042 le jour du sinistre ? »,
// et celle de l'audit : « et que savait-on le jour du règlement ? ».
func (c *Contrat) Couverture(jour, connuLe time.Time) (Version, error) {
	jour = JourDe(jour)
	if !c.periode.Contient(jour) {
		return Version{}, fmt.Errorf("contrat %s, %s : %w", c.numero, jour.Format(time.DateOnly), ErrHorsPeriode)
	}
	for _, v := range c.historique {
		if v.connueLe(connuLe) && v.sappliqueLe(jour) {
			return v.copie(), nil
		}
	}
	return Version{}, fmt.Errorf("contrat %s, connu le %s : %w", c.numero, connuLe.Format(time.DateOnly), ErrPasEncore)
}

// Historique renvoie toutes les versions, remplacées comprises, dans
// l'ordre de leur saisie puis de leur effet.
func (c *Contrat) Historique() []Version {
	h := cloner(c.historique)
	slices.SortStableFunc(h, func(a, b Version) int {
		if k := a.SaisieLe.Compare(b.SaisieLe); k != 0 {
			return k
		}
		return a.Du.Compare(b.Du)
	})
	return h
}

// Suspendu dit si le contrat est suspendu aujourd'hui, selon ce qu'on sait.
func (c *Contrat) Suspendu() bool { return c.suspendu }

// Changement est ce qu'un avenant change à une version des garanties : un
// changement, et non une valeur. Porté rétroactivement au 1er mars, un
// plafond s'applique à la version du 1er mars et à toutes les suivantes.
type Changement struct {
	quoi  string
	faire func(v *Version) error
	// evenement nomme le fait, d'après les garanties d'aujourd'hui avant et
	// après le changement.
	evenement func(n Numero, avant, apres []Garantie, effet, le time.Time) Evenement
}

func (ch Changement) String() string { return ch.quoi }

func indice(gs []Garantie, n Nature) int {
	return slices.IndexFunc(gs, func(g Garantie) bool { return g.Nature == n })
}

// PorterPlafond change le plafond d'une garantie.
func PorterPlafond(n Nature, plafond valeur.Montant) Changement {
	return Changement{
		quoi: fmt.Sprintf("plafond %s : %s", n, plafond),
		faire: func(v *Version) error {
			i := indice(v.Garanties, n)
			if i < 0 {
				return avec(ErrGarantieAbsente, "%s", n)
			}
			v.Garanties[i].Plafond = plafond
			return nil
		},
		evenement: func(c Numero, avant, _ []Garantie, _, le time.Time) Evenement {
			ancien := valeur.Montant{}
			if i := indice(avant, n); i >= 0 {
				ancien = avant[i].Plafond
			}
			return PlafondModifie{Contrat: c, Nature: n, Ancien: ancien, Nouveau: plafond, Le: le}
		},
	}
}

// Ajout souscrit une garantie de plus.
func Ajout(g Garantie) Changement {
	return Changement{
		quoi: fmt.Sprintf("ajout %s, plafond %s", g.Nature, g.Plafond),
		faire: func(v *Version) error {
			if indice(v.Garanties, g.Nature) >= 0 {
				return avec(ErrGarantieEnDouble, "%s", g.Nature)
			}
			v.Garanties = append(v.Garanties, g)
			return nil
		},
		evenement: func(c Numero, _, _ []Garantie, _, le time.Time) Evenement {
			return GarantieAjoutee{Contrat: c, Garantie: g, Le: le}
		},
	}
}

// Retrait retire une garantie.
func Retrait(n Nature) Changement {
	return Changement{
		quoi: "retrait " + string(n),
		faire: func(v *Version) error {
			i := indice(v.Garanties, n)
			if i < 0 {
				return avec(ErrGarantieAbsente, "%s", n)
			}
			v.Garanties = slices.Delete(v.Garanties, i, i+1)
			return nil
		},
		evenement: func(c Numero, _, _ []Garantie, _, le time.Time) Evenement {
			return GarantieRetiree{Contrat: c, Nature: n, Le: le}
		},
	}
}

// Suspension suspend le contrat : il ne couvre plus rien, faute de prime
// payée, jusqu'à sa remise en vigueur.
func Suspension(motif string) Changement {
	motif = strings.TrimSpace(motif)
	return Changement{
		quoi: "suspension : " + motif,
		faire: func(v *Version) error {
			if v.Suspendu {
				return ErrDejaSuspendu
			}
			v.Suspendu = true
			return nil
		},
		evenement: func(c Numero, _, _ []Garantie, effet, le time.Time) Evenement {
			return ContratSuspendu{Contrat: c, Effet: effet, Motif: motif, Le: le}
		},
	}
}

// RemiseEnVigueur lève la suspension : le contrat couvre de nouveau.
func RemiseEnVigueur() Changement {
	return Changement{
		quoi: "remise en vigueur",
		faire: func(v *Version) error {
			if !v.Suspendu {
				return ErrPasSuspendu
			}
			v.Suspendu = false
			return nil
		},
		evenement: func(c Numero, _, _ []Garantie, effet, le time.Time) Evenement {
			return ContratRemisEnVigueur{Contrat: c, Effet: effet, Le: le}
		},
	}
}

// sansObjet : le changement ne s'applique pas à une version postérieure à
// sa date d'effet, parce qu'un avenant déjà saisi l'a rendue sans objet (la
// garantie y est déjà retirée, ou déjà souscrite ; le contrat y est déjà
// suspendu, ou remis en vigueur). Cet avenant-là l'emporte sur sa période.
func sansObjet(err error) bool {
	for _, e := range []error{ErrGarantieAbsente, ErrGarantieEnDouble, ErrDejaSuspendu, ErrPasSuspendu} {
		if errors.Is(err, e) {
			return true
		}
	}
	return false
}

// Amender passe un avenant qui prend effet le jour effet, saisi à
// l'instant maintenant. L'effet peut précéder la saisie (avenant
// rétroactif), jamais la suivre, ni précéder la souscription. Chaque version
// que l'avenant touche est vérifiée : un avenant rétroactif qui rendrait une
// version passée invalide est refusé, comme s'il était saisi ce jour-là.
func (c *Contrat) Amender(effet time.Time, ch Changement, maintenant time.Time) error {
	effet, aujourdhui := JourDe(effet), JourDe(maintenant)
	switch {
	case effet.After(aujourdhui):
		return fmt.Errorf("contrat %s : %w", c.numero, avec(ErrEffetFutur, "effet le %s, saisi le %s",
			effet.Format(time.DateOnly), aujourdhui.Format(time.DateOnly)))
	case effet.Before(c.periode.Debut()):
		return fmt.Errorf("contrat %s : %w", c.numero, avec(ErrEffetAvantContrat, "effet le %s, contrat du %s",
			effet.Format(time.DateOnly), c.periode.Debut().Format(time.DateOnly)))
	}
	avant := c.Garanties()
	err := c.modifier(maintenant, func(x *Contrat) (Evenement, error) {
		if err := x.reecrire(effet, ch, x.modifieLe); err != nil {
			return nil, err
		}
		return ch.evenement(x.numero, avant, x.garanties, effet, x.modifieLe), nil
	})
	if err != nil || !effet.Before(aujourdhui) {
		return err
	}
	// Rétroactif : le passé a changé. Le fait courant (plafond modifié…) a
	// mis à jour le présent ; celui-ci dit aux lecteurs du passé ce qui s'y
	// applique désormais, depuis la date d'effet.
	var depuis []Version
	for _, v := range c.Historique() {
		if v.Courante() && (v.Au.IsZero() || v.Au.After(effet)) {
			depuis = append(depuis, v)
		}
	}
	c.evenements = append(c.evenements, AvenantRetroactif{Contrat: c.numero, Effet: effet, Quoi: ch.quoi,
		Versions: depuis, Le: c.modifieLe})
	return nil
}

// aLaDate ajoute au refus le jour de la version qui enfreint la règle : un
// avenant rétroactif peut la casser dans le passé seulement.
func aLaDate(err error, jour time.Time) error {
	quand := "version du " + jour.Format("02/01/2006")
	var r *refus
	if errors.As(err, &r) {
		return &refus{r.regle, r.detail + ", " + quand}
	}
	var e *ErreurRegle
	if errors.As(err, &e) {
		return &refus{e, quand}
	}
	return fmt.Errorf("%s : %w", quand, err)
}

// reecrire applique le changement aux versions courantes que la date
// d'effet touche : celle qui la couvre, coupée en deux si elle commence
// avant, et toutes les suivantes. Les versions touchées sont remplacées, les
// nouvelles saisies à l'instant le.
func (c *Contrat) reecrire(effet time.Time, ch Changement, le time.Time) error {
	var nouvelles []Version
	for i, v := range c.historique {
		if !v.Courante() || (!v.Au.IsZero() && !v.Au.After(effet)) {
			continue // remplacée, ou finie avant l'effet
		}
		couvre := !v.Du.After(effet)
		n := v.copie()
		n.ID, n.SaisieLe = 0, le
		if couvre {
			n.Du = effet
		}
		if err := ch.faire(&n); err != nil {
			if !couvre && sansObjet(err) {
				continue
			}
			return err
		}
		if err := verifierGaranties(n.Garanties, c.bien); err != nil {
			if couvre && n.Du.Equal(JourDe(le)) {
				return err
			}
			return aLaDate(err, n.Du)
		}
		if couvre && v.Du.Before(effet) {
			debut := v.copie()
			debut.ID, debut.Au, debut.SaisieLe = 0, effet, le
			nouvelles = append(nouvelles, debut)
		}
		c.historique[i].RemplaceeLe = le
		nouvelles = append(nouvelles, n)
	}
	c.historique = append(c.historique, nouvelles...)
	// Le présent : la version qui s'applique aujourd'hui, selon ce qu'on sait.
	for _, v := range c.historique {
		if v.Courante() && v.sappliqueLe(JourDe(le)) {
			c.garanties, c.suspendu = slices.Clone(v.Garanties), v.Suspendu
		}
	}
	return nil
}
