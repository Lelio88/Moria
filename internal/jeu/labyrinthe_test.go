package jeu

import (
	"testing"

	"github.com/Lelio88/moria/internal/hasard"
)

func TestMurTire_correspondance_avec_les_salles(t *testing.T) {
	tests := []struct {
		name string
		r    int
		mur  Position
		a, b int
	}{
		{name: "premier_mur_horizontal", r: 1, mur: Position{3, 2}, a: 1, b: 40},
		{name: "dernier_mur_horizontal", r: 390, mur: Position{21, 78}, a: 390, b: 429},
		{name: "premier_mur_vertical", r: 391, mur: Position{2, 3}, a: 1, b: 2},
		{name: "dernier_mur_vertical", r: 808, mur: Position{22, 77}, a: 428, b: 429},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mur, a, b := murTire(tt.r)
			if mur != tt.mur || a != tt.a || b != tt.b {
				t.Errorf("murTire(%d) = %v %d %d, want %v %d %d", tt.r, mur, a, b, tt.mur, tt.a, tt.b)
			}
		})
	}
}

func TestGabarit_cadre_et_grille(t *testing.T) {
	var c Carte
	c.gabarit()
	tests := []struct {
		name string
		p    Position
		want Case
	}{
		{name: "coin_haut_gauche", p: Position{1, 1}, want: CoinHautGauche},
		{name: "coin_bas_droit", p: Position{23, 79}, want: CoinBasDroit},
		{name: "segment_haut", p: Position{1, 2}, want: MurHorizontal},
		{name: "pilier_haut", p: Position{1, 3}, want: PilierHaut},
		{name: "pilier_gauche", p: Position{3, 1}, want: PilierGauche},
		{name: "salle", p: Position{2, 2}, want: Sol},
		{name: "mur_horizontal_interne", p: Position{3, 2}, want: MurHorizontal},
		{name: "mur_vertical_interne", p: Position{2, 3}, want: MurVertical},
		{name: "pilier_interne", p: Position{3, 3}, want: Pilier},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := c.A(tt.p); got != tt.want {
				t.Errorf("A(%v) = %c, want %c", tt.p, got.Glyphe(), tt.want.Glyphe())
			}
		})
	}
}

func TestCreuserLabyrinthe_ouvre_460_murs_internes(t *testing.T) {
	var c Carte
	c.gabarit()
	creuserLabyrinthe(&c, hasard.Nouveau(1))
	ouverts := 0
	for r := 1; r <= nbMursTirables; r++ {
		if mur, _, _ := murTire(r); c.A(mur) == Sol {
			ouverts++
		}
	}
	if ouverts != ouverturesTotales {
		t.Fatalf("%d murs ouverts, want %d", ouverts, ouverturesTotales)
	}
}

func TestGenererNiveau_deterministe(t *testing.T) {
	a := GenererNiveau(hasard.Nouveau(2026), 3)
	b := GenererNiveau(hasard.Nouveau(2026), 3)
	if a.Carte != b.Carte || a.Montee != b.Montee || a.Descente != b.Descente {
		t.Fatal("deux générations à la même graine diffèrent")
	}
}

func TestGenererNiveau_decor_selon_le_niveau(t *testing.T) {
	for graine := uint32(1); graine <= 50; graine++ {
		for numero := 1; numero <= NiveauMax; numero++ {
			n := GenererNiveau(hasard.Nouveau(graine), numero)
			verifierDecor(t, n, graine)
		}
	}
}

func verifierDecor(t *testing.T, n *Niveau, graine uint32) {
	t.Helper()
	compte := compterTerrains(&n.Carte)
	if n.Carte.A(n.Montee) != Escalier || !EstSalle(n.Montee) {
		t.Fatalf("graine %d niveau %d : montée %v absente", graine, n.Numero, n.Montee)
	}
	if n.AUneDescente() != (n.Carte.A(n.Descente) == Escalier) {
		t.Fatalf("graine %d niveau %d : descente incohérente", graine, n.Numero)
	}
	if (compte[Magasin] == 1) != (n.Numero == 1) {
		t.Fatalf("graine %d niveau %d : %d magasins", graine, n.Numero, compte[Magasin])
	}
	if n.Numero == NiveauMax && compte[TrappeCachee] != 0 {
		t.Fatalf("graine %d : trappe au niveau 15", graine)
	}
	piegesAttendus := n.Numero == 10 || n.Numero == NiveauMax
	if (compte[PiegeCache] > 0) != piegesAttendus {
		t.Fatalf("graine %d niveau %d : %d pièges", graine, n.Numero, compte[PiegeCache])
	}
}

func compterTerrains(c *Carte) map[Case]int {
	compte := map[Case]int{}
	for y := 1; y <= Hauteur; y++ {
		for x := 1; x <= Largeur; x++ {
			compte[c[y][x]]++
		}
	}
	return compte
}

// TestNiveaux_toujours_faisables est le test de propriété de la doctrine : sur des milliers
// de graines et pour les 15 niveaux, tout ce qui n'est pas mur ni coin est joignable depuis
// l'escalier de montée (regles/01 §5).
func TestNiveaux_toujours_faisables(t *testing.T) {
	graines := uint32(10000)
	if sousRace || testing.Short() {
		graines = 100
	}
	for graine := uint32(1); graine <= graines; graine++ {
		g := hasard.Nouveau(graine)
		for numero := 1; numero <= NiveauMax; numero++ {
			n := GenererNiveau(g, numero)
			if isolee, ok := premiereCaseIsolee(n); !ok {
				t.Fatalf("graine %d niveau %d : case %v injoignable depuis %v", graine, numero, isolee, n.Montee)
			}
		}
	}
}

func premiereCaseIsolee(n *Niveau) (Position, bool) {
	atteint := joignables(&n.Carte, n.Montee)
	for y := 1; y <= Hauteur; y++ {
		for x := 1; x <= Largeur; x++ {
			p := Position{y, x}
			c := n.Carte.A(p)
			if !c.EstMur() && !c.EstCoin() && !atteint[p.Y][p.X] {
				return p, false
			}
		}
	}
	return Position{}, true
}

func joignables(c *Carte, depart Position) *[Hauteur + 1][Largeur + 1]bool {
	var vu [Hauteur + 1][Largeur + 1]bool
	vu[depart.Y][depart.X] = true
	file := []Position{depart}
	for len(file) > 0 {
		p := file[0]
		file = file[1:]
		for _, d := range []Position{{1, 0}, {0, -1}, {0, 1}, {-1, 0}} {
			q := Position{p.Y + d.Y, p.X + d.X}
			if c.A(q).EstMur() || c.A(q).EstCoin() || vu[q.Y][q.X] {
				continue
			}
			vu[q.Y][q.X] = true
			file = append(file, q)
		}
	}
	return &vu
}

// TestEscaliers_couvrent_toutes_les_salles vérifie la correction de regles/01 B8 : l'original
// ne tirait jamais d'escalier en ligne 22 ni en colonne 78.
func TestEscaliers_couvrent_toutes_les_salles(t *testing.T) {
	lignes, colonnes := map[int]bool{}, map[int]bool{}
	for graine := uint32(1); graine <= 500; graine++ {
		n := GenererNiveau(hasard.Nouveau(graine), 1)
		for _, p := range []Position{n.Montee, n.Descente} {
			if !EstSalle(p) {
				t.Fatalf("graine %d : escalier hors salle en %v", graine, p)
			}
			lignes[p.Y], colonnes[p.X] = true, true
		}
	}
	if len(lignes) != lignesDeSalles || len(colonnes) != sallesParLigne {
		t.Fatalf("lignes atteintes %d/%d, colonnes %d/%d", len(lignes), lignesDeSalles, len(colonnes), sallesParLigne)
	}
}
