package fenetre

import (
	"math"
	"testing"

	"github.com/Lelio88/moria/internal/ecrans"
)

func TestDecors_charges(t *testing.T) {
	d, err := chargerDecors()
	if err != nil {
		t.Fatal(err)
	}
	for i, dec := range d {
		for nom, b := range map[string]*bande{"mur": dec.mur, "sol": dec.sol, "plafond": dec.plafond} {
			if b.n < 2 || len(b.pix) != b.n*tailleTexture*tailleTexture*4 {
				t.Errorf("décor %d %s : %d textures, %d octets", i+1, nom, b.n, len(b.pix))
			}
			for r := range b.rares {
				if r <= 0 || r >= b.n {
					t.Errorf("décor %d %s : variante rare %d hors de la bande", i+1, nom, r)
				}
			}
		}
	}
	if d[3].lumiere != lumiereRouge || d[0].lumiere != lumiereTorche {
		t.Error("le repaire de Morgoth luit en rouge, le reste à la torche")
	}
}

func TestNumeroDecor(t *testing.T) {
	tests := []struct{ niveau, want int }{{1, 0}, {5, 0}, {6, 1}, {10, 1}, {11, 2}, {14, 2}, {15, 3}}
	for _, tt := range tests {
		if got := numeroDecor(tt.niveau); got != tt.want {
			t.Errorf("numeroDecor(%d) = %d, attendu %d", tt.niveau, got, tt.want)
		}
	}
}

func TestChoisir_deterministe_et_varie(t *testing.T) {
	d, err := chargerDecors()
	if err != nil {
		t.Fatal(err)
	}
	sol, mur := d[0].sol, d[0].mur
	base, rares, rotations := 0, 0, map[int]bool{}
	const n = 60
	for x := range n {
		for y := range n {
			a := sol.choisir(x, y, surfaceSol, 3)
			if a != sol.choisir(x, y, surfaceSol, 3) {
				t.Fatal("le choix d'une case doit être toujours le même")
			}
			if a.texture == 0 {
				base++
			}
			if sol.rares[a.texture] {
				rares++
			}
			rotations[a.rotation] = true
			if m := mur.choisir(x, y, surfaceMur, 3); m.rotation != 0 {
				t.Fatal("un mur ne tourne pas")
			}
		}
	}
	if part := float64(base) / (n * n); part < 0.35 || part > 0.75 {
		t.Errorf("part de la base %.2f : la variation doit rester minoritaire", part)
	}
	if len(rotations) != 4 {
		t.Errorf("rotations du sol %v : les quatre quarts de tour", rotations)
	}
	if moy := float64(n*n-base) / float64(sol.n-1); float64(rares) > moy {
		t.Errorf("la variante rare sort %d fois, plus qu'une variante ordinaire (%.0f)", rares, moy)
	}
	if sol.choisir(5, 5, surfaceSol, 3) == sol.choisir(5, 5, surfaceSol, 4) &&
		sol.choisir(6, 5, surfaceSol, 3) == sol.choisir(6, 5, surfaceSol, 4) &&
		sol.choisir(7, 5, surfaceSol, 3) == sol.choisir(7, 5, surfaceSol, 4) {
		t.Error("deux niveaux ne devraient pas avoir le même dallage")
	}
}

// ecranCarte : un écran de partie dont la carte est décrite par des lignes (# mur, . sol,
// e escalier, o orc, ? objet, @ joueur, espace : jamais vu), en haut à gauche de la carte.
func ecranCarte(lignes ...string) *instantane {
	v := &instantane{panneau: &ecrans.Panneau{Vue3D: &ecrans.Vue3D{Regard: ecrans.Point{Y: -1}, Niveau: 1}}}
	sol := ecrans.Tuile{Genre: ecrans.TuileTerrain, Code: ecrans.TerrainSol}
	for y, l := range lignes {
		for x, c := range l {
			k := &v.cases[y+premiereLigneCarte-1][x]
			switch c {
			case '#':
				k.Tuile = ecrans.Tuile{Genre: ecrans.TuileTerrain, Code: ecrans.TerrainMur}
			case '.':
				k.Tuile = sol
			case 'e':
				k.Tuile = ecrans.Tuile{Genre: ecrans.TuileTerrain, Code: ecrans.TerrainEscalier}
			case 'o':
				k.Tuile = ecrans.Tuile{Genre: ecrans.TuileMonstre, Code: 19}
				v.panneau.Fonds[y+premiereLigneCarte-1][x] = sol
			case '?':
				k.Tuile = ecrans.Tuile{Genre: ecrans.TuileObjet, Code: 2}
			case '@':
				k.Tuile = ecrans.Tuile{Genre: ecrans.TuileJoueur}
				v.panneau.Fonds[y+premiereLigneCarte-1][x] = sol
				v.panneau.Joueur = ecrans.Point{X: x + 1, Y: y + premiereLigneCarte}
			}
		}
	}
	return v
}

func TestScenePour(t *testing.T) {
	v := ecranCarte(
		"#####",
		"#.o.#",
		"#e?.# ",
		"#.@.#",
		"#####",
	)
	s := scenePour(v)
	tests := []struct {
		name  string
		x, y  int
		genre genreCase3D
		decal string
	}{
		{name: "mur", x: 0, y: 0, genre: caseMur},
		{name: "sol", x: 1, y: 1, genre: caseSol},
		{name: "sous_l_orc", x: 2, y: 1, genre: caseSol},
		{name: "escalier_au_sol", x: 1, y: 2, genre: caseSol, decal: "terrain-escalier.png"},
		{name: "sous_l_objet_jamais_vu_le_sol", x: 2, y: 2, genre: caseSol},
		{name: "sous_le_joueur", x: 2, y: 3, genre: caseSol},
		{name: "jamais_vue", x: 5, y: 2, genre: caseNuit},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if s.cases[tt.y][tt.x] != tt.genre || s.decals[tt.y][tt.x] != tt.decal {
				t.Errorf("case (%d,%d) : %d %q", tt.x, tt.y, s.cases[tt.y][tt.x], s.decals[tt.y][tt.x])
			}
		})
	}
	if len(s.objets) != 2 || s.objets[0].image != "monstre-19-orc.png" || s.objets[1].taille >= s.objets[0].taille {
		t.Errorf("objets debout %+v : l'orc, puis un objet plus petit", s.objets)
	}
	cam := cameraPour(v.panneau)
	if cam.x != 2.5 || cam.y != 3.5 || math.Abs(cam.angle+math.Pi/2) > 1e-9 {
		t.Errorf("caméra %+v : centre de la case du joueur, regard vers le haut", cam)
	}
}

func rendeurDeTest(t *testing.T) *rendeur3D {
	t.Helper()
	r, err := nouveauRendeur3D()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func (r *rendeur3D) lum(x, y int) int {
	o := (y*largeur3D + x) * 4
	return int(r.pix[o]) + int(r.pix[o+1]) + int(r.pix[o+2])
}

func TestRendu_mur_en_face(t *testing.T) {
	v := ecranCarte(
		"#####",
		"#...#",
		"#...#",
		"#.@.#",
		"#####",
	)
	s := scenePour(v)
	r := rendeurDeTest(t)
	r.rendre(&s, cameraPour(v.panneau))
	// Le mur du haut est à 2,5 cases du centre de la case du joueur.
	if d := r.zbuf[largeur3D/2]; math.Abs(d-2.5) > 0.01 {
		t.Errorf("distance du mur en face : %.3f, attendu 2,5", d)
	}
	for _, p := range []struct {
		nom  string
		x, y int
	}{{"mur", largeur3D / 2, hauteur3D / 2}, {"sol", largeur3D / 2, hauteur3D - 2}, {"plafond", largeur3D / 2, 1}} {
		if r.lum(p.x, p.y) == 0 {
			t.Errorf("%s noir en (%d,%d)", p.nom, p.x, p.y)
		}
	}
}

func TestRendu_brume_hors_de_la_vue(t *testing.T) {
	inconnu := ecranCarte("   ", "   ", " @ ") // seul le joueur : tout le reste n'a jamais été vu
	connu := ecranCarte("...", "...", ".@.")
	rendu := func(v *instantane) *rendeur3D {
		s := scenePour(v)
		r := rendeurDeTest(t)
		r.rendre(&s, cameraPour(v.panneau))
		return r
	}
	ri, rc := rendu(inconnu), rendu(connu)
	// Le sol juste devant (une case et quart) : il se prolonge dans la brume, plus sombre.
	x, y := largeur3D/2, hauteur3D-2
	if li, lc := ri.lum(x, y), rc.lum(x, y); li == 0 || li >= lc {
		t.Errorf("sol devant, jamais vu : %d, connu : %d ; la brume l'assombrit sans le noyer", li, lc)
	}
	// Au loin, la brume a tout noyé : aucun vide découpé, aucune forme trahie.
	if l := ri.lum(x, hauteur3D/2+4); l > 6 {
		t.Errorf("au loin dans l'inconnu : %d, attendu presque noir", l)
	}
	if ri.zbuf[x] < portee3D {
		t.Error("une case jamais vue n'arrête pas le regard comme un mur")
	}
}

func TestRendu_monstre_visible(t *testing.T) {
	v := ecranCarte(
		"#####",
		"#.o.#",
		"#...#",
		"#.@.#",
		"#####",
	)
	s := scenePour(v)
	avec := rendeurDeTest(t)
	avec.rendre(&s, cameraPour(v.panneau))
	s.objets = nil
	sans := rendeurDeTest(t)
	sans.rendre(&s, cameraPour(v.panneau))
	diff := 0
	for i := range avec.pix {
		if avec.pix[i] != sans.pix[i] {
			diff++
		}
	}
	if diff < 100 {
		t.Errorf("l'orc en face ne change que %d octets de l'image", diff)
	}
}

func TestSuivreCamera(t *testing.T) {
	a := camera3D{x: 2.5, y: 3.5, angle: -math.Pi / 2}
	tests := []struct {
		name  string
		cible camera3D
		image int
		want  camera3D
	}{
		{name: "depart", cible: camera3D{2.5, 2.5, -math.Pi / 2}, image: 0, want: a},
		{name: "arrivee", cible: camera3D{2.5, 2.5, -math.Pi / 2}, image: imagesMouvement3D, want: camera3D{2.5, 2.5, -math.Pi / 2}},
		{name: "saut_d_escalier", cible: camera3D{40.5, 10.5, 0}, image: 1, want: camera3D{40.5, 10.5, 0}},
		{name: "quart_de_tour_par_le_plus_court", cible: camera3D{2.5, 3.5, math.Pi}, image: imagesMouvement3D,
			want: camera3D{2.5, 3.5, -math.Pi}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := suivreCamera(a, tt.cible, 0, tt.image)
			if math.Abs(got.x-tt.want.x) > 1e-9 || math.Abs(got.y-tt.want.y) > 1e-9 ||
				math.Abs(got.angle-tt.want.angle) > 1e-9 {
				t.Errorf("caméra %+v, attendu %+v", got, tt.want)
			}
		})
	}
	mi := suivreCamera(a, camera3D{2.5, 2.5, -math.Pi / 2}, 0, imagesMouvement3D/2)
	if mi.y >= 3.5 || mi.y <= 2.5 {
		t.Errorf("à mi-chemin, la caméra est entre les deux cases : %+v", mi)
	}
}
