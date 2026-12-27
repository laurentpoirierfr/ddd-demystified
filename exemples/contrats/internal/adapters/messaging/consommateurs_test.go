package messaging

// Les tests de contrat du producteur (chapitre V.10). Chaque consommateur
// des événements de Contrats dépose ses attentes dans son dépôt
// (<module>/api/attentes-contrats.json) : ce qu'il lit, champ par champ, et
// les versions qu'il comprend. Contrats encode un événement de chaque type,
// avec le vrai encodeur, et vérifie qu'aucune attente n'est trahie. Un
// changement qui casserait un consommateur casse ici, à la construction de
// Contrats, avant la production.

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"

	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/contrat"
	"github.com/laurentpoirierfr/ddd-demystified/exemples/contrats/internal/domain/valeur"
)

// attentes : la forme du fichier d'un consommateur.
type attentes struct {
	Consommateur string    `json:"consommateur"`
	Topic        string    `json:"topic"`
	Entetes      []string  `json:"entetes"`
	Inconnus     string    `json:"inconnus"`
	Evenements   []attendu `json:"evenements"`
}

type attendu struct {
	Nom      string   `json:"nom"`
	Versions []string `json:"versions"`
	Champs   []struct {
		Chemin     string `json:"chemin"`
		Sorte      string `json:"sorte"`
		Facultatif bool   `json:"facultatif"`
	} `json:"champs"`
}

// lesConsommateurs lit les attentes déposées à côté de Contrats. Dans un
// seul dépôt, le dossier des exemples tient lieu de courtier ; ailleurs, ce
// serait un Pact Broker ou un dépôt d'artefacts.
func lesConsommateurs(t *testing.T) []attentes {
	t.Helper()
	fichiers, err := filepath.Glob("../../../../*/api/attentes-contrats.json")
	if err != nil || len(fichiers) == 0 {
		t.Fatalf("aucune attente de consommateur trouvée (%v)", err)
	}
	var as []attentes
	for _, f := range fichiers {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var a attentes
		if err := json.Unmarshal(b, &a); err != nil {
			t.Fatalf("%s : %v", f, err)
		}
		as = append(as, a)
	}
	return as
}

// echantillons : un événement de chaque type que publie Contrats, celui de
// H-1042 et de Mme Martin.
func echantillons() []contrat.Evenement {
	le := time.Date(2026, 4, 5, 10, 0, 0, 0, time.UTC)
	jour := func(m time.Month, j int) time.Time { return time.Date(2026, m, j, 0, 0, 0, 0, time.UTC) }
	fixe := valeur.FranchiseFixe(valeur.Euros(300))
	cn, _ := valeur.FranchiseProportionnelle(10, valeur.Euros(380), valeur.Euros(1500))
	dde := contrat.Garantie{Nature: contrat.DegatDesEaux, Franchise: fixe, Plafond: valeur.Euros(2000)}
	gs := []contrat.Garantie{
		{Nature: contrat.Incendie, Franchise: fixe, Plafond: valeur.Euros(140000)}, dde,
		{Nature: contrat.CatastropheNaturelle, Franchise: cn, Plafond: valeur.Euros(140000)},
	}
	bien := contrat.Bien{Adresse: "12 rue des Lilas, Lyon", Valeur: valeur.Euros(180000)}
	return []contrat.Evenement{
		contrat.ContratSouscrit{Contrat: "H-1042", Assure: contrat.Assure{Nom: "Claire Martin", Courriel: "martin@example.com"},
			Bien: bien, Effet: jour(1, 1), Garanties: gs, Le: le},
		contrat.GarantieAjoutee{Contrat: "H-1042", Garantie: contrat.Garantie{Nature: contrat.Vol, Franchise: fixe,
			Plafond: valeur.Euros(8000), Vetuste: 20}, Le: le},
		contrat.GarantieRetiree{Contrat: "H-1042", Nature: contrat.Vol, Le: le},
		contrat.PlafondModifie{Contrat: "H-1042", Nature: contrat.DegatDesEaux, Ancien: valeur.Euros(2000), Nouveau: valeur.Euros(5000), Le: le},
		contrat.BienChange{Contrat: "H-1042", Ancien: bien, Nouveau: contrat.Bien{Adresse: "3 quai Perrache, Lyon", Valeur: valeur.Euros(210000)}, Le: le},
		contrat.ContratResilie{Contrat: "H-1042", Fin: jour(12, 31), Motif: "vente du bien", Le: le},
		contrat.ContratSuspendu{Contrat: "H-1042", Effet: jour(5, 1), Motif: "prime impayée", Le: le},
		contrat.ContratRemisEnVigueur{Contrat: "H-1042", Effet: jour(5, 20), Le: le},
		contrat.AvenantRetroactif{Contrat: "H-1042", Effet: jour(3, 1), Quoi: "plafond degat-des-eaux 5 000,00 €",
			Versions: []contrat.Version{{Du: jour(3, 1), Garanties: gs}}, Le: le},
	}
}

// typesPublies lit, dans le code du domaine, les types que déclarent les
// méthodes Type() des événements : un nouvel événement sans échantillon
// fait échouer le test.
func typesPublies(t *testing.T) []string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "../../domain/contrat/evenements.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var types []string
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Name.Name != "Type" || len(fn.Body.List) != 1 {
			continue
		}
		if r, ok := fn.Body.List[0].(*ast.ReturnStmt); ok && len(r.Results) == 1 {
			if lit, ok := r.Results[0].(*ast.BasicLit); ok {
				s, _ := strconv.Unquote(lit.Value)
				types = append(types, s)
			}
		}
	}
	return types
}

// valeurs rend les valeurs trouvées au bout d'un chemin (garanties[].nature
// en rend une par garantie).
func valeurs(v any, chemin string) []any {
	if chemin == "" {
		return []any{v}
	}
	tete, reste, _ := strings.Cut(chemin, ".")
	nom, tableau := strings.CutSuffix(tete, "[]")
	objet, ok := v.(map[string]any)
	if !ok {
		return nil
	}
	x, present := objet[nom]
	if !present {
		return nil
	}
	if !tableau {
		return valeurs(x, reste)
	}
	elements, _ := x.([]any)
	var res []any
	for _, e := range elements {
		res = append(res, valeurs(e, reste)...)
	}
	return res
}

func sorteDe(v any) string {
	switch v.(type) {
	case string:
		return "string"
	case float64:
		return "number"
	case bool:
		return "boolean"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	}
	return "null"
}

// verifier confronte un message aux attentes d'un consommateur. Elle rend
// une ligne de compte rendu, et les attentes trahies.
func verifier(a attentes, msg *message.Message) (string, []string) {
	typ := msg.Metadata.Get(HeaderType)
	reste := strings.TrimPrefix(typ, "contrat.")
	i := strings.LastIndex(reste, ".")
	nom, version := reste[:i], reste[i+1:]
	k := slices.IndexFunc(a.Evenements, func(e attendu) bool { return e.Nom == nom })
	if k < 0 {
		return fmt.Sprintf("%s : nom inconnu, %s", a.Consommateur, a.Inconnus), nil
	}
	e := a.Evenements[k]
	var trahies []string
	if !slices.Contains(e.Versions, version) {
		trahies = append(trahies, fmt.Sprintf("%s lit %s en %s seulement : un %s irait dans sa file de messages morts",
			a.Consommateur, nom, strings.Join(e.Versions, ", "), version))
	}
	for _, h := range a.Entetes {
		if msg.Metadata.Get(h) == "" {
			trahies = append(trahies, fmt.Sprintf("%s lit l'en-tête %s, absent du message", a.Consommateur, h))
		}
	}
	var donnees any
	if err := json.Unmarshal(msg.Payload, &donnees); err != nil {
		return "", []string{err.Error()}
	}
	facultatifs := 0
	for _, c := range e.Champs {
		if c.Facultatif {
			facultatifs++
		}
		vs := valeurs(donnees, c.Chemin)
		if len(vs) == 0 && !c.Facultatif {
			trahies = append(trahies, fmt.Sprintf("%s lit %s (%s), absent du message", a.Consommateur, c.Chemin, c.Sorte))
		}
		for _, v := range vs {
			if s := sorteDe(v); s != c.Sorte {
				trahies = append(trahies, fmt.Sprintf("%s lit %s comme %s, le message a %s", a.Consommateur, c.Chemin, c.Sorte, s))
				break
			}
		}
	}
	return fmt.Sprintf("%s : %d champs lus, %d facultatifs, tous conformes", a.Consommateur, len(e.Champs), facultatifs), trahies
}

// TestLesAttentesDesConsommateurs : chaque événement publié, confronté aux
// attentes de chaque consommateur.
func TestLesAttentesDesConsommateurs(t *testing.T) {
	consommateurs := lesConsommateurs(t)
	publies := typesPublies(t)
	vus := map[string]bool{}
	for i, e := range echantillons() {
		_, msg, err := Encode(e, fmt.Sprintf("echantillon-%d", i), time.Date(2026, 4, 5, 10, 0, 0, 0, time.UTC))
		if err != nil {
			t.Fatal(err)
		}
		typ := msg.Metadata.Get(HeaderType)
		vus[typ] = true
		for _, a := range consommateurs {
			ligne, trahies := verifier(a, msg)
			if len(trahies) == 0 {
				t.Logf("  %-30s %s", typ, ligne)
			}
			for _, x := range trahies {
				t.Errorf("%s : %s", typ, x)
			}
		}
	}
	for _, typ := range publies {
		if !vus[typ] {
			t.Errorf("%s : publié par Contrats, sans échantillon dans ce test", typ)
		}
	}
	// Un événement attendu que Contrats ne publie plus du tout : le
	// consommateur attend en vain, ce qui mérite d'être su.
	for _, a := range consommateurs {
		for _, e := range a.Evenements {
			if !slices.ContainsFunc(publies, func(p string) bool { return strings.HasPrefix(p, "contrat."+e.Nom+".") }) {
				t.Errorf("contrat.%s : attendu par %s, plus publié par Contrats", e.Nom, a.Consommateur)
			}
		}
	}
}

// TestEchantillons écrit les messages encodés dans le dossier ECHANTILLONS,
// pour qu'un consommateur les lise avec son propre décodeur (chapitre
// V.10.1). Sans la variable, il ne fait rien.
func TestEchantillons(t *testing.T) {
	dir := os.Getenv("ECHANTILLONS")
	if dir == "" {
		t.Skip("ECHANTILLONS non défini")
	}
	for i, e := range echantillons() {
		_, msg, err := Encode(e, fmt.Sprintf("echantillon-%d", i), time.Date(2026, 4, 5, 10, 0, 0, 0, time.UTC))
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(map[string]any{"entetes": msg.Metadata, "donnees": json.RawMessage(msg.Payload)})
		if err := os.WriteFile(filepath.Join(dir, msg.Metadata.Get(HeaderType)+".json"), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
