package rediffusion

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Gardees : parties ordinaires gardées (les plus récentes) ; MaxFavoris : favoris gardés en
// plus, que le rangement n'efface jamais.
const (
	Gardees    = 20
	MaxFavoris = 20
)

// extension des fichiers de rediffusion.
const extension = ".json"

// ErrTropDeFavoris : le dossier a déjà MaxFavoris favoris.
var ErrTropDeFavoris = errors.New("trop de favoris")

// Dossier est le dossier des rediffusions.
type Dossier string

// Fiche est une rediffusion lue dans le dossier.
type Fiche struct {
	Fichier string // nom du fichier, sans chemin
	*Rediffusion
}

// Enregistrer écrit la rediffusion sous un nouveau nom tiré de sa date, puis range le
// dossier ; il rend le nom du fichier.
func (d Dossier) Enregistrer(r *Rediffusion) (string, error) {
	if err := os.MkdirAll(string(d), 0o755); err != nil {
		return "", fmt.Errorf("dossier des rediffusions : %w", err)
	}
	base := strings.NewReplacer("-", "", ":", "", " ", "-").Replace(r.Date)
	nom := base + extension
	for i := 2; d.existe(nom); i++ {
		nom = fmt.Sprintf("%s-%d%s", base, i, extension)
	}
	if err := d.Ecrire(nom, r); err != nil {
		return "", err
	}
	return nom, d.Ranger()
}

// Ecrire remplace le fichier nom par la rediffusion.
func (d Dossier) Ecrire(nom string, r *Rediffusion) error {
	brut, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("rediffusion %s : %w", nom, err)
	}
	if err := os.WriteFile(d.chemin(nom), brut, 0o644); err != nil {
		return fmt.Errorf("écriture de la rediffusion : %w", err)
	}
	return nil
}

// Lire lit le fichier nom du dossier.
func (d Dossier) Lire(nom string) (*Rediffusion, error) {
	brut, err := os.ReadFile(d.chemin(nom))
	if err != nil {
		return nil, fmt.Errorf("lecture de la rediffusion : %w", err)
	}
	var r Rediffusion
	if err := json.Unmarshal(brut, &r); err != nil {
		return nil, fmt.Errorf("rediffusion %s mal formée : %w", nom, err)
	}
	if r.Format != Format {
		return nil, fmt.Errorf("rediffusion %s : format %d inconnu", nom, r.Format)
	}
	return &r, nil
}

// Lister rend les rediffusions lisibles du dossier, la plus récente en tête ; un fichier
// illisible (autre format, retouché) est ignoré. Un dossier absent est vide.
func (d Dossier) Lister() ([]Fiche, error) {
	entrees, err := os.ReadDir(string(d))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("dossier des rediffusions : %w", err)
	}
	var out []Fiche
	for _, e := range entrees {
		if e.IsDir() || filepath.Ext(e.Name()) != extension {
			continue
		}
		if r, err := d.Lire(e.Name()); err == nil {
			out = append(out, Fiche{Fichier: e.Name(), Rediffusion: r})
		}
	}
	slices.SortStableFunc(out, func(a, b Fiche) int {
		if c := strings.Compare(b.Date, a.Date); c != 0 {
			return c
		}
		return strings.Compare(b.Fichier, a.Fichier)
	})
	return out, nil
}

// BasculerFavori met la rediffusion nom en favori, ou l'en retire ; il refuse un favori de
// plus que MaxFavoris (ErrTropDeFavoris). Il rend le nouvel état.
func (d Dossier) BasculerFavori(nom string) (bool, error) {
	r, err := d.Lire(nom)
	if err != nil {
		return false, err
	}
	if !r.Favori {
		fiches, err := d.Lister()
		if err != nil {
			return false, err
		}
		n := 0
		for _, f := range fiches {
			if f.Favori {
				n++
			}
		}
		if n >= MaxFavoris {
			return false, ErrTropDeFavoris
		}
	}
	r.Favori = !r.Favori
	return r.Favori, d.Ecrire(nom, r)
}

// Ranger efface les parties ordinaires au-delà des Gardees plus récentes (date de
// modification du fichier) ; les favoris restent.
func (d Dossier) Ranger() error {
	fiches, err := d.Lister()
	if err != nil {
		return err
	}
	type age struct {
		nom  string
		modi time.Time
	}
	var ordinaires []age
	for _, f := range fiches {
		if f.Favori {
			continue
		}
		info, err := os.Stat(d.chemin(f.Fichier))
		if err != nil {
			return fmt.Errorf("rediffusion %s : %w", f.Fichier, err)
		}
		ordinaires = append(ordinaires, age{f.Fichier, info.ModTime()})
	}
	slices.SortStableFunc(ordinaires, func(a, b age) int {
		if c := b.modi.Compare(a.modi); c != 0 {
			return c
		}
		return strings.Compare(b.nom, a.nom)
	})
	for _, a := range ordinaires[min(Gardees, len(ordinaires)):] {
		if err := os.Remove(d.chemin(a.nom)); err != nil {
			return fmt.Errorf("rangement des rediffusions : %w", err)
		}
	}
	return nil
}

func (d Dossier) chemin(nom string) string { return filepath.Join(string(d), filepath.Base(nom)) }

func (d Dossier) existe(nom string) bool {
	_, err := os.Stat(d.chemin(nom))
	return err == nil
}
