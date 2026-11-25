// Package reglages garde les préférences du joueur entre deux parties, dans un fichier JSON
// du dossier de configuration de l'utilisateur (os.UserConfigDir()/moria/reglages.json).
//
// Les réglages ne touchent jamais aux règles : ils choisissent la présentation (langue…).
// Un fichier absent ou illisible donne les réglages par défaut, qui reproduisent le jeu
// d'origine.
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
)

// Reglages sont les préférences du joueur.
type Reglages struct {
	Langue string `json:"langue"`
}

// ParDefaut renvoie les réglages du jeu d'origine.
func ParDefaut() Reglages { return Reglages{Langue: "fr"} }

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
	return r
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
