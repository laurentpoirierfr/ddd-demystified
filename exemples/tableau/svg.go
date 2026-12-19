package main

import (
	"fmt"
	"html"
	"io"
)

// Les couleurs de la légende d'Alberto Brandolini. Les post-it gardent leur
// couleur en thème sombre : ce sont des feuilles de papier.
type genre struct {
	cle, nom      string
	fond, texte   string
	l, h, lettres int
}

var genres = []genre{
	{"lecture", "lecture", "#9be3a4", "#11351a", 104, 46, 15},
	{"acteur", "acteur", "#fff38a", "#3d3500", 104, 34, 15},
	{"commande", "commande", "#7cc3f5", "#0b2d48", 104, 62, 15},
	{"agregat", "agrégat", "#fde68a", "#3f2d00", 104, 46, 15},
	{"systeme", "système externe", "#f7b2d0", "#4a0d27", 104, 46, 15},
	{"evenement", "événement", "#f9a64a", "#3b1d00", 104, 62, 15},
	{"politique", "politique", "#cfb3f0", "#2c1250", 104, 62, 15},
	{"point-chaud", "point chaud", "#e5487f", "#ffffff", 104, 62, 15},
}

func (c Colonne) valeur(cle string) string {
	switch cle {
	case "lecture":
		return c.Lecture
	case "acteur":
		return c.Acteur
	case "commande":
		return c.Commande
	case "agregat":
		return c.Agregat
	case "systeme":
		return c.Systeme
	case "evenement":
		return c.Evenement
	case "politique":
		return c.Politique
	case "point-chaud":
		return c.PointChaud
	}
	return ""
}

const (
	largeur  = 880
	marge    = 20
	pasLarge = 120 // largeur d'une colonne
	pasSerre = 105 // pour faire tenir huit colonnes sur une ligne
	ecart    = 8   // entre deux post-it d'une colonne
)

// SVG dessine le tableau : les colonnes vont à la ligne quand la largeur est
// atteinte ; seules les rangées utilisées quelque part sont dessinées.
func SVG(w io.Writer, t *Tableau) {
	legende := map[string]bool{}
	for _, g := range genres {
		for _, c := range t.Colonnes {
			if c.valeur(g.cle) != "" {
				legende[g.cle] = true
			}
		}
	}
	// Dans la vue d'ensemble, un système externe est une source, comme un
	// acteur : il prend la rangée des acteurs.
	if t.Niveau == "vue-ensemble" {
		cols := make([]Colonne, len(t.Colonnes))
		for i, c := range t.Colonnes {
			if c.Acteur == "" && c.Systeme != "" {
				c.Acteur, c.Systeme = c.Systeme, ""
				c.acteurEstSysteme = true
			}
			cols[i] = c
		}
		t = &Tableau{Titre: t.Titre, Niveau: t.Niveau, Colonnes: cols}
	} else {
		// Aux niveaux suivants, un système externe traite une commande, comme
		// un agrégat : il prend la rangée des agrégats.
		cols := make([]Colonne, len(t.Colonnes))
		for i, c := range t.Colonnes {
			if c.Agregat == "" && c.Systeme != "" {
				c.Agregat, c.Systeme = c.Systeme, ""
				c.agregatEstSysteme = true
			}
			cols[i] = c
		}
		t = &Tableau{Titre: t.Titre, Niveau: t.Niveau, Colonnes: cols}
	}
	var rangs []genre
	for _, g := range genres {
		for _, c := range t.Colonnes {
			if c.valeur(g.cle) != "" {
				rangs = append(rangs, g)
				break
			}
		}
	}
	hRangee := 26 // bandeau de phase
	for _, g := range rangs {
		hRangee += g.h + ecart
	}
	hRangee += 22
	pas, reduit := pasLarge, 0
	if n := len(t.Colonnes); n > (largeur-2*marge)/pasLarge && n*pasSerre <= largeur-2*marge {
		pas, reduit = pasSerre, pasLarge-pasSerre
	}
	parLigne := (largeur - 2*marge) / pas
	nLignes := (len(t.Colonnes) + parLigne - 1) / parLigne
	hLegende := 56
	hauteur := 40 + nLignes*hRangee + hLegende

	p := func(format string, a ...any) { fmt.Fprintf(w, format+"\n", a...) }
	p(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" role="img" aria-labelledby="t">`,
		largeur, hauteur, largeur, hauteur)
	p(`<title id="t">Tableau d'Event Storming : %s</title>`, html.EscapeString(t.Titre))
	p(`<style>
.titre{font:600 14px system-ui,sans-serif;fill:#1f2937}.phase{font:600 12px system-ui,sans-serif;fill:#0369a1}
.leg{font:12px system-ui,sans-serif;fill:#4b5563}.pivot{stroke:#0369a1;stroke-width:3}
.temps{stroke:#9ca3af;stroke-width:1;stroke-dasharray:4 4}
.pi{font:11.5px system-ui,sans-serif}
@media (prefers-color-scheme: dark){.titre{fill:#e5e7eb}.phase{fill:#7dd3fc}.leg{fill:#9ca3af}.pivot{stroke:#7dd3fc}}
</style>`)
	p(`<text class="titre" x="%d" y="26">%s</text>`, marge, html.EscapeString(t.Titre))
	for i, c := range t.Colonnes {
		ligne, col := i/parLigne, i%parLigne
		x0 := marge + col*pas
		y0 := 40 + ligne*hRangee
		if c.Phase != "" {
			p(`<line class="pivot" x1="%d" y1="%d" x2="%d" y2="%d"/>`, x0-4, y0+4, x0-4, y0+hRangee-24)
			p(`<text class="phase" x="%d" y="%d">%s</text>`, x0+2, y0+16, html.EscapeString(c.Phase))
		}
		y := y0 + 26
		for _, g := range rangs {
			if v := c.valeur(g.cle); v != "" {
				d := g
				if (g.cle == "acteur" && c.acteurEstSysteme) || (g.cle == "agregat" && c.agregatEstSysteme) {
					d = systeme()
					d.h = g.h
				}
				d.l -= reduit
				d.lettres -= reduit / 7
				postit(w, d, x0+4, y, v)
			}
			y += g.h + ecart
		}
	}
	for l := 0; l < nLignes; l++ {
		y := 40 + l*hRangee + hRangee - 14
		p(`<line class="temps" x1="%d" y1="%d" x2="%d" y2="%d"/>`, marge, y, largeur-marge, y)
	}
	// Légende : seulement les genres présents.
	x, y := marge, hauteur-hLegende+6
	for _, g := range genres {
		if !legende[g.cle] {
			continue
		}
		p(`<rect x="%d" y="%d" width="14" height="14" rx="2" fill="%s"/>`, x, y, g.fond)
		p(`<text class="leg" x="%d" y="%d">%s</text>`, x+20, y+12, g.nom)
		x += 36 + 15*len([]rune(g.nom))/2
	}
	p(`<text class="leg" x="%d" y="%d">barre bleue : événement pivot, début d'une phase ; le temps va de gauche à droite</text>`, marge, y+32)
	p(`</svg>`)
}

func systeme() genre {
	for _, g := range genres {
		if g.cle == "systeme" {
			return g
		}
	}
	panic("genre systeme absent")
}

func postit(w io.Writer, g genre, x, y int, texte string) {
	ls := lignes(texte, g.lettres)
	fmt.Fprintf(w, `<rect x="%d" y="%d" width="%d" height="%d" rx="2" fill="%s"/>`+"\n", x, y, g.l, g.h, g.fond)
	h := 14
	top := y + g.h/2 - (len(ls)*h)/2 + 11
	for i, l := range ls {
		fmt.Fprintf(w, `<text class="pi" x="%d" y="%d" text-anchor="middle" fill="%s">%s</text>`+"\n",
			x+g.l/2, top+i*h, g.texte, html.EscapeString(l))
	}
}
