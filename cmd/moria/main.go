// Commande moria lance le jeu dans le terminal.
//
// Elle lit la langue dans les réglages (internal/reglages ; la variable MORIA_LANGUE la
// remplace), place la table des scores dans le dossier de configuration de
// l'utilisateur et tire la graine de chaque partie de l'horloge : c'est le seul endroit où
// le temps entre dans le jeu.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Lelio88/moria/internal/affichage/terminal"
	"github.com/Lelio88/moria/internal/ecrans"
	"github.com/Lelio88/moria/internal/langue"
	"github.com/Lelio88/moria/internal/reglages"
)

func main() {
	if err := executer(); err != nil {
		fmt.Fprintln(os.Stderr, "moria :", err)
		os.Exit(1)
	}
}

func executer() error {
	dossier, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("dossier de configuration : %w", err)
	}
	cheminReglages := filepath.Join(dossier, "moria", "reglages.json")
	code := reglages.Charger(cheminReglages).Langue
	if env := os.Getenv("MORIA_LANGUE"); env != "" {
		code = env
	}
	cat, err := langue.Charger(code)
	if err != nil {
		return err
	}
	console, err := terminal.OuvrirTCell()
	if err != nil {
		return err
	}
	defer console.Fermer()
	graine := func() uint32 { return uint32(time.Now().UnixNano()) }
	app := ecrans.NouvelleApplication(console, cat, filepath.Join(dossier, "moria", "scores.json"), graine)
	app.AvecReglages(cheminReglages)
	return app.Lancer()
}
