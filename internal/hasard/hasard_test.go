package hasard

import "testing"

func TestIntn_suit_la_congruence_turbo_pascal(t *testing.T) {
	// Graine 1 : 1*134775813+1 = 134775814 = 0x0808_8406 ; mot haut 0x0808 = 2056.
	g := Nouveau(1)
	if got, want := g.Intn(10000), 2056; got != want {
		t.Fatalf("Intn(10000) = %d, want %d", got, want)
	}
	if got, want := g.Graine(), uint32(134775814); got != want {
		t.Fatalf("graine = %d, want %d", got, want)
	}
}

func TestIntn_reste_dans_les_bornes(t *testing.T) {
	tests := []struct {
		name string
		n    int
	}{
		{name: "de_a_six_faces", n: 6},
		{name: "un_seul_choix", n: 1},
		{name: "grand_intervalle", n: 65535},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := Nouveau(12345)
			for i := 0; i < 10000; i++ {
				if v := g.Intn(tt.n); v < 0 || v >= tt.n {
					t.Fatalf("Intn(%d) = %d hors de [0,%d)", tt.n, v, tt.n)
				}
			}
		})
	}
}

func TestIntn_zero_renvoie_zero_et_avance(t *testing.T) {
	g := Nouveau(7)
	if v := g.Intn(0); v != 0 {
		t.Fatalf("Intn(0) = %d, want 0", v)
	}
	if g.Graine() == 7 {
		t.Fatal("la graine aurait dû avancer")
	}
}

func TestDeterminisme(t *testing.T) {
	a, b := Nouveau(99), Nouveau(99)
	for i := 0; i < 100; i++ {
		if a.Intn(1000) != b.Intn(1000) {
			t.Fatalf("divergence au tirage %d", i)
		}
	}
}

func TestEntre_bornes_incluses(t *testing.T) {
	g := Nouveau(3)
	vus := map[int]bool{}
	for i := 0; i < 1000; i++ {
		v := g.Entre(2, 4)
		if v < 2 || v > 4 {
			t.Fatalf("Entre(2,4) = %d", v)
		}
		vus[v] = true
	}
	if len(vus) != 3 {
		t.Fatalf("valeurs atteintes = %v, want 2,3,4", vus)
	}
	if v := g.Entre(5, 5); v != 5 {
		t.Fatalf("Entre(5,5) = %d", v)
	}
}

func TestReel_dans_zero_un(t *testing.T) {
	g := Nouveau(8)
	for i := 0; i < 1000; i++ {
		if r := g.Reel(); r < 0 || r >= 1 {
			t.Fatalf("Reel() = %v", r)
		}
	}
}
