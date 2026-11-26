package fenetre

import (
	"testing"

	"github.com/Lelio88/moria/internal/ecrans"
)

var (
	orc = ecrans.Tuile{Genre: ecrans.TuileMonstre, Code: 19}
	sol = ecrans.Tuile{Genre: ecrans.TuileTerrain, Code: ecrans.TerrainSol}
)

func pas(de, vers ecrans.Point) ecrans.Animation {
	return ecrans.Animation{Genre: ecrans.AnimPas, De: de, Vers: vers, Tuile: orc, Fond: sol}
}

func TestScene_glisse_de_la_case_de_depart_a_l_arrivee(t *testing.T) {
	s := scene{debut: 100, anims: []ecrans.Animation{pas(ecrans.Point{X: 3, Y: 5}, ecrans.Point{X: 4, Y: 5})}}
	debut := s.calques(100)
	if len(debut.sprites) != 1 || len(debut.masques) != 1 {
		t.Fatalf("calques au départ : %+v", debut)
	}
	if m := debut.masques[0]; m.x != 3*cote || m.y != 4*cote || m.image != "terrain-sol.png" {
		t.Errorf("le fond de l'arrivée masque l'orc déjà dessiné : %+v", m)
	}
	x0 := debut.sprites[0].x
	if x0 < 2*cote || x0 >= 3*cote {
		t.Errorf("sprite au départ en x = %d, attendu près de %d", x0, 2*cote)
	}
	fin := s.calques(100 + dureePas - 1)
	if fin.sprites[0].x != 3*cote {
		t.Errorf("sprite à la fin en x = %d, attendu %d", fin.sprites[0].x, 3*cote)
	}
	if c := s.calques(100 + dureePas); len(c.sprites)+len(c.masques) != 0 {
		t.Errorf("glissé fini : %+v", c)
	}
}

func TestScene_selon_le_reglage(t *testing.T) {
	coup := ecrans.Animation{Genre: ecrans.AnimTouche, Vers: ecrans.Point{X: 10, Y: 10}, Valeur: 4}
	tests := []struct {
		name     string
		niveau   ecrans.NiveauAnimations
		tremble  bool
		glisse   bool
		chiffres bool
	}{
		{name: "completes", niveau: ecrans.AnimationsCompletes, tremble: true, glisse: true, chiffres: true},
		{name: "reduites", niveau: ecrans.AnimationsReduites, glisse: true, chiffres: true},
		{name: "aucune", niveau: ecrans.AnimationsAucune, chiffres: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := scene{niveau: tt.niveau, anims: []ecrans.Animation{coup, pas(ecrans.Point{X: 1, Y: 2}, ecrans.Point{X: 2, Y: 2})}}
			c := s.calques(1)
			if tremble := c.decalage != (point{}) || c.rougeur > 0; tremble != tt.tremble {
				t.Errorf("tremblement %v, attendu %v", tremble, tt.tremble)
			}
			if glisse := len(c.sprites) > 0; glisse != tt.glisse {
				t.Errorf("glissé %v, attendu %v", glisse, tt.glisse)
			}
			var chiffre string
			for _, o := range c.effets {
				if o.genre == ordreTexte && o.teinte != teinteNoir {
					chiffre = o.texte
				}
			}
			if (chiffre == "-4") != tt.chiffres {
				t.Errorf("chiffre %q", chiffre)
			}
		})
	}
}

func TestScene_fin_et_projectile(t *testing.T) {
	loin := ecrans.Animation{Genre: ecrans.AnimProjectile, De: ecrans.Point{X: 1, Y: 2},
		Vers: ecrans.Point{X: 60, Y: 2}, Valeur: 7}
	s := scene{debut: 0, anims: []ecrans.Animation{loin}}
	if s.finie(dureeChiffre) {
		t.Error("un long projectile n'a pas fini de voler")
	}
	if !s.finie(59 * imagesParCase) {
		t.Error("le projectile est arrivé")
	}
	c := s.calques(10)
	if len(c.effets) != 1 || c.effets[0].image != "objet-7-arme.png" {
		t.Errorf("projectile : %+v", c.effets)
	}
	if !(scene{}).finie(dureeChiffre) {
		t.Error("une scène vide finit avec les chiffres")
	}
}

func TestScene_mort_et_niveau(t *testing.T) {
	mort := ecrans.Animation{Genre: ecrans.AnimMort, Vers: ecrans.Point{X: 5, Y: 5}, Tuile: orc}
	s := scene{anims: []ecrans.Animation{mort, {Genre: ecrans.AnimNiveau}}}
	debut, milieu := s.calques(0), s.calques(dureeMort/2)
	if debut.sprites[0].voile != 0 || milieu.sprites[0].voile <= 0 {
		t.Errorf("le mort pâlit : %v puis %v", debut.sprites[0].voile, milieu.sprites[0].voile)
	}
	if debut.noir != 1 || s.calques(dureeNiveau).noir != 0 {
		t.Errorf("fondu au noir : %v", debut.noir)
	}
}

func TestEclairer_souvenir_sombre_et_torche(t *testing.T) {
	pn := &ecrans.Panneau{Joueur: ecrans.Point{X: 10, Y: 10}}
	for x := 5; x <= 20; x++ {
		pn.Eclairees[9][x-1] = true // la ligne du joueur (écran 10)
	}
	l := eclairer(pn)
	y := 10 - premiereLigneCarte
	pres, loin, souvenir := l.ombre[y][9], l.ombre[y][19], l.ombre[y+1][9]
	if !(pres < loin && loin < souvenir) || souvenir != ombreSouvenir {
		t.Errorf("ombre : près %v, loin %v, souvenir %v", pres, loin, souvenir)
	}
	if l.lueur[y][9] <= l.lueur[y][13] || l.lueur[y+1][9] != 0 {
		t.Errorf("lueur : centre %v, à 4 cases %v, hors de vue %v", l.lueur[y][9], l.lueur[y][13], l.lueur[y+1][9])
	}
	if flamme(17, false) != 1 || flamme(17, true) == flamme(40, true) {
		t.Error("la flamme ne vacille qu'avec les animations complètes")
	}
}

func TestCathodique_compile(t *testing.T) {
	if _, err := compilerCathodique(); err != nil {
		t.Fatal(err)
	}
}

func TestDecaler(t *testing.T) {
	o := []ordre{{x: 1, y: 2}}
	if got := decaler(o, point{3, -1}); got[0].x != 4 || got[0].y != 1 || o[0].x != 1 {
		t.Errorf("decaler = %+v (original %+v)", got, o)
	}
}
