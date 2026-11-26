package defi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Essai est l'essai noté d'un jour.
type Essai struct {
	Jour        string `json:"jour"`
	Nom         string `json:"nom"`
	Race        int    `json:"race"`
	Classe      int    `json:"classe"`
	Fini        bool   `json:"fini"` // faux : partie interrompue (comptée comme un abandon)
	Cause       int    `json:"cause,omitempty"`
	Niveau      int    `json:"niveau,omitempty"`
	Or          int    `json:"or,omitempty"`
	Rediffusion string `json:"rediffusion,omitempty"` // fichier du dossier des rediffusions
}

// Journal est la liste des essais notés, le plus récent en tête.
type Journal []Essai

// Charger lit le journal ; un fichier absent donne un journal vide.
func Charger(chemin string) (Journal, error) {
	brut, err := os.ReadFile(chemin)
	if errors.Is(err, fs.ErrNotExist) {
		return Journal{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lecture du journal des défis : %w", err)
	}
	var j Journal
	if err := json.Unmarshal(brut, &j); err != nil {
		return nil, fmt.Errorf("journal des défis mal formé (%s) : %w", chemin, err)
	}
	return j, nil
}

// Enregistrer écrit le journal, dossier compris.
func (j Journal) Enregistrer(chemin string) error {
	if err := os.MkdirAll(filepath.Dir(chemin), 0o755); err != nil {
		return fmt.Errorf("dossier du journal des défis : %w", err)
	}
	brut, err := json.MarshalIndent(j, "", "  ")
	if err != nil {
		return fmt.Errorf("journal des défis : %w", err)
	}
	if err := os.WriteFile(chemin, brut, 0o644); err != nil {
		return fmt.Errorf("écriture du journal des défis : %w", err)
	}
	return nil
}

// Essai renvoie l'essai noté du jour, s'il y en a un.
func (j Journal) Essai(jour string) (Essai, bool) {
	for _, e := range j {
		if e.Jour == jour {
			return e, true
		}
	}
	return Essai{}, false
}

// Commencer renvoie le journal avec l'essai e en tête ; un jour déjà essayé garde son
// premier essai.
func (j Journal) Commencer(e Essai) Journal {
	if _, ok := j.Essai(e.Jour); ok {
		return j
	}
	return append(Journal{e}, j...)
}

// Finir renvoie le journal où l'essai du jour porte son issue (cause, niveau, or).
func (j Journal) Finir(jour string, cause, niveau, or int) Journal {
	out := append(Journal{}, j...)
	for i := range out {
		if out[i].Jour == jour {
			out[i].Fini, out[i].Cause, out[i].Niveau, out[i].Or = true, cause, niveau, or
		}
	}
	return out
}
