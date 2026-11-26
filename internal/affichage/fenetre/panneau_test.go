package fenetre

import (
	"slices"
	"strings"
	"testing"

	"github.com/Lelio88/moria/internal/ecrans"
)

func panneauDeTest() *ecrans.Panneau {
	pn := &ecrans.Panneau{
		Journal: []string{"Vous frappez l'orc.", "L'orc meurt."},
		PV:      8, PVMax: 12,
		Titres: ecrans.TitresPanneau{Journal: "Journal", Equipement: "Équipement", Sac: "Sac", PV: "PV",
			Faim: "Faim", Soif: "Soif"},
		Equipement: []ecrans.LigneObjet{
			{Emplacement: "Arme", Lettre: 'b', Texte: "un arc", Categorie: 7, Porte: true},
			{Emplacement: "Armure", Texte: "-"},
		},
		Sac: []ecrans.LigneObjet{
			{Lettre: 'a', Texte: "une ration alimentaire", Categorie: 1},
			{Lettre: 'b', Texte: "un arc", Categorie: 7, Porte: true},
			{Lettre: 'c', Texte: strings.Repeat("une potion très longue ", 4), Categorie: 2},
		},
	}
	pn.Noms.Terrains[ecrans.TerrainMur] = "mur"
	pn.Noms.Monstre = "un monstre"
	return pn
}

func TestPanneau_tout_dans_le_canevas_sous_la_carte(t *testing.T) {
	pn := panneauDeTest()
	pn.Detail = &ecrans.Detail{Nourriture: 500, NourritureMax: 1000, Eau: 3000, EauMax: 3000,
		Effets: []string{"confus"}, Monstres: []string{"Orc"}}
	for i := range 40 { // un sac plein : trois colonnes
		pn.Sac = append(pn.Sac, ecrans.LigneObjet{Lettre: rune('A' + i%26), Texte: "un objet", Categorie: 3})
	}
	p := planifierPanneau(pn, ihm{})
	for _, o := range p.ordres {
		if o.x < 0 || o.y < hautPanneau || o.x+o.l > largeurCanevas || o.y+o.h > hauteurCanevas {
			t.Fatalf("ordre hors du panneau : %+v", o)
		}
	}
	for _, z := range p.zones {
		if z.x < 0 || z.y < hautPanneau || z.x+z.l > largeurCanevas || z.y+z.h > hauteurCanevas {
			t.Fatalf("zone hors du panneau : %+v", z)
		}
	}
}

func TestPanneau_clic_sur_un_objet_du_sac(t *testing.T) {
	p := planifierPanneau(panneauDeTest(), ihm{})
	var lettres []rune
	for _, z := range p.zones {
		if z.genre != zoneObjet {
			continue
		}
		lettres = append(lettres, z.lettre)
		got, ok := clic(p.zones, false, z.x+z.l/2, z.y+z.h/2)
		if !ok || got != (ecrans.Touche{Speciale: ecrans.ClicObjet, Car: z.lettre}) {
			t.Errorf("clic au centre de la zone %c = %+v, %v", z.lettre, got, ok)
		}
	}
	// L'arc deux fois (équipement et sac), la ration, la potion ; l'armure vide n'a pas de zone.
	if want := []rune{'b', 'a', 'b', 'c'}; !slices.Equal(lettres, want) {
		t.Errorf("zones d'objets %q, attendu %q", string(lettres), string(want))
	}
	if _, ok := clic(p.zones, false, 1, 1); ok {
		t.Error("un clic sur la carte ne fait rien")
	}
}

func TestPanneau_menu_ouvert(t *testing.T) {
	pn := panneauDeTest()
	pn.Menu = &ecrans.Menu{Lettre: 'c', Entrees: []string{"1  boire une potion", "2  lancer un objet"}}
	p := planifierPanneau(pn, ihm{ancre: point{largeurCanevas - 5, hauteurCanevas - 5}})
	var entrees []zone
	for _, z := range p.zones {
		if z.genre == zoneMenu {
			entrees = append(entrees, z)
		}
	}
	if len(entrees) != 2 {
		t.Fatalf("%d entrées de menu", len(entrees))
	}
	if z := entrees[1]; z.x+z.l > largeurCanevas || z.y+z.h > hauteurCanevas {
		t.Errorf("menu hors du canevas : %+v", z)
	}
	got, ok := clic(p.zones, true, entrees[1].x+1, entrees[1].y+1)
	if !ok || got != (ecrans.Touche{Speciale: ecrans.ClicMenu, Rang: 1}) {
		t.Errorf("clic sur la 2e entrée = %+v", got)
	}
	if got, _ := clic(p.zones, true, 1, 1); got.Speciale != ecrans.Echap {
		t.Errorf("clic hors du menu = %+v, attendu Échap", got)
	}
}

func TestPanneau_journal_et_molette(t *testing.T) {
	pn := panneauDeTest()
	pn.Journal = nil
	for i := range 30 {
		pn.Journal = append(pn.Journal, "message "+string(rune('A'+i%26)))
	}
	textes := func(e ihm) []string {
		var out []string
		for _, o := range planifierPanneau(pn, e).ordres {
			if o.genre == ordreTexte && o.x == xJournal && o.y > ligneY(0) {
				out = append(out, o.texte)
			}
		}
		return out
	}
	bas := textes(ihm{})
	if len(bas) != lignesContenu || bas[len(bas)-1] != pn.Journal[29] {
		t.Fatalf("journal : %q", bas)
	}
	haut := textes(ihm{defilement: 1000}) // borné au début du journal
	if haut[0] != pn.Journal[0] {
		t.Errorf("journal remonté : %q", haut)
	}
}

func TestBulle_objet_tronque_et_case_de_carte(t *testing.T) {
	pn := panneauDeTest()
	v := ecranDe(func(e *ecrans.Ecran) {
		e.GotoXY(3, 5)
		e.EcrireTuile('│', ecrans.Tuile{Genre: ecrans.TuileTerrain, Code: ecrans.TerrainMur})
		e.EcrireTuile('O', ecrans.Tuile{Genre: ecrans.TuileMonstre, Code: 19})
		e.AvecPanneau(pn)
	})
	zones := planifierPanneau(pn, ihm{}).zones
	if got := bulle(v, zones, 2*cote+1, 4*cote+1); got != "mur" {
		t.Errorf("bulle du mur = %q", got)
	}
	if got := bulle(v, zones, 3*cote+1, 4*cote+1); got != "un monstre" {
		t.Errorf("bulle du monstre sans infos détaillées = %q", got)
	}
	pn.Noms.Monstres[19] = "Orc"
	if got := bulle(v, zones, 3*cote+1, 4*cote+1); got != "Orc" {
		t.Errorf("bulle du monstre = %q", got)
	}
	for _, z := range zones {
		if z.lettre == 'c' {
			if got := bulle(v, zones, z.x+1, z.y+1); got != pn.Sac[2].Texte {
				t.Errorf("bulle de la potion = %q", got)
			}
		}
	}
	if got := bulle(v, zones, 0, 0); got != "" {
		t.Errorf("ligne de messages : bulle %q", got)
	}
}

func TestEnvelopper_et_tronquer(t *testing.T) {
	tests := []struct {
		name string
		s    string
		n    int
		want []string
	}{
		{name: "court", s: "Bonjour.", n: 20, want: []string{"Bonjour."}},
		{name: "coupe_aux_espaces", s: "Vous frappez l'orc avec force", n: 14,
			want: []string{"Vous frappez", "l'orc avec", "force"}},
		{name: "mot_trop_long", s: "abcdefghij", n: 4, want: []string{"abcd", "efgh", "ij"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := envelopper(tt.s, tt.n); !slices.Equal(got, tt.want) {
				t.Errorf("envelopper = %q, attendu %q", got, tt.want)
			}
		})
	}
	if got := tronquer("une potion bleue", 8); got != "une pot»" {
		t.Errorf("tronquer = %q", got)
	}
	if got := tronquer("arc", 8); got != "arc" {
		t.Errorf("tronquer = %q", got)
	}
}

func TestPlanifier_terrain_sous_le_joueur(t *testing.T) {
	pn := panneauDeTest()
	pn.Fonds[4][2] = ecrans.Tuile{Genre: ecrans.TuileTerrain, Code: ecrans.TerrainEscalier}
	v := ecranDe(func(e *ecrans.Ecran) {
		e.GotoXY(3, 5)
		e.EcrireTuile('☻', ecrans.Tuile{Genre: ecrans.TuileJoueur})
		e.AvecPanneau(pn)
	})
	var images []string
	for _, o := range planifier(v).ordres {
		if o.genre == ordreTuile && o.x == 2*cote && o.y == 4*cote {
			images = append(images, o.image)
		}
	}
	if want := []string{"terrain-escalier.png", "corps-1-humain.png"}; !slices.Equal(images, want) { // la poupée du héros
		t.Errorf("case du joueur : %q, attendu %q", images, want)
	}
}
