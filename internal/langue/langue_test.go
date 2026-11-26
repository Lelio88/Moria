package langue

import "testing"

func TestCharger_textes_d_origine(t *testing.T) {
	fr, err := Charger("fr")
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		cle  Cle
		want string
	}{
		{name: "msg50", cle: Msg(42), want: "Salut, téméraire aventurier ...."},
		{name: "msg30", cle: Msg(192), want: " -- encore --"},
		{name: "msg72", cle: Msg(301), want: "Il n'y a pas d'objet de ce nom dans votre chargement."},
		{name: "msg15", cle: Msg(418), want: "Version 4.1.1"},
		{name: "monstre", cle: Nom("monstre", 19), want: "Orc"},
		{name: "syllabe", cle: Nom("syllabe", 1), want: "ash"},
		{name: "absente", cle: "inconnue", want: "[inconnue]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fr.Texte(tt.cle); got != tt.want {
				t.Errorf("Texte(%q) = %q, want %q", tt.cle, got, tt.want)
			}
		})
	}
}

func TestCharger_repli_sur_le_francais(t *testing.T) {
	en, err := Charger("en")
	if err != nil {
		t.Fatal(err)
	}
	if !en.Existe(Msg(42)) {
		t.Fatal("une clé non traduite doit retomber sur le français")
	}
	if _, err := Charger("xx"); err == nil {
		t.Fatal("une langue inconnue doit échouer")
	}
}

func TestLire_lignes_mal_formees(t *testing.T) {
	tests := []struct {
		name  string
		ligne string
	}{
		{name: "sans_valeur", ligne: "msg.1"},
		{name: "sans_guillemets", ligne: "msg.1 texte"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Catalogue{textes: map[Cle]string{}}
			if err := c.lire("essai", []byte(tt.ligne)); err == nil {
				t.Fatal("erreur attendue")
			}
		})
	}
}

// Toute clé française a sa traduction anglaise : rien ne retombe sur le français en jeu.
func TestAnglais_complet(t *testing.T) {
	fr, err := Charger("fr")
	if err != nil {
		t.Fatal(err)
	}
	brut, err := fichiers.ReadFile("en.txt")
	if err != nil {
		t.Fatal(err)
	}
	en := &Catalogue{textes: map[Cle]string{}}
	if err := en.lire("en.txt", brut); err != nil {
		t.Fatal(err)
	}
	for k := range fr.textes {
		if !en.Existe(k) {
			t.Errorf("clé %q sans traduction anglaise", k)
		}
	}
}
