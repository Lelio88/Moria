package ecrans

import (
	"path/filepath"
	"testing"

	"github.com/Lelio88/moria/internal/hasard"
	"github.com/Lelio88/moria/internal/jeu"
	"github.com/Lelio88/moria/internal/langue"
)

// auMarchand : un guerrier nain du remaster, usure active, posé sur la case du marchand.
func auMarchand(t *testing.T, k []Touche) (*vuePartie, *consoleDeTest) {
	t.Helper()
	cat, err := langue.Charger("fr")
	if err != nil {
		t.Fatal(err)
	}
	c := &consoleDeTest{touches: k}
	a := NouvelleApplication(c, cat, filepath.Join(t.TempDir(), "scores.json"), func() uint32 { return 42 })
	p := jeu.NouvellePartie(hasard.Nouveau(42), jeu.Creation{Nom: "Gimli", Standard: true,
		Race: jeu.RaceNain, Classe: jeu.ClasseGuerrier, Usure: true})
	for y := 1; y <= jeu.Hauteur; y++ {
		for x := 1; x <= jeu.Largeur; x++ {
			if q := (jeu.Position{Y: y, X: x}); p.Etage().Carte.A(q) == jeu.Magasin {
				p.Joueur.Position = q
			}
		}
	}
	if !p.AuMagasin() {
		t.Fatal("pas de marchand au niveau 1")
	}
	return &vuePartie{a: a, p: p, de: hasard.Nouveau(7)}, c
}

func TestMagasin_reparer(t *testing.T) {
	v, c := auMarchand(t, []Touche{{Car: '3'}, {Speciale: Entree}, {Speciale: Echap}})
	epee := v.p.Equipement().Arme
	epee.Usure = 75 // la moitié d'une épée
	v.p.Joueur.Or = 1000
	v.magasin()
	if !c.vu("3   réparer") {
		t.Fatal("le marchand ne propose pas de réparer")
	}
	if !c.vu("[50 %]") {
		t.Fatal("la liste ne montre pas l'état de l'épée")
	}
	if epee.Usure != 0 || v.p.Joueur.Or >= 1000 {
		t.Fatalf("épée non réparée : usure %d, or %d", epee.Usure, v.p.Joueur.Or)
	}
}

func TestMagasin_sans_usure_pas_de_reparation(t *testing.T) {
	v, c := vueDeTest(t, []Touche{{Speciale: Echap}})
	v.magasin()
	if c.vu("réparer") {
		t.Fatal("sans usure, le marchand ne répare pas")
	}
}
