package ecrans

import (
	"testing"

	"github.com/Lelio88/moria/internal/hasard"
	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
)

func TestEcran_tuile_effacee_par_le_texte(t *testing.T) {
	tests := []struct {
		name    string
		ensuite func(e *Ecran)
	}{
		{name: "ecrire_par_dessus", ensuite: func(e *Ecran) { e.GotoXY(5, 3); e.Ecrire("x") }},
		{name: "effacer_la_fin_de_ligne", ensuite: func(e *Ecran) { e.GotoXY(1, 3); e.ClrEol() }},
		{name: "effacer_l_ecran", ensuite: func(e *Ecran) { e.ClrScr() }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := NouvelEcran()
			e.GotoXY(5, 3)
			e.EcrireTuile('D', Tuile{Genre: TuileMonstre, Code: 30})
			if got := e.Case(5, 3); got.Car != 'D' || got.Tuile != (Tuile{Genre: TuileMonstre, Code: 30}) {
				t.Fatalf("EcrireTuile : case = %+v", got)
			}
			if x, _ := e.Curseur(); x != 6 {
				t.Fatalf("EcrireTuile doit avancer le curseur comme Ecrire : x = %d", x)
			}
			tt.ensuite(e)
			if got := e.Case(5, 3).Tuile; got != (Tuile{}) {
				t.Errorf("la tuile doit disparaître : %+v", got)
			}
		})
	}
}

// partieDessinee monte une partie de graine fixe et dessine sa carte.
func partieDessinee(t *testing.T) (*vuePartie, *Ecran) {
	t.Helper()
	cat, err := langue.Charger("fr")
	if err != nil {
		t.Fatal(err)
	}
	a := NouvelleApplication(&consoleDeTest{}, cat, t.TempDir()+"/scores.json", func() uint32 { return 42 })
	p := jeu.NouvellePartie(hasard.Nouveau(42), jeu.Creation{Nom: "Aragorn", Standard: true})
	v := &vuePartie{a: a, p: p, de: hasard.Nouveau(7)}
	return v, a.e
}

// caseEcran : coordonnées écran d'une case de la carte (la carte commence en ligne 2).
func caseEcran(e *Ecran, q jeu.Position) Cellule { return e.Case(q.X, q.Y+1) }

func TestCarte_tuiles_suivent_ce_que_voit_le_joueur(t *testing.T) {
	v, e := partieDessinee(t)
	p := v.p
	j := p.Joueur.Position
	// Le Loup (13) et Carcharoth (29) ont tous deux le symbole « L » : seule la tuile les
	// distingue. Carcharoth paraît sous l'apparence d'un Rat (20), comme une illusion.
	loup := &jeu.Monstre{Espece: 13, Apparence: 13, Symbole: 'L', SymboleVu: 'L'}
	carcharoth := &jeu.Monstre{Espece: 29, Apparence: 20, Symbole: 'L', SymboleVu: 'R'}
	voisines := voisinesVisibles(p, j)
	if len(voisines) < 2 {
		t.Fatalf("graine 42 : il faut deux cases visibles autour du joueur, %d trouvées", len(voisines))
	}
	loup.Position, carcharoth.Position = voisines[0], voisines[1]
	p.Etage().Monstres = append(p.Etage().Monstres, loup, carcharoth)
	v.dessinerCarte()

	tests := []struct {
		name string
		q    jeu.Position
		car  rune
		want Tuile
	}{
		{name: "joueur", q: j, car: '☻', want: Tuile{Genre: TuileJoueur, Code: JoueurNormal}},
		{name: "loup", q: loup.Position, car: 'L', want: Tuile{Genre: TuileMonstre, Code: 13}},
		{name: "apparence_et_non_espece", q: carcharoth.Position, car: 'R', want: Tuile{Genre: TuileMonstre, Code: 20}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := caseEcran(e, tt.q)
			if got.Car != tt.car || got.Tuile != tt.want {
				t.Errorf("case %v = %q %+v, attendu %q %+v", tt.q, got.Car, got.Tuile, tt.car, tt.want)
			}
		})
	}
}

func TestCarte_chaque_case_a_la_tuile_de_son_caractere(t *testing.T) {
	v, e := partieDessinee(t)
	p := v.p
	v.redessiner()
	for y := 1; y <= jeu.Hauteur; y++ {
		for x := 1; x <= jeu.Largeur; x++ {
			q := jeu.Position{Y: y, X: x}
			k := caseEcran(e, q)
			switch k.Tuile.Genre {
			case TuileAucune:
				if k.Car != ' ' {
					t.Fatalf("%v : %q sans tuile", q, k.Car)
				}
				if p.Etage().Vu(q) {
					t.Fatalf("%v : case vue sans tuile", q)
				}
			case TuileTerrain:
				if k.Tuile.Code < TerrainSol || k.Tuile.Code >= NbTerrains {
					t.Fatalf("%v : terrain inconnu %d", q, k.Tuile.Code)
				}
				if (k.Car == ' ') != (k.Tuile.Code == TerrainSol) {
					t.Fatalf("%v : %q montré en terrain %d", q, k.Car, k.Tuile.Code)
				}
			case TuileObjet:
				if want := glyphesHallucines[k.Tuile.Code]; k.Car != want {
					t.Fatalf("%v : objet de catégorie %d montré %q, attendu %q", q, k.Tuile.Code, k.Car, want)
				}
			case TuileMonstre:
				if want := jeu.FicheEspece(k.Tuile.Code).Symbole; k.Car != want {
					t.Fatalf("%v : espèce %d montrée %q, symbole %q", q, k.Tuile.Code, k.Car, want)
				}
			}
		}
	}
	for x := 1; x <= Colonnes; x++ {
		if got := e.Case(x, 1).Tuile; got != (Tuile{}) {
			t.Fatalf("ligne de messages, colonne %d : tuile %+v", x, got)
		}
		if got := e.Case(x, Lignes).Tuile; got != (Tuile{}) {
			t.Fatalf("barre d'état, colonne %d : tuile %+v", x, got)
		}
	}
}

func TestGlyphes_hallucines_dans_l_ordre_des_categories(t *testing.T) {
	for c := jeu.CatOr; c <= jeu.CatAmulette; c++ {
		o := &jeu.Objet{Categorie: c}
		if glyphesHallucines[c] != o.Glyphe() {
			t.Errorf("catégorie %d : %q, l'original montre %q", c, glyphesHallucines[c], o.Glyphe())
		}
	}
}

// voisinesVisibles : cases autour de q, visibles et sans monstre ni objet.
func voisinesVisibles(p *jeu.Partie, q jeu.Position) []jeu.Position {
	var out []jeu.Position
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			r := jeu.Position{Y: q.Y + dy, X: q.X + dx}
			if r == q || !p.Visible(r) || p.ObjetEn(r) != nil || p.MonstreVisible(r) != nil {
				continue
			}
			out = append(out, r)
		}
	}
	return out
}

func TestTerrain_cache_montre_du_sol(t *testing.T) {
	tests := []struct {
		name string
		c    jeu.Case
		want int
	}{
		{name: "sol", c: jeu.Sol, want: TerrainSol},
		{name: "trappe_cachee", c: jeu.TrappeCachee, want: TerrainSol},
		{name: "piege_cache", c: jeu.PiegeCache, want: TerrainSol},
		{name: "trappe_decouverte", c: jeu.Trappe, want: TerrainTrappe},
		{name: "piege_decouvert", c: jeu.Piege, want: TerrainPiege},
		{name: "mur", c: jeu.MurVertical, want: TerrainMur},
		{name: "pilier_de_bordure", c: jeu.PilierHaut, want: TerrainMur},
		{name: "coin", c: jeu.CoinBasDroit, want: TerrainMur},
		{name: "escalier", c: jeu.Escalier, want: TerrainEscalier},
		{name: "eau", c: jeu.Eau, want: TerrainEau},
		{name: "magasin", c: jeu.Magasin, want: TerrainMagasin},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tuileTerrain(tt.c); got != (Tuile{Genre: TuileTerrain, Code: tt.want}) {
				t.Errorf("tuileTerrain(%d) = %+v, attendu le terrain %d", tt.c, got, tt.want)
			}
		})
	}
}
