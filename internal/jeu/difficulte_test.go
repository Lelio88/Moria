package jeu

import (
	"reflect"
	"testing"

	"github.com/Lelio88/moria/internal/hasard"
)

func TestDifficulte_bornee(t *testing.T) {
	tests := []struct {
		name string
		d    Difficulte
		want Difficulte
	}{
		{name: "zero_donne_origine", d: Difficulte{}, want: PreReglageOrigine},
		{name: "prereglage_inchange", d: PreReglageFacile, want: PreReglageFacile},
		{name: "trop_bas_et_trop_haut", d: Difficulte{Apparitions: 1, Degats: 999, Nourriture: -5, Regeneration: 300},
			want: Difficulte{Apparitions: DifficulteMin, Degats: DifficulteMax, Nourriture: DifficulteMin, Regeneration: 300}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.d.Bornee(); got != tt.want {
				t.Errorf("Bornee() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// À 100, chaque formule rend exactement la valeur d'origine : le préréglage Origine est le
// jeu d'origine.
func TestDifficulte_origine_est_l_identite(t *testing.T) {
	o := PreReglageOrigine
	for f := 0; f <= 100; f++ {
		if o.chanceApparition(f) != float64(f)/100 {
			t.Fatalf("chance d'apparition %d %% : %v", f, o.chanceApparition(f))
		}
	}
	for n := -5; n <= 3000; n++ {
		if o.degats(n) != n || o.apport(n) != n || o.attenteRegen(n) != n {
			t.Fatalf("formule non neutre pour %d", n)
		}
	}
}

func TestDifficulte_formules(t *testing.T) {
	tests := []struct {
		name                      string
		d                         Difficulte
		degats, apport, attente   int
		wantDeg, wantApp, wantAtt int
		chance                    int
		wantChance                float64
	}{
		{name: "facile", d: PreReglageFacile, degats: 8, apport: 800, attente: 7,
			wantDeg: 6, wantApp: 1200, wantAtt: 3, chance: 10, wantChance: 0.05},
		{name: "difficile", d: PreReglageDifficile, degats: 8, apport: 800, attente: 7,
			wantDeg: 10, wantApp: 600, wantAtt: 15, chance: 10, wantChance: 0.15},
		{name: "regeneration_sans_attente_ralentie", d: PreReglageDifficile, degats: 0, apport: 0, attente: 0,
			wantDeg: 0, wantApp: 0, wantAtt: 1, chance: 0, wantChance: 0},
		{name: "coup_minimal_garde_1_pv", d: Difficulte{Degats: 25}.Bornee(), degats: 1, apport: 0, attente: 0,
			wantDeg: 1, wantApp: 0, wantAtt: 0, chance: 0, wantChance: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.d.degats(tt.degats); got != tt.wantDeg {
				t.Errorf("degats(%d) = %d, want %d", tt.degats, got, tt.wantDeg)
			}
			if got := tt.d.apport(tt.apport); got != tt.wantApp {
				t.Errorf("apport(%d) = %d, want %d", tt.apport, got, tt.wantApp)
			}
			if got := tt.d.attenteRegen(tt.attente); got != tt.wantAtt {
				t.Errorf("attenteRegen(%d) = %d, want %d", tt.attente, got, tt.wantAtt)
			}
			if got := tt.d.chanceApparition(tt.chance); got != tt.wantChance {
				t.Errorf("chanceApparition(%d) = %v, want %v", tt.chance, got, tt.wantChance)
			}
		})
	}
}

// La difficulté choisie à la création parvient à la partie.
func TestNouvellePartie_difficulte(t *testing.T) {
	p := NouvellePartie(hasard.Nouveau(1), Creation{Nom: "Essai", Standard: true, Difficulte: PreReglageFacile})
	if p.diff != PreReglageFacile {
		t.Fatalf("difficulté %+v", p.diff)
	}
	if q := nouvelle(t, 1); q.diff != PreReglageOrigine {
		t.Fatalf("difficulté par défaut %+v", q.diff)
	}
}

func TestAttaqueDuMonstre_degats_selon_la_difficulte(t *testing.T) {
	tests := []struct {
		name   string
		degats int
		wantPV int
	}{
		{name: "origine", degats: 100, wantPV: 12 - 8},
		{name: "moitie", degats: 50, wantPV: 12 - 4},
		{name: "double", degats: 200, wantPV: 12 - 16},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := nouvelle(t, 3)
			p.diff = Difficulte{Degats: tt.degats}.Bornee()
			m, _ := monstreAdjacent(t, p, 20)
			m.Niveau, m.NbDes, m.Faces = 1000, 8, 1
			p.Joueur.PV = 12
			p.attaqueDuMonstre(m)
			if tt.wantPV > 0 && p.Joueur.PV != tt.wantPV {
				t.Fatalf("PV %d, want %d", p.Joueur.PV, tt.wantPV)
			}
			if tt.wantPV <= 0 {
				if _, fini := p.Terminee(); !fini {
					t.Fatal("le coup double devait tuer")
				}
			}
		})
	}
}

// Plus d'apparitions = plus de monstres au même moment de la même partie.
func TestApparitions_selon_la_difficulte(t *testing.T) {
	compter := func(a int) int {
		p := nouvelle(t, 11)
		p.diff = Difficulte{Apparitions: a}.Bornee()
		p.Etage().Monstres = nil
		total := 0
		for k := 0; k < 40; k++ {
			p.apparitions()
			total += len(p.Etage().Monstres)
			p.Etage().Monstres = nil
		}
		return total
	}
	peu, beaucoup := compter(DifficulteMin), compter(DifficulteMax)
	if peu >= beaucoup {
		t.Fatalf("apparitions : %d à 25 %%, %d à 300 %%", peu, beaucoup)
	}
}

// Le préréglage Origine explicite rejoue la partie par défaut à l'identique.
func TestDifficulte_origine_rejoue_la_meme_partie(t *testing.T) {
	jouer := func(c Creation) Joueur {
		de := hasard.Nouveau(99)
		p := NouvellePartie(hasard.Nouveau(42), c)
		for k := 0; k < 400; k++ {
			if _, fini := p.Terminee(); fini {
				break
			}
			cmd := Commande{Type: CmdDeplacer, Direction: Direction(de.Intn(4) + 1)}
			if p.Question() != AucuneQuestion {
				cmd = Commande{Type: CmdRepondre, Lettre: 'a'}
			}
			p.Appliquer(cmd)
			p.Ecritures()
		}
		return p.Joueur
	}
	a := jouer(Creation{Nom: "Essai", Standard: true})
	b := jouer(Creation{Nom: "Essai", Standard: true, Difficulte: PreReglageOrigine})
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("parties différentes :\n%+v\n%+v", a, b)
	}
}
