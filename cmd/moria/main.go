// Commande moria lance le jeu, en fenêtre (par défaut) ou dans le terminal.
//
// Elle lit la langue et l'affichage dans les réglages (internal/reglages) ; la variable
// MORIA_LANGUE remplace la langue, les options --fenetre et --terminal l'affichage. Elle
// place la table des scores, les rediffusions et le journal des défis dans le dossier de
// configuration de l'utilisateur, et tire la graine de chaque partie et la date du défi du
// jour de l'horloge : c'est le seul endroit où le temps entre dans le jeu.
//
// Choix non évident : sous Windows, Ebitengine libère au démarrage la console que Windows a
// ouverte pour un double-clic ; en mode terminal, le programme en rouvre une (console*.go).
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Lelio88/moria/internal/affichage/fenetre"
	"github.com/Lelio88/moria/internal/affichage/terminal"
	"github.com/Lelio88/moria/internal/ecrans"
	"github.com/Lelio88/moria/internal/langue"
	"github.com/Lelio88/moria/internal/reglages"
)

// titreFenetre : nom du jeu, identique dans toutes les langues.
const titreFenetre = "Moria"

func main() {
	enTerminal := flag.Bool("terminal", false, "jouer dans le terminal")
	enFenetre := flag.Bool("fenetre", false, "jouer dans une fenêtre (par défaut, sauf réglage contraire)")
	flag.Parse()
	if err := executer(*enTerminal, *enFenetre); err != nil {
		fmt.Fprintln(os.Stderr, "moria :", err)
		os.Exit(1)
	}
}

func executer(enTerminal, enFenetre bool) error {
	dossier, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("dossier de configuration : %w", err)
	}
	cheminReglages := filepath.Join(dossier, "moria", "reglages.json")
	r := reglages.Charger(cheminReglages)
	code := r.Langue
	if env := os.Getenv("MORIA_LANGUE"); env != "" {
		code = env
	}
	cat, err := langue.Charger(code)
	if err != nil {
		return err
	}
	jouer := func(c ecrans.Console) error {
		graine := func() uint32 { return uint32(time.Now().UnixNano()) }
		app := ecrans.NouvelleApplication(c, cat, filepath.Join(dossier, "moria", "scores.json"), graine)
		app.AvecReglages(cheminReglages)
		app.AvecRediffusions(filepath.Join(dossier, "moria", "rediffusions"),
			filepath.Join(dossier, "moria", "defis.json"), time.Now)
		return app.Lancer()
	}
	terminalChoisi := enTerminal || (!enFenetre && r.Affichage == reglages.AffichageTerminal)
	if !terminalChoisi {
		return fenetre.Lancer(titreFenetre, jouer)
	}
	if err := assurerConsole(); err != nil {
		return err
	}
	console, err := terminal.OuvrirTCell()
	if err != nil {
		return err
	}
	defer console.Fermer()
	return jouer(console)
}
