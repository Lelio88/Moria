package scores

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInserer_classement(t *testing.T) {
	base := Table{
		{Nom: "V1", Or: 9000, Cause: CauseVictoire},
		{Nom: "M1", Or: 18000, Niveau: 15, Cause: 35},
		{Nom: "M2", Or: 500, Niveau: 3, Cause: 'f'},
	}
	tests := []struct {
		name string
		e    Entree
		rang int
	}{
		{name: "victoire_riche_en_tete", e: Entree{Nom: "a", Or: 10000, Cause: CauseVictoire}, rang: 0},
		{name: "victoire_pauvre_avant_les_morts", e: Entree{Nom: "b", Or: 0, Cause: CauseVictoire}, rang: 1},
		{name: "mort_apres_les_victoires", e: Entree{Nom: "c", Or: 20000, Cause: 'r'}, rang: 1},
		{name: "or_egal_passe_devant", e: Entree{Nom: "d", Or: 500, Cause: 's'}, rang: 2},
		{name: "saroumane_inscrit", e: Entree{Nom: "e", Or: 1, Cause: 32}, rang: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := base.Inserer(tt.e).Rang(tt.e); got != tt.rang {
				t.Errorf("rang %d, want %d", got, tt.rang)
			}
		})
	}
}

func TestInserer_garde_quinze_entrees(t *testing.T) {
	var tab Table
	for i := 0; i < Taille+3; i++ {
		tab = tab.Inserer(Entree{Nom: "x", Or: i, Cause: 'f'})
	}
	if len(tab) != Taille || tab[0].Or != Taille+2 {
		t.Fatalf("%d entrées, tête %d", len(tab), tab[0].Or)
	}
	if got := tab.Inserer(Entree{Nom: "pauvre", Cause: 'f'}); got.Rang(Entree{Nom: "pauvre", Cause: 'f'}) != -1 {
		t.Fatal("une entrée hors du classement n'est pas inscrite")
	}
}

func TestNomPris(t *testing.T) {
	tab := Table{{Nom: "Caliméro", Cause: 35, Niveau: 15}}
	if e, ok := tab.NomPris("Caliméro"); !ok || e.Cause != 35 {
		t.Fatal("nom inscrit non trouvé")
	}
	if _, ok := tab.NomPris("caliméro"); ok {
		t.Fatal("la comparaison est exacte")
	}
}

func TestCharger_Enregistrer(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "moria", "scores.json")
	vide, err := Charger(chemin)
	if err != nil || len(vide) != 0 {
		t.Fatalf("fichier absent : %v, %d entrées", err, len(vide))
	}
	tab := Table{{Nom: "Bilbo", Niveau: 0, Or: 26, Cause: CauseVictoire}}
	if err := tab.Enregistrer(chemin); err != nil {
		t.Fatal(err)
	}
	relue, err := Charger(chemin)
	if err != nil || len(relue) != 1 || relue[0] != tab[0] {
		t.Fatalf("relue %+v, %v", relue, err)
	}
	if err := os.WriteFile(chemin, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Charger(chemin); err == nil {
		t.Fatal("un fichier mal formé doit être signalé")
	}
}

func TestCheminPour(t *testing.T) {
	base := filepath.Join("moria", "scores.json")
	tests := []struct {
		name, code, want string
	}{
		{name: "origine", code: "origine", want: base},
		{name: "vide", code: "", want: base},
		{name: "facile", code: "facile", want: filepath.Join("moria", "scores-facile.json")},
		{name: "perso", code: "perso", want: filepath.Join("moria", "scores-perso.json")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CheminPour(base, tt.code); got != tt.want {
				t.Errorf("CheminPour = %q, want %q", got, tt.want)
			}
		})
	}
}
