package fenetre

import (
	"math"
	"testing"

	"github.com/Lelio88/moria/internal/ecrans"
)

func TestNordMini_selon_le_regard(t *testing.T) {
	tests := []struct {
		name   string
		regard ecrans.Point
		nx, ny float64
	}{
		{name: "nord_en_haut", regard: ecrans.Point{Y: -1}, nx: 0, ny: -1},
		{name: "vers_l_est_nord_a_gauche", regard: ecrans.Point{X: 1}, nx: -1, ny: 0},
		{name: "vers_l_ouest_nord_a_droite", regard: ecrans.Point{X: -1}, nx: 1, ny: 0},
		{name: "vers_le_sud_nord_en_bas", regard: ecrans.Point{Y: 1}, nx: 0, ny: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nx, ny := nordMini(tt.regard)
			if math.Abs(nx-tt.nx) > 1e-9 || math.Abs(ny-tt.ny) > 1e-9 {
				t.Errorf("nord (%.2f, %.2f), attendu (%.0f, %.0f)", nx, ny, tt.nx, tt.ny)
			}
		})
	}
}

func TestMiniCarte_centree_sur_le_heros(t *testing.T) {
	v := ecranCarte(
		"#####",
		"#.o?#",
		"#.@e#",
		"#####",
	)
	v.panneau.Eclairees[premiereLigneCarte][1] = true
	sc := scenePour(v)
	ordres := ordresMiniCarte(v, &sc)
	centre := rayonMini * coteMini // coin haut gauche de la case du héros
	trouve := func(x, y int, t teinte) bool {
		for _, o := range ordres {
			if o.genre == ordreRect && o.x == x && o.y == y && o.teinte == t && o.l == coteMini {
				return true
			}
		}
		return false
	}
	if !trouve(centre, centre+coteMini, teinteCarteMur) {
		t.Error("le mur sous le héros est une case de mur, juste en dessous du centre")
	}
	if !trouve(centre-2*coteMini, centre, teinteCarteMur) {
		t.Error("le mur deux cases à gauche")
	}
	var monstre, objet, escalier bool
	for _, o := range ordres {
		switch {
		case o.teinte == teinteRougeVif && o.x == centre+4 && o.y == centre-coteMini+4:
			monstre = true
		case o.teinte == teinteJaune && o.x == centre+coteMini+7:
			objet = true
		case o.genre == ordreTuile && o.image == "terrain-escalier.png" && o.x == centre+coteMini:
			escalier = true
		}
	}
	if !monstre || !objet || !escalier {
		t.Errorf("marques : monstre %v, objet %v, escalier %v", monstre, objet, escalier)
	}
	for _, o := range ordres {
		if o.x < 0 || o.y < 0 || o.x+o.l > tailleMini || o.y+o.h > tailleMini {
			t.Fatalf("ordre hors de la mini-carte : %+v", o)
		}
	}
}

func TestHUD_messages_jauge_et_etat(t *testing.T) {
	v := ecranCarte("###", "#@#", "###")
	v.panneau.Journal = []string{"ancien", "moins ancien", "Vous voyez un rat."}
	v.panneau.PV, v.panneau.PVMax = 6, 12
	for i, c := range "Niv  1 Or 0" {
		v.cases[ecrans.Lignes-1][i].Car = c
	}
	ordres := ordresHUD(v)
	var dernier, ancien, etat bool
	var plein, total int
	for _, o := range ordres {
		switch {
		case o.genre == ordreTexte && o.texte == "Vous voyez un rat." && o.teinte == teinteBlanc && o.y == margeHUD:
			dernier = true
		case o.genre == ordreTexte && o.texte == "ancien" && o.voile > 0:
			ancien = true
		case o.genre == ordreTexte && o.texte == "Niv  1 Or 0":
			etat = true
		case o.teinte == teintePV:
			plein = o.l
		case o.teinte == teintePVFond:
			total = o.l
		}
	}
	if !dernier || !ancien || !etat {
		t.Errorf("messages %v, anciens estompés %v, barre d'état %v", dernier, ancien, etat)
	}
	if total != largeurJaugePV || plein != largeurJaugePV/2 {
		t.Errorf("jauge %d sur %d, attendu la moitié", plein, total)
	}
	for _, o := range ordres {
		if o.x < 0 || o.y < 0 || o.x+o.l > largeurCanevas || o.y+o.h > hauteurCanevas {
			t.Fatalf("ordre hors du canevas : %+v", o)
		}
	}
}

func TestHUD_bulle_du_tutoriel(t *testing.T) {
	v := ecranCarte("###", "#@#", "###")
	v.panneau.Tutoriel = &ecrans.Tutoriel{Titre: "Tutoriel 1/5", Aide: "Tab : passer",
		Texte: "Bienvenue dans la Moria ! Avancez avec Z ou ↑, reculez avec S ou ↓, faites un pas de côté avec Q et D."}
	var titre, aide int
	for _, o := range ordresHUD(v) {
		if o.texte == "Tutoriel 1/5" {
			titre++
		}
		if o.texte == "Tab : passer" {
			aide++
		}
		if o.x < 0 || o.x+o.l > largeurCanevas {
			t.Fatalf("ordre hors du canevas : %+v", o)
		}
	}
	if titre != 1 || aide != 1 {
		t.Error("la bulle montre son titre et son aide")
	}
}
