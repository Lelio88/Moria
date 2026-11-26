package fenetre

import (
	"path"
	"strings"
	"sync"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/Lelio88/moria/internal/ecrans"
)

func TestNomImage_toute_tuile_a_son_image_embarquee(t *testing.T) {
	var tuiles []ecrans.Tuile
	for c := 0; c < ecrans.NbTerrains; c++ {
		tuiles = append(tuiles, ecrans.Tuile{Genre: ecrans.TuileTerrain, Code: c})
	}
	for e := 1; e <= 35; e++ {
		tuiles = append(tuiles, ecrans.Tuile{Genre: ecrans.TuileMonstre, Code: e})
	}
	for c := 0; c <= 8; c++ {
		tuiles = append(tuiles, ecrans.Tuile{Genre: ecrans.TuileObjet, Code: c})
	}
	tuiles = append(tuiles,
		ecrans.Tuile{Genre: ecrans.TuileJoueur, Code: ecrans.JoueurNormal},
		ecrans.Tuile{Genre: ecrans.TuileJoueur, Code: ecrans.JoueurGazeux})
	vues := map[string]bool{}
	for _, tu := range tuiles {
		nom, ok := nomImage(tu)
		if !ok {
			t.Fatalf("%+v : pas d'image", tu)
		}
		if _, err := imagesFS.ReadFile(path.Join("images", nom)); err != nil {
			t.Fatalf("%+v : image %s absente : %v", tu, nom, err)
		}
		vues[nom] = true
	}
	entrees, err := imagesFS.ReadDir("images")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entrees {
		if !vues[e.Name()] {
			t.Errorf("image embarquée inutilisée : %s", e.Name())
		}
	}
}

func TestNomImage_sans_image(t *testing.T) {
	tests := []struct {
		name string
		t    ecrans.Tuile
	}{
		{name: "tuile_zero", t: ecrans.Tuile{}},
		{name: "espece_zero", t: ecrans.Tuile{Genre: ecrans.TuileMonstre, Code: 0}},
		{name: "espece_hors_table", t: ecrans.Tuile{Genre: ecrans.TuileMonstre, Code: 36}},
		{name: "categorie_hors_table", t: ecrans.Tuile{Genre: ecrans.TuileObjet, Code: 9}},
		{name: "terrain_hors_table", t: ecrans.Tuile{Genre: ecrans.TuileTerrain, Code: ecrans.NbTerrains}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if nom, ok := nomImage(tt.t); ok {
				t.Errorf("image %q inattendue", nom)
			}
		})
	}
}

// ecranDe écrit des lignes de texte (ligne, colonne, texte) dans un écran neuf.
func ecranDe(f func(e *ecrans.Ecran)) *instantane {
	e := ecrans.NouvelEcran()
	f(e)
	v := copier(e)
	return &v
}

func premier(p plan, g genreOrdre) (ordre, bool) {
	for _, o := range p.ordres {
		if o.genre == g {
			return o, true
		}
	}
	return ordre{}, false
}

func TestPlanifier_ecran_de_texte_centre(t *testing.T) {
	v := ecranDe(func(e *ecrans.Ecran) {
		e.GotoXY(1, 1)
		e.Ecrire("M")
		e.GotoXY(3, 2)
	})
	p := planifier(v)
	x0 := (largeurCanevas - ecrans.Colonnes*largeurTexte) / 2
	y0 := (hauteurCanevas - ecrans.Lignes*cote) / 2
	o, ok := premier(p, ordreCaractere)
	if !ok || o.car != 'M' || o.x != x0 || o.y != y0 {
		t.Fatalf("caractère = %+v, attendu M en (%d, %d)", o, x0, y0)
	}
	if len(p.ordres) != 1 {
		t.Errorf("les espaces ne se dessinent pas : %d ordres", len(p.ordres))
	}
	want := ordre{genre: ordreCurseur, x: x0 + 2*largeurTexte, y: y0 + 2*cote - epaisseurCurs, l: largeurTexte, h: epaisseurCurs}
	if p.curseur != want {
		t.Errorf("curseur = %+v, attendu %+v", p.curseur, want)
	}
}

func TestPlanifier_partie_lignes_de_tuiles_et_de_texte(t *testing.T) {
	v := ecranDe(func(e *ecrans.Ecran) {
		e.GotoXY(1, 1)
		e.Ecrire("Ab") // ligne de messages
		e.GotoXY(3, 5)
		e.EcrireTuile('☻', ecrans.Tuile{Genre: ecrans.TuileJoueur})
		e.Ecrire("x") // un caractère sans tuile sur une ligne de carte
		e.GotoXY(1, 7)
		e.Couleur(ecrans.VertClair)
		e.EcrireTuile('│', ecrans.Tuile{Genre: ecrans.TuileTerrain, Code: ecrans.TerrainMur})
		e.Couleur(ecrans.Blanc)
		e.GotoXY(2, 1)
	})
	p := planifier(v)
	var b, joueur, x, mur ordre
	for _, o := range p.ordres {
		switch {
		case o.genre == ordreCaractere && o.car == 'b':
			b = o
		case o.genre == ordreTuile && o.image == "joueur.png":
			joueur = o
		case o.genre == ordreCaractere && o.car == 'x':
			x = o
		case o.genre == ordreTuile && o.image == "terrain-mur.png":
			mur = o
		}
	}
	tests := []struct {
		name string
		got  ordre
		want ordre
	}{
		{name: "texte_serre_en_ligne_de_messages", got: b,
			want: ordre{genre: ordreCaractere, x: largeurTexte, y: 0, l: largeurTexte, h: cote, car: 'b'}},
		{name: "tuile_en_case_carree", got: joueur,
			want: ordre{genre: ordreTuile, x: 2 * cote, y: 4 * cote, l: cote, h: cote, image: "joueur.png"}},
		{name: "caractere_centre_dans_sa_case", got: x,
			want: ordre{genre: ordreCaractere, x: 3*cote + (cote-largeurTexte)/2, y: 4 * cote, l: largeurTexte, h: cote, car: 'x'}},
		{name: "carte_revelee_teintee", got: mur,
			want: ordre{genre: ordreTuile, x: 0, y: 6 * cote, l: cote, h: cote, image: "terrain-mur.png", revele: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("ordre = %+v, attendu %+v", tt.got, tt.want)
			}
		})
	}
	if want := (ordre{genre: ordreCurseur, x: largeurTexte, y: cote - epaisseurCurs, l: largeurTexte, h: epaisseurCurs}); p.curseur != want {
		t.Errorf("curseur sur la ligne de messages = %+v, attendu %+v", p.curseur, want)
	}
}

func TestPlanifier_fond_vert_de_la_fiche(t *testing.T) {
	v := ecranDe(func(e *ecrans.Ecran) {
		e.GotoXY(1, 3)
		e.Couleur(ecrans.FondVert)
		e.Ecrire(" ")
	})
	o, ok := premier(planifier(v), ordreFond)
	if !ok || o.y != (hauteurCanevas-ecrans.Lignes*cote)/2+2*cote || o.l != largeurTexte || o.h != cote {
		t.Errorf("fond = %+v (trouvé : %v)", o, ok)
	}
}

func TestPlanifier_rien_hors_du_canevas(t *testing.T) {
	v := ecranDe(func(e *ecrans.Ecran) {
		for y := 2; y <= ecrans.Lignes; y++ {
			e.GotoXY(1, y)
			for x := 1; x <= ecrans.Colonnes; x++ {
				e.EcrireTuile('.', ecrans.Tuile{Genre: ecrans.TuileTerrain, Code: ecrans.TerrainSol})
			}
		}
	})
	for _, o := range planifier(v).ordres {
		if o.x < 0 || o.y < 0 || o.x+o.l > largeurCanevas || o.y+o.h > hauteurCanevas {
			t.Fatalf("ordre hors du canevas : %+v", o)
		}
	}
}

func TestTraduire(t *testing.T) {
	tests := []struct {
		name string
		s    saisie
		want []ecrans.Touche
	}{
		{name: "caracteres_accentues", s: saisie{caracteres: []rune("é8")},
			want: []ecrans.Touche{{Car: 'é'}, {Car: '8'}}},
		{name: "ctrl_lettre_comme_readkey", s: saisie{ctrl: []rune("hs")},
			want: []ecrans.Touche{{Car: 8}, {Car: 19}}},
		{name: "controles_ignores", s: saisie{caracteres: []rune{'\x08', 'a', 0x7F}},
			want: []ecrans.Touche{{Car: 'a'}}},
		{name: "speciales_d_abord", s: saisie{caracteres: []rune("o"), speciales: []ecrans.Speciale{ecrans.Entree}},
			want: []ecrans.Touche{{Speciale: ecrans.Entree}, {Car: 'o'}}},
		{name: "ctrl_hors_alphabet_ignore", s: saisie{ctrl: []rune{'é'}}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := traduire(tt.s)
			if len(got) != len(tt.want) {
				t.Fatalf("traduire = %+v, attendu %+v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("touche %d = %+v, attendu %+v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestLettres_contigues(t *testing.T) {
	// lire() parcourt KeyA..KeyZ et lettreDe s'y replie sur k-KeyA.
	if ebiten.KeyZ-ebiten.KeyA != 25 {
		t.Fatalf("KeyA..KeyZ ne sont plus contiguës : %d", ebiten.KeyZ-ebiten.KeyA)
	}
}

func TestFenetre_fermee_rend_fermeture_et_montrer_concurrent(t *testing.T) {
	f := &Fenetre{touches: make(chan ecrans.Touche, 1), fermee: make(chan struct{}), finie: make(chan struct{})}
	f.touches <- ecrans.Touche{Car: 'j'}
	if k := f.Touche(); k.Car != 'j' {
		t.Fatalf("touche = %+v", k)
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range 10 {
			f.Montrer(ecrans.NouvelEcran())
		}
	}()
	for range 10 {
		f.mu.Lock()
		_ = f.vue.cases[0][0]
		f.mu.Unlock()
	}
	wg.Wait()
	if f.version != 10 {
		t.Errorf("version = %d, attendu 10", f.version)
	}
	f.fermerFenetre()
	f.fermerFenetre() // fermer deux fois ne panique pas
	if k := f.Touche(); k.Speciale != ecrans.Fermeture {
		t.Errorf("fenêtre fermée : touche = %+v, attendu Fermeture", k)
	}
}

func TestIcones_toutes_tailles(t *testing.T) {
	icones, err := chargerIcones()
	if err != nil {
		t.Fatal(err)
	}
	tailles := map[int]bool{}
	for _, i := range icones {
		b := i.Bounds()
		if b.Dx() != b.Dy() {
			t.Errorf("icône non carrée : %v", b)
		}
		tailles[b.Dx()] = true
	}
	for _, n := range []int{16, 32, 48, 256} {
		if !tailles[n] {
			t.Errorf("taille %d absente", n)
		}
	}
}

func TestPoupee_toute_piece_a_son_image_et_aucune_n_est_inutile(t *testing.T) {
	vues := map[string]bool{}
	ajouter := func(noms []string) {
		for _, n := range noms {
			if _, err := imagesFS.ReadFile(path.Join("poupee", n)); err != nil {
				t.Fatalf("pièce %s absente : %v", n, err)
			}
			vues[n] = true
		}
	}
	for race := 0; race < len(corpsPoupee); race++ {
		ajouter(piecesPoupee(ecrans.Poupee{Race: race}))
	}
	for a := 1; a < len(armuresPoupee); a++ {
		ajouter(piecesPoupee(ecrans.Poupee{Armure: a, Cape: true, Heaume: true, Gantelets: true}))
	}
	for a := 1; a < len(armesPoupee); a++ {
		ajouter(piecesPoupee(ecrans.Poupee{Arme: a}))
	}
	entrees, err := imagesFS.ReadDir("poupee")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entrees {
		if !vues[e.Name()] {
			t.Errorf("pièce embarquée inutilisée : %s", e.Name())
		}
		if _, err := imagesFS.ReadFile(path.Join("images", e.Name())); err == nil {
			t.Errorf("%s existe dans les deux dossiers", e.Name())
		}
	}
	got := piecesPoupee(ecrans.Poupee{Race: 2, Arme: 10, Armure: 5, Heaume: true, Cape: true, Gantelets: true})
	want := []string{"corps-2-nain.png", "cape.png", "armure-5-cuirasse-acier.png", "gantelets.png",
		"heaume.png", "arme-10-hache.png"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("ordre des pièces %q", got)
	}
}
