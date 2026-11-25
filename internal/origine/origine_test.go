package origine

import (
	"os"
	"testing"
)

// cheminDon pointe vers le fichier d'origine versionné.
const cheminDon = "../../legacy/MORIA4.DON"

func lireOrigine(t *testing.T) *Donnees {
	t.Helper()
	brut, err := os.ReadFile(cheminDon)
	if err != nil {
		t.Fatalf("lecture de %s : %v", cheminDon, err)
	}
	d, err := Lire(brut)
	if err != nil {
		t.Fatalf("Lire : %v", err)
	}
	return d
}

func TestLire_decoupe_toutes_les_tables(t *testing.T) {
	d := lireOrigine(t)
	tests := []struct {
		name string
		got  int
		want int
	}{
		{name: "messages_72", got: len(d.Msg72), want: nbMsg72},
		{name: "messages_50", got: len(d.Msg50), want: nbMsg50},
		{name: "messages_30", got: len(d.Msg30), want: nbMsg30},
		{name: "messages_15", got: len(d.Msg15), want: nbMsg15},
		{name: "couleurs", got: len(d.Couleurs), want: nbCouleurs},
		{name: "monstres", got: len(d.Monstres), want: nbMonstres},
		{name: "armes", got: len(d.Armes), want: nbArmes},
		{name: "amulettes", got: len(d.Amulettes), want: nbAmulettes},
		{name: "poids", got: len(d.Poids), want: nbPoids},
		{name: "syllabes", got: len(d.Syllabes), want: 60},
		{name: "paliers", got: len(d.PaliersExperience), want: 13},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("%d éléments, want %d", tt.got, tt.want)
			}
		})
	}
}

func TestLire_valeurs_connues(t *testing.T) {
	d := lireOrigine(t)
	if got := CP437ToUTF8(d.Msg72[0]); got != "Il n'y a pas d'objet de ce nom dans votre chargement." {
		t.Errorf("Msg72[0] = %q", got)
	}
	if got := CP437ToUTF8(d.Couleurs[0]); got != "rouge" {
		t.Errorf("Couleurs[0] = %q", got)
	}
	rat := d.Monstres[19]
	if got := CP437ToUTF8(rat.Nom); got != "Rat" || rat.Symbole != 'R' {
		t.Fatalf("monstre 20 = %q %q, want Rat R", got, rat.Symbole)
	}
	if rat.Entiers[0] != 17 || rat.Frequence[1] != 10 || rat.Frequence[15] != 10 {
		t.Errorf("Rat : entiers %v fréquences %v", rat.Entiers, rat.Frequence)
	}
	sauron := d.Monstres[33]
	if got := CP437ToUTF8(sauron.Nom); got != "Sauron" || CP437ToUTF8([]byte{sauron.Symbole}) != "☺" || !sauron.Booleens[2] {
		t.Errorf("Sauron = %q symbole %q booléens %v", got, sauron.Symbole, sauron.Booleens)
	}
	want := []int{10, 20, 40, 80, 160, 320, 640, 1280, 2200, 3700, 6000, 9000, 14000}
	for i, v := range want {
		if d.PaliersExperience[i] != v {
			t.Fatalf("paliers = %v, want %v", d.PaliersExperience, want)
		}
	}
	if d.Directions != [8]int{1, 0, 0, -1, 0, 1, -1, 0} {
		t.Errorf("directions = %v", d.Directions)
	}
}

func TestLire_refuse_un_fichier_tronque(t *testing.T) {
	brut, err := os.ReadFile(cheminDon)
	if err != nil {
		t.Fatalf("lecture : %v", err)
	}
	if _, err := Lire(brut[:len(brut)/2]); err == nil {
		t.Fatal("un fichier tronqué devrait être refusé")
	}
}

func TestDechiffrer_ff_vaut_1a(t *testing.T) {
	// 0xFF est lu comme 0x1A : (0x1A + 0x7B + 0xFE - 0x11) mod 0xFE = 0x84.
	if got := Dechiffrer([]byte{0xff})[0]; got != 0x84 {
		t.Fatalf("Dechiffrer(0xFF) = %#x, want 0x84", got)
	}
}

func TestCP437ToUTF8_controles_et_accents(t *testing.T) {
	if got := CP437ToUTF8([]byte{0x01, 'a', 0x82, 0xea}); got != "☺aéΩ" {
		t.Fatalf("got %q", got)
	}
}

func TestLire_frontiere_parchemins_anneaux(t *testing.T) {
	d := lireOrigine(t)
	if got := CP437ToUTF8(d.Parchemins[23]); got != "d'intelligence" {
		t.Errorf("24e parchemin = %q, want d'intelligence", got)
	}
	if got := CP437ToUTF8(d.Anneaux[0]); got != "pour protéger son armure" {
		t.Errorf("1er anneau = %q", got)
	}
	if got := CP437ToUTF8(d.Armures[0]); got != "une armure de cuir" {
		t.Errorf("1re armure = %q", got)
	}
}
