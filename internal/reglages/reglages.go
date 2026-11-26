// Package reglages garde les préférences du joueur entre deux parties, dans un fichier JSON
// du dossier de configuration de l'utilisateur (os.UserConfigDir()/moria/reglages.json).
//
// Trois réglages :
//   - Langue : catalogue de internal/langue ;
//   - Difficulte : un préréglage (Origine, Facile, Difficile) ou Personnalisé, dont les
//     leviers sont gardés dans Perso. Les leviers sont des paramètres du cœur
//     (jeu.Difficulte) : aucune règle n'est réécrite ;
//   - Touches : touche de chaque commande de partie (Actions), seules les touches changées
//     sont écrites.
//
// Un fichier absent, illisible ou incohérent donne les réglages par défaut pour ce qu'il
// a de faux, qui reproduisent le jeu d'origine (préréglage Origine, touches d'origine).
//
// Exemple :
//
//	r := reglages.Charger(chemin)
//	r.Langue = "en"
//	err := r.Enregistrer(chemin)
package reglages

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Lelio88/moria/internal/jeu"
)

// Codes des difficultés, dans l'ordre du menu.
const (
	DifficulteOrigine   = "origine"
	DifficulteFacile    = "facile"
	DifficulteDifficile = "difficile"
	DifficultePerso     = "perso"
)

// Difficultes : codes des difficultés, dans l'ordre du menu.
var Difficultes = []string{DifficulteOrigine, DifficulteFacile, DifficulteDifficile, DifficultePerso}

// Reglages sont les préférences du joueur.
type Reglages struct {
	Langue     string            `json:"langue"`
	Difficulte string            `json:"difficulte,omitempty"`
	Perso      jeu.Difficulte    `json:"perso,omitempty"`
	Touches    map[string]string `json:"touches,omitempty"` // action → touche, si changée
}

// ParDefaut renvoie les réglages du jeu d'origine.
func ParDefaut() Reglages {
	return Reglages{Langue: "fr", Difficulte: DifficulteOrigine, Perso: jeu.PreReglageOrigine}
}

// Charger lit les réglages ; à défaut de fichier lisible, les réglages par défaut.
func Charger(chemin string) Reglages {
	r := ParDefaut()
	brut, err := os.ReadFile(chemin)
	if err != nil {
		return r
	}
	if json.Unmarshal(brut, &r) != nil || r.Langue == "" {
		return ParDefaut()
	}
	return r.normalises()
}

// normalises corrige ce qu'un fichier écrit à la main pourrait avoir d'incohérent.
func (r Reglages) normalises() Reglages {
	if !connue(r.Difficulte) {
		r.Difficulte = DifficulteOrigine
	}
	r.Perso = r.Perso.Bornee()
	r.Touches = r.touchesValides()
	return r
}

func connue(code string) bool {
	for _, d := range Difficultes {
		if d == code {
			return true
		}
	}
	return false
}

// DifficulteDeJeu renvoie les leviers de la difficulté choisie.
func (r Reglages) DifficulteDeJeu() jeu.Difficulte {
	switch r.Difficulte {
	case DifficulteFacile:
		return jeu.PreReglageFacile
	case DifficulteDifficile:
		return jeu.PreReglageDifficile
	case DifficultePerso:
		return r.Perso.Bornee()
	}
	return jeu.PreReglageOrigine
}

// Enregistrer écrit les réglages, dossier compris.
func (r Reglages) Enregistrer(chemin string) error {
	if err := os.MkdirAll(filepath.Dir(chemin), 0o755); err != nil {
		return fmt.Errorf("dossier des réglages : %w", err)
	}
	brut, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("encodage des réglages : %w", err)
	}
	if err := os.WriteFile(chemin, brut, 0o644); err != nil {
		return fmt.Errorf("écriture des réglages : %w", err)
	}
	return nil
}
