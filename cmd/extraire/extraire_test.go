package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/Lelio88/moria/internal/origine"
)

// TestFichiersGeneres_a_jour vérifie que les fichiers versionnés correspondent toujours à
// MORIA4.DON : relancer « go run ./cmd/extraire » si ce test échoue.
func TestFichiersGeneres_a_jour(t *testing.T) {
	brut, err := os.ReadFile(filepath.Join("..", "..", "legacy", "MORIA4.DON"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := origine.Lire(brut)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		fichier string
		generer func(*origine.Donnees) ([]byte, error)
	}{
		{name: "textes", fichier: "../../internal/langue/fr_origine.txt", generer: Textes},
		{name: "tables", fichier: "../../internal/jeu/donnees_origine.go", generer: Tables},
		{name: "manuel", fichier: "../../internal/langue/manuel_fr.txt", generer: func(*origine.Donnees) ([]byte, error) {
			brut, err := os.ReadFile(filepath.Join("..", "..", "legacy", "MORIA.TXT"))
			return Manuel(brut), err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attendu, err := tt.generer(d)
			if err != nil {
				t.Fatal(err)
			}
			actuel, err := os.ReadFile(tt.fichier)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(attendu, actuel) {
				t.Fatalf("%s n'est plus à jour : go run ./cmd/extraire", tt.fichier)
			}
		})
	}
}

func TestExecuter_racine_absente(t *testing.T) {
	if err := executer(t.TempDir()); err == nil {
		t.Fatal("une racine sans legacy/ doit échouer")
	}
}
