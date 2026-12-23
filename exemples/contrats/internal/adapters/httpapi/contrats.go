package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/app"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/acces"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

type handlers struct {
	contrats ContratService
	log      *slog.Logger
}

func (h handlers) register(api huma.API) {
	op := func(id, method, path, resume, desc string) huma.Operation {
		return huma.Operation{OperationID: id, Method: method, Path: path, Summary: resume, Description: desc, Tags: []string{"contrats"}}
	}
	souscrire := op("souscrire", http.MethodPost, "/v1/contrats", "Souscrire un contrat", "Publie contrat.souscrit.v2.")
	souscrire.DefaultStatus = http.StatusCreated
	huma.Register(api, souscrire, h.souscrire)
	huma.Register(api, op("lire-contrat", http.MethodGet, "/v1/contrats/{numero}", "Lire un contrat", ""), h.lire)
	huma.Register(api, op("lister-contrats", http.MethodGet, "/v1/contrats", "Lister les contrats",
		"Par numéro croissant, paginés par curseur."), h.lister)
	huma.Register(api, op("ajouter-garantie", http.MethodPost, "/v1/contrats/{numero}/garanties",
		"Ajouter une garantie", "Publie contrat.garantie-ajoutee.v2."), h.ajouterGarantie)
	huma.Register(api, op("retirer-garantie", http.MethodDelete, "/v1/contrats/{numero}/garanties/{nature}",
		"Retirer une garantie", "Publie contrat.garantie-retiree.v1."), h.retirerGarantie)
	huma.Register(api, op("modifier-plafond", http.MethodPut, "/v1/contrats/{numero}/garanties/{nature}/plafond",
		"Modifier le plafond d'une garantie", "Publie contrat.plafond-modifie.v1."), h.modifierPlafond)
	huma.Register(api, op("changer-de-bien", http.MethodPost, "/v1/contrats/{numero}/changement-de-bien",
		"Déclarer un déménagement", "Publie contrat.bien-change.v1."), h.changerBien)
	huma.Register(api, op("resilier", http.MethodPost, "/v1/contrats/{numero}/resiliation",
		"Résilier le contrat", "Publie contrat.resilie.v1. Un contrat résilié refuse toute commande (409)."), h.resilier)
}

func etag(c *contrat.Contrat) string { return `"` + strconv.Itoa(c.Version()) + `"` }

func sortie(c *contrat.Contrat) *ContratSortie {
	return &ContratSortie{ETag: etag(c), Body: versCorps(c)}
}

// montant : les étiquettes minimum:"0" ont déjà refusé les négatifs.
func montant(c int64) valeur.Montant {
	m, _ := valeur.Centimes(c)
	return m
}

func garantie(g GarantieCorps) (contrat.Garantie, error) {
	f := valeur.FranchiseFixe(montant(g.Franchise.FixeCentimes))
	if g.Franchise.Pourcent != 0 {
		var err error
		f, err = valeur.FranchiseProportionnelle(g.Franchise.Pourcent, montant(g.Franchise.MinCentimes), montant(g.Franchise.MaxCentimes))
		if err != nil {
			return contrat.Garantie{}, &contrat.ErreurValidation{Champs: []contrat.ErreurChamp{{Champ: "franchise", Message: err.Error()}}}
		}
	}
	return contrat.Garantie{Nature: contrat.Nature(g.Nature), Franchise: f, Plafond: montant(g.PlafondCentimes), Vetuste: g.VetustePourcent}, nil
}

func jour(champ, s string) (time.Time, error) {
	t, err := time.Parse(formatJour, s)
	if err != nil {
		return t, &contrat.ErreurValidation{Champs: []contrat.ErreurChamp{{Champ: champ, Message: "date AAAA-MM-JJ attendue"}}}
	}
	return t, nil
}

func (h handlers) souscrire(ctx context.Context, in *SouscrireEntree) (*ContratCreeSortie, error) {
	effet, err := jour("effet", in.Body.Effet)
	if err != nil {
		return nil, h.probleme(ctx, err, "body")
	}
	gs := make([]contrat.Garantie, len(in.Body.Garanties))
	for i, g := range in.Body.Garanties {
		if gs[i], err = garantie(g); err != nil {
			return nil, h.probleme(ctx, err, fmt.Sprintf("body.garanties[%d]", i))
		}
	}
	c, err := h.contrats.Souscrire(ctx, app.Souscription{
		Numero: contrat.Numero(in.Body.Numero), Effet: effet, Garanties: gs,
		Assure: contrat.Assure{Nom: in.Body.Assure.Nom, Courriel: in.Body.Assure.Courriel},
		Bien:   contrat.Bien{Adresse: in.Body.Bien.Adresse, Valeur: montant(in.Body.Bien.ValeurCentimes)},
	})
	if err != nil {
		return nil, h.probleme(ctx, err, "body")
	}
	return &ContratCreeSortie{Location: "/v1/contrats/" + string(c.Numero()), ETag: etag(c), Body: versCorps(c)}, nil
}

func (h handlers) lire(ctx context.Context, in *NumeroEntree) (*ContratSortie, error) {
	c, err := h.contrats.Lire(ctx, contrat.Numero(in.Numero))
	if err != nil {
		return nil, h.probleme(ctx, err, "")
	}
	return sortie(c), nil
}

func (h handlers) lister(ctx context.Context, in *ListerEntree) (*PageSortie, error) {
	p, err := h.contrats.Lister(ctx, app.Filtre{Courriel: in.Courriel, Apres: contrat.Numero(in.Apres), Limite: in.Limite})
	if err != nil {
		return nil, h.probleme(ctx, err, "query")
	}
	out := &PageSortie{}
	out.Body.Contrats = make([]ContratCorps, len(p.Contrats))
	for i, c := range p.Contrats {
		out.Body.Contrats[i] = versCorps(c)
	}
	out.Body.Suivant = string(p.Suivant)
	return out, nil
}

// attendue lit l'en-tête If-Match : "3", W/"3", ou absent.
func attendue(c Condition) (*int, error) {
	if c.IfMatch == "" || c.IfMatch == "*" {
		return nil, nil
	}
	v, err := strconv.Atoi(strings.Trim(strings.TrimPrefix(c.IfMatch, "W/"), `"`))
	if err != nil {
		return nil, huma.Error400BadRequest("If-Match : ETag de la forme \"3\" attendu")
	}
	return &v, nil
}

// modifier est le chemin commun des commandes : la condition, la commande,
// la réponse.
func (h handlers) modifier(ctx context.Context, n NumeroEntree, cond Condition, cmd app.Commande) (*ContratSortie, error) {
	v, err := attendue(cond)
	if err != nil {
		return nil, err
	}
	c, err := h.contrats.Modifier(ctx, contrat.Numero(n.Numero), v, cmd)
	if err != nil {
		return nil, h.probleme(ctx, err, "body")
	}
	return sortie(c), nil
}

func (h handlers) ajouterGarantie(ctx context.Context, in *AjouterGarantieEntree) (*ContratSortie, error) {
	g, err := garantie(in.Body)
	if err != nil {
		return nil, h.probleme(ctx, err, "body")
	}
	return h.modifier(ctx, in.NumeroEntree, in.Condition, app.AjouterGarantie(g))
}

func (h handlers) retirerGarantie(ctx context.Context, in *RetirerGarantieEntree) (*ContratSortie, error) {
	return h.modifier(ctx, in.NumeroEntree, in.Condition, app.RetirerGarantie(contrat.Nature(in.Nature)))
}

func (h handlers) modifierPlafond(ctx context.Context, in *ModifierPlafondEntree) (*ContratSortie, error) {
	return h.modifier(ctx, in.NumeroEntree, in.Condition,
		app.ModifierPlafond(contrat.Nature(in.Nature), montant(in.Body.PlafondCentimes)))
}

func (h handlers) changerBien(ctx context.Context, in *ChangerBienEntree) (*ContratSortie, error) {
	return h.modifier(ctx, in.NumeroEntree, in.Condition,
		app.ChangerBien(contrat.Bien{Adresse: in.Body.Adresse, Valeur: montant(in.Body.ValeurCentimes)}))
}

func (h handlers) resilier(ctx context.Context, in *ResilierEntree) (*ContratSortie, error) {
	fin, err := jour("fin", in.Body.Fin)
	if err != nil {
		return nil, h.probleme(ctx, err, "body")
	}
	return h.modifier(ctx, in.NumeroEntree, in.Condition, app.Resilier(fin, in.Body.Motif))
}

// probleme traduit une erreur du domaine ou de l'application en réponse
// RFC 9457. location préfixe les champs invalides (« body », « query »).
//
//   - 422 : la demande est mal formée (champ par champ) ;
//   - 409 : elle est bien formée, mais une règle du contrat la refuse (type
//     urn:contrats:regle:<code>), ou le contrat existe déjà, ou une écriture
//     concurrente l'a devancée trois fois ;
//   - 412 : elle se fonde sur une version que le contrat a dépassée ;
//   - 404 : le contrat n'existe pas.
//
// Une erreur inattendue n'est jamais renvoyée telle quelle : elle peut
// contenir des détails internes. Elle est journalisée, et le client reçoit
// un message générique.
func (h handlers) probleme(ctx context.Context, err error, location string) error {
	var verr *contrat.ErreurValidation
	code, motif, refus := contrat.Refus(err)
	switch {
	case errors.As(err, &verr):
		details := make([]error, len(verr.Champs))
		for i, f := range verr.Champs {
			loc := f.Champ
			if location != "" {
				loc = location + "." + f.Champ
			}
			details[i] = &huma.ErrorDetail{Location: loc, Message: f.Message}
		}
		return huma.Error422UnprocessableEntity("demande invalide", details...)
	case errors.Is(err, app.ErrIntrouvable):
		return huma.Error404NotFound("contrat introuvable")
	case errors.Is(err, acces.ErrRefuse):
		var r acces.Refus
		motif := "geste refusé"
		if errors.As(err, &r) {
			motif = r.Motif
		}
		return huma.Error403Forbidden(motif)
	case refus:
		// Le type nomme la règle enfreinte : l'écran peut réagir au code
		// (proposer d'ajouter la garantie catastrophe naturelle), le détail
		// s'adresse à la personne.
		return &huma.ErrorModel{Type: TypeRegle + code, Title: "Règle du contrat",
			Status: http.StatusConflict, Detail: motif}
	case errors.Is(err, app.ErrDejaExistant):
		return huma.Error409Conflict("un contrat porte déjà ce numéro")
	case errors.Is(err, app.ErrVersionPerimee):
		return huma.Error412PreconditionFailed("le contrat a changé depuis votre lecture : relisez-le")
	case errors.Is(err, app.ErrConflit):
		return huma.Error409Conflict("contrat modifié en même temps, recommencez")
	default:
		h.log.ErrorContext(ctx, "requête en échec", "err", err)
		return huma.Error500InternalServerError("erreur interne")
	}
}
