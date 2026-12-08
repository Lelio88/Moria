package terminal

import "testing"

func TestMarges(t *testing.T) {
	tests := []struct {
		name             string
		largeur, hauteur int
		wantX, wantY     int
	}{
		{name: "terminal_exactement_80x25", largeur: 80, hauteur: 25, wantX: 0, wantY: 0},
		{name: "terminal_plus_grand_centre", largeur: 160, hauteur: 41, wantX: 40, wantY: 8},
		{name: "marge_arrondie_vers_le_bas", largeur: 81, hauteur: 26, wantX: 0, wantY: 0},
		{name: "terminal_trop_petit_reste_en_haut_a_gauche", largeur: 60, hauteur: 20, wantX: 0, wantY: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			x, y := marges(tt.largeur, tt.hauteur)
			if x != tt.wantX || y != tt.wantY {
				t.Errorf("marges(%d, %d) = (%d, %d), attendu (%d, %d)", tt.largeur, tt.hauteur, x, y, tt.wantX, tt.wantY)
			}
		})
	}
}
