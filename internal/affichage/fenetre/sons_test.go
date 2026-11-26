package fenetre

import (
	"slices"
	"strings"
	"testing"

	"github.com/Lelio88/moria/internal/ecrans"
)

func TestBruits_d_un_lot(t *testing.T) {
	araignee := ecrans.Tuile{Genre: ecrans.TuileMonstre, Code: 2}
	orc := ecrans.Tuile{Genre: ecrans.TuileMonstre, Code: 19}
	nu, cuir := ecrans.Poupee{}, ecrans.Poupee{Armure: 1}
	tests := []struct {
		name   string
		anims  []ecrans.Animation
		poupee ecrans.Poupee
		want   []string
	}{
		{name: "coup_porte", anims: []ecrans.Animation{{Genre: ecrans.AnimCoup}}, want: []string{"coup"}},
		{name: "coup_dans_le_vide", anims: []ecrans.Animation{{Genre: ecrans.AnimRate}}, want: []string{"rate"}},
		{name: "esquive", anims: []ecrans.Animation{{Genre: ecrans.AnimEsquive}}, want: []string{"rate"}},
		{name: "monstre_tue", anims: []ecrans.Animation{{Genre: ecrans.AnimMort}}, want: []string{"mort-monstre"}},
		{name: "touche_sans_armure", anims: []ecrans.Animation{{Genre: ecrans.AnimTouche, Tuile: orc}}, poupee: nu,
			want: []string{"douleur"}},
		{name: "touche_avec_armure", anims: []ecrans.Animation{{Genre: ecrans.AnimTouche}}, poupee: cuir,
			want: []string{"douleur", "armure-choc"}},
		{name: "morsure_d_araignee", anims: []ecrans.Animation{{Genre: ecrans.AnimTouche, Tuile: araignee}},
			poupee: nu, want: []string{"araignee", "douleur"}},
		{name: "piege_ou_poison", anims: []ecrans.Animation{{Genre: ecrans.AnimBlessure}}, want: []string{"douleur"}},
		{name: "souffle", anims: []ecrans.Animation{{Genre: ecrans.AnimSouffle}}, want: []string{"souffle", "douleur"}},
		{name: "sort", anims: []ecrans.Animation{{Genre: ecrans.AnimProjectile, Valeur: ecrans.ProjectileSort}},
			want: []string{"sort"}},
		{name: "fleche_lancee", anims: []ecrans.Animation{{Genre: ecrans.AnimProjectile, Valeur: catArme}},
			want: []string{"rate"}},
		{name: "or", anims: []ecrans.Animation{{Genre: ecrans.AnimOr}}, want: []string{"or"}},
		{name: "teleportation", anims: []ecrans.Animation{{Genre: ecrans.AnimTeleportation}}, want: []string{"teleport"}},
		{name: "escalier", anims: []ecrans.Animation{{Genre: ecrans.AnimNiveau}}, want: []string{"escalier"}},
		{name: "pas_muets", anims: []ecrans.Animation{{Genre: ecrans.AnimPas}}},
		{name: "un_bruit_par_genre", anims: []ecrans.Animation{{Genre: ecrans.AnimOr}, {Genre: ecrans.AnimOr}},
			want: []string{"or"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, b := range bruitsDe(tt.anims, tt.poupee, 0) {
				got = append(got, famille(b))
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("bruits %v, attendu %v", got, tt.want)
			}
		})
	}
}

// famille : « coup-2 » → « coup », « brandir-massue-1 » → « brandir-massue ».
func famille(nom string) string {
	if i := strings.LastIndexByte(nom, '-'); i > 0 && nom[i+1] >= '0' && nom[i+1] <= '9' {
		return nom[:i]
	}
	return nom
}

func TestBruits_des_objets(t *testing.T) {
	objet := func(c, typ int) []ecrans.Animation {
		return []ecrans.Animation{{Genre: ecrans.AnimObjet, Valeur: c, TypeObjet: typ}}
	}
	tests := []struct {
		name  string
		anims []ecrans.Animation
		want  string
	}{
		{name: "epee", anims: objet(catArme, 7), want: "brandir-epee"},
		{name: "epee_vampirique", anims: objet(catArme, 15), want: "brandir-epee"},
		{name: "sabre", anims: objet(catArme, 5), want: "brandir-epee"},
		{name: "poignard", anims: objet(catArme, 1), want: "brandir-lame"},
		{name: "dague_elfique", anims: objet(catArme, 13), want: "brandir-lame"},
		{name: "lance", anims: objet(catArme, 3), want: "brandir-lance"},
		{name: "massue", anims: objet(catArme, 4), want: "brandir-massue"},
		{name: "hache", anims: objet(catArme, 10), want: "brandir-hache"},
		{name: "arc", anims: objet(catArme, 11), want: "brandir-arc"},
		{name: "fleches", anims: objet(catArme, 12), want: "brandir-arc"},
		{name: "cuir", anims: objet(catArmure, 1), want: "armure-cuir"},
		{name: "cuir_renforce", anims: objet(catArmure, 2), want: "armure-cuir"},
		{name: "cotte_de_mailles", anims: objet(catArmure, 3), want: "armure-metal"},
		{name: "mithril", anims: objet(catArmure, 6), want: "armure-metal"},
		{name: "heaume", anims: objet(catArmure, armureHeaume), want: "heaume"},
		{name: "gantelets", anims: objet(catArmure, armureGantelets), want: "heaume"},
		{name: "cape", anims: objet(catArmure, armureCape), want: "cape"},
		{name: "anneau", anims: objet(catAnneau, 1), want: "anneau"},
		{name: "potion", anims: objet(catPotion, 1), want: "potion"},
		{name: "ration", anims: objet(catNourriture, 0), want: "manger"},
		{name: "parchemin", anims: objet(catParchemin, 1), want: "parchemin"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := bruitsDe(tt.anims, ecrans.Poupee{}, 0)
			if len(b) != 1 || famille(b[0]) != tt.want {
				t.Errorf("bruits %v, attendu %s", b, tt.want)
			}
		})
	}
}

func TestBruits_variantes_alternent(t *testing.T) {
	vus := map[string]bool{}
	for lot := range 4 {
		vus[bruitsDe([]ecrans.Animation{{Genre: ecrans.AnimCoup}}, ecrans.Poupee{}, lot)[0]] = true
	}
	if !vus["coup-1"] || !vus["coup-2"] {
		t.Errorf("les deux coups alternent : %v", vus)
	}
}

func TestMusiques_par_moment(t *testing.T) {
	tests := []struct {
		name     string
		m        ecrans.Musique
		pistes   []string
		boucle   bool
		ambiance string
	}{
		{name: "menu", m: ecrans.Musique{Genre: ecrans.MusiqueMenu},
			pistes: []string{"menu-first-light"}, boucle: true},
		{name: "niveau_1", m: ecrans.Musique{Genre: ecrans.MusiqueNiveau, Niveau: 1},
			pistes: []string{"niveau-dungeon-02", "niveau-dungeon-03"}, boucle: true, ambiance: "ambiance-dungeon-yd"},
		{name: "niveau_6", m: ecrans.Musique{Genre: ecrans.MusiqueNiveau, Niveau: 6},
			pistes: []string{"niveau-rpg-ambience-dungeon", "niveau-dread-castle", "niveau-whispering-shadows"},
			boucle: true, ambiance: "ambiance-loopable-dungeon"},
		{name: "niveau_14", m: ecrans.Musique{Genre: ecrans.MusiqueNiveau, Niveau: 14},
			pistes: []string{"niveau-dungeon-04", "niveau-dark-lands"}, boucle: true, ambiance: "ambiance-loopable-dungeon"},
		{name: "morgoth", m: ecrans.Musique{Genre: ecrans.MusiqueNiveau, Niveau: 15},
			pistes: []string{"niveau-dark-lands"}, boucle: true, ambiance: "ambiance-dungeon-yd"},
		{name: "mort", m: ecrans.Musique{Genre: ecrans.MusiqueMort}, pistes: []string{"mort-game-over-ii"}},
		{name: "victoire", m: ecrans.Musique{Genre: ecrans.MusiqueVictoire},
			pistes: []string{"victoire-precipice-of-victory"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, boucle := pistes(tt.m)
			if !slices.Equal(p, tt.pistes) || boucle != tt.boucle || ambiance(tt.m) != tt.ambiance {
				t.Errorf("pistes %v boucle %v ambiance %q", p, boucle, ambiance(tt.m))
			}
		})
	}
}

func TestFondu(t *testing.T) {
	tests := []struct {
		name    string
		e       int
		entrant bool
		want    float64
	}{
		{name: "debut_de_l_entree", e: 0, entrant: true, want: 0},
		{name: "milieu", e: dureeFondu / 2, entrant: true, want: 0.5},
		{name: "fin_de_l_entree", e: 2 * dureeFondu, entrant: true, want: 1},
		{name: "debut_de_la_sortie", e: 0, want: 1},
		{name: "fin_de_la_sortie", e: dureeFondu, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := gainFondu(tt.e, tt.entrant); got != tt.want {
				t.Errorf("gainFondu(%d, %v) = %v, attendu %v", tt.e, tt.entrant, got, tt.want)
			}
		})
	}
}

// Chaque fichier embarqué sert, et chaque bruit ou morceau nommé existe.
func TestSons_embarques_et_utilises(t *testing.T) {
	utilises := map[string]bool{}
	for _, noms := range bruits {
		for _, n := range noms {
			utilises["sons/"+n+".ogg"] = true
		}
	}
	utilises["sons/"+bruitMortHeros+".ogg"] = true
	for _, m := range []ecrans.Musique{{Genre: ecrans.MusiqueMenu}, {Genre: ecrans.MusiqueMort},
		{Genre: ecrans.MusiqueVictoire}} {
		p, _ := pistes(m)
		for _, n := range p {
			utilises["musique/"+n+".ogg"] = true
		}
	}
	for niveau := 1; niveau <= nbNiveaux; niveau++ {
		m := ecrans.Musique{Genre: ecrans.MusiqueNiveau, Niveau: niveau}
		p, _ := pistes(m)
		for _, n := range append(p, ambiance(m)) {
			utilises["musique/"+n+".ogg"] = true
		}
	}
	presents := map[string]bool{}
	for _, dossier := range []string{"sons", "musique"} {
		entrees, err := sonsFS.ReadDir(dossier)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entrees {
			if strings.HasSuffix(e.Name(), ".ogg") {
				presents[dossier+"/"+e.Name()] = true
			}
		}
	}
	for n := range utilises {
		if !presents[n] {
			t.Errorf("%s manque", n)
		}
	}
	for n := range presents {
		if !utilises[n] {
			t.Errorf("%s ne sert à rien", n)
		}
	}
}

// Tous les fichiers embarqués se décodent, à la fréquence du contexte audio.
func TestSons_decodables(t *testing.T) {
	for _, dossier := range []string{"sons", "musique"} {
		entrees, err := sonsFS.ReadDir(dossier)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entrees {
			if !strings.HasSuffix(e.Name(), ".ogg") {
				continue
			}
			st, err := decoder(dossier + "/" + e.Name())
			if err != nil {
				t.Errorf("%s : %v", e.Name(), err)
				continue
			}
			if st.SampleRate() != frequence || st.Length() == 0 {
				t.Errorf("%s : %d Hz, %d octets", e.Name(), st.SampleRate(), st.Length())
			}
		}
	}
}
