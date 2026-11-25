// Commande extraire produit les données du jeu à partir du fichier d'origine MORIA4.DON :
// les textes français (internal/langue/fr_origine.txt), le manuel (manuel_fr.txt, depuis
// MORIA.TXT) et les tables de règles (internal/jeu/donnees_origine.go).
//
// Le jeu ne lit jamais MORIA4.DON à l'exécution : ces fichiers sont générés une fois,
// versionnés, et un test vérifie qu'ils correspondent toujours au fichier d'origine.
//
// Usage (depuis la racine du dépôt) :
//
//	go run ./cmd/extraire
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Lelio88/moria/internal/origine"
)

func main() {
	if err := executer("."); err != nil {
		fmt.Fprintln(os.Stderr, "extraire :", err)
		os.Exit(1)
	}
}

func executer(racine string) error {
	brut, err := os.ReadFile(filepath.Join(racine, "legacy", "MORIA4.DON"))
	if err != nil {
		return err
	}
	d, err := origine.Lire(brut)
	if err != nil {
		return err
	}
	textes, err := Textes(d)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(racine, "internal", "langue", "fr_origine.txt"), textes, 0o644); err != nil {
		return err
	}
	manuel, err := os.ReadFile(filepath.Join(racine, "legacy", "MORIA.TXT"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(racine, "internal", "langue", "manuel_fr.txt"), Manuel(manuel), 0o644); err != nil {
		return err
	}
	tables, err := Tables(d)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(racine, "internal", "jeu", "donnees_origine.go"), tables, 0o644)
}
