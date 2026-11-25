// Commande moria lance le jeu dans le terminal.
//
// Elle lit la langue (variable MORIA_LANGUE, « fr » par défaut ; les réglages viendront dans
// internal/reglages), place la table des scores dans le dossier de configuration de
// l'utilisateur et tire la graine de chaque partie de l'horloge : c'est le seul endroit où
// le temps entre dans le jeu.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Lelio88/moria/internal/affichage/terminal"
	"github.com/Lelio88/moria/internal/langue"
)

func main() {
	if err := executer(); err != nil {
		fmt.Fprintln(os.Stderr, "moria :", err)
		os.Exit(1)
	}
}

func executer() error {
	code := os.Getenv("MORIA_LANGUE")
	if code == "" {
		code = "fr"
	}
	cat, err := langue.Charger(code)
	if err != nil {
		return err
	}
	dossier, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("dossier de configuration : %w", err)
	}
	console, err := terminal.OuvrirTCell()
	if err != nil {
		return err
	}
	defer console.Fermer()
	graine := func() uint32 { return uint32(time.Now().UnixNano()) }
	app := terminal.NouvelleApplication(console, cat, filepath.Join(dossier, "moria", "scores.json"), graine)
	return app.Lancer()
}
