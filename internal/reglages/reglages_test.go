package reglages

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCharger_Enregistrer(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "moria", "reglages.json")
	if r := Charger(chemin); r != ParDefaut() {
		t.Fatalf("fichier absent : %+v", r)
	}
	if err := (Reglages{Langue: "en"}).Enregistrer(chemin); err != nil {
		t.Fatal(err)
	}
	if r := Charger(chemin); r.Langue != "en" {
		t.Fatalf("relu %+v", r)
	}
	if err := os.WriteFile(chemin, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := Charger(chemin); r != ParDefaut() {
		t.Fatal("un fichier illisible redonne les réglages par défaut")
	}
}
