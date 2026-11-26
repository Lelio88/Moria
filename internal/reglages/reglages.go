// Package reglages garde les préférences du joueur entre deux parties, dans un fichier JSON
// du dossier de configuration de l'utilisateur (os.UserConfigDir()/moria/reglages.json).
//
// Les réglages :
//   - Langue : catalogue de internal/langue ;
//   - Difficulte : un préréglage (Origine, Facile, Difficile) ou Personnalisé, dont les
//     leviers sont gardés dans Perso. Les leviers sont des paramètres du cœur
//     (jeu.Difficulte) : aucune règle n'est réécrite ;
//   - Touches, TouchesRemaster : touche de chaque commande de partie (Actions de l'Origine
//     1986, ActionsRemaster du Remaster), seules les touches changées sont écrites ;
//   - Affichage : fenêtre (par défaut) ou terminal, lu au lancement par cmd/moria ;
//   - Details : infos détaillées du panneau de la fenêtre (jauges de nourriture et d'eau,
//     effets actifs, noms des monstres en vue). Désactivé par défaut : l'original ne
//     donne pas ces informations ; le terminal l'ignore ;
//   - Animations : complètes (par défaut), réduites (ni tremblement, ni éclat, ni
//     vacillement de la torche) ou aucune ; fenêtre seulement ;
//   - Cathodique : filtre « écran cathodique » de la fenêtre, désactivé par défaut ;
//   - Regles : Remaster (par défaut : races, classes et talents) ou Origine 1986 (le jeu
//     exact, bugs corrigés). Jamais écrites : l'affichage les impose (la fenêtre joue le
//     Remaster, le terminal l'Origine 1986, cmd/moria). En Origine 1986, la difficulté est
//     toujours celle d'origine, quel que soit le réglage gardé pour le Remaster. Chaque
//     règle a ses tables de scores ;
//   - SansUsure : coupe l'usure de l'équipement du remaster (jeu.Creation.Usure), active
//     par défaut ; sans effet en Origine 1986, qui n'en a pas. Les scores restent ceux de la
//     difficulté choisie ;
//   - VolumeMusique, VolumeBruitages : de 0 (muet) à 100 %, par pas de 20 ; fenêtre
//     seulement. Toujours écrits (0 est un choix) : un fichier qui ne les a pas encore
//     garde les volumes par défaut.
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

// Codes des règles du jeu.
const (
	ReglesRemaster = "remaster"
	ReglesOrigine  = "origine"
)

// Codes des niveaux d'animation, dans l'ordre du menu.
const (
	AnimationsCompletes = "completes"
	AnimationsReduites  = "reduites"
	AnimationsAucune    = "aucune"
)

// NiveauxAnimations : codes des niveaux d'animation, dans l'ordre du menu.
var NiveauxAnimations = []string{AnimationsCompletes, AnimationsReduites, AnimationsAucune}

// Codes des affichages, dans l'ordre du menu.
const (
	AffichageFenetre  = "fenetre"
	AffichageTerminal = "terminal"
)

// Affichages : codes des affichages, dans l'ordre du menu.
var Affichages = []string{AffichageFenetre, AffichageTerminal}

// Reglages sont les préférences du joueur.
type Reglages struct {
	Langue     string            `json:"langue"`
	Difficulte string            `json:"difficulte,omitempty"`
	Perso      jeu.Difficulte    `json:"perso,omitempty"`
	Touches    map[string]string `json:"touches,omitempty"` // action → touche, si changée
	// TouchesRemaster : comme Touches, pour les actions du Remaster (ActionsRemaster).
	TouchesRemaster map[string]string `json:"touches_remaster,omitempty"`
	Affichage       string            `json:"affichage,omitempty"`
	Details         bool              `json:"details,omitempty"`
	Animations      string            `json:"animations,omitempty"`
	Cathodique      bool              `json:"cathodique,omitempty"`
	Regles          string            `json:"-"` // imposées par l'affichage, jamais écrites
	// TutorielVu : le tutoriel du Remaster a été vu (ou passé) ; faux, il se montre à la
	// prochaine partie.
	TutorielVu bool `json:"tutoriel_vu,omitempty"`
	// SansUsure coupe l'usure de l'équipement du remaster (active par défaut).
	SansUsure bool `json:"sans_usure,omitempty"`
	// Volumes de la fenêtre, en pour cent.
	VolumeMusique   int `json:"volume_musique"`
	VolumeBruitages int `json:"volume_bruitages"`
}

// Volumes : de 0 à VolumeMax, par pas de PasVolume.
const (
	VolumeMax = 100
	PasVolume = 20
)

// VolumeSuivant : le volume d'un pas au-dessus, le silence après le maximum.
func VolumeSuivant(v int) int {
	if v >= VolumeMax {
		return 0
	}
	return min(v+PasVolume, VolumeMax)
}

// ParDefaut renvoie les réglages du jeu d'origine.
func ParDefaut() Reglages {
	return Reglages{Langue: "fr", Difficulte: DifficulteOrigine, Perso: jeu.PreReglageOrigine,
		Affichage: AffichageFenetre, Animations: AnimationsCompletes, Regles: ReglesRemaster,
		VolumeMusique: 60, VolumeBruitages: 80}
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
	if !connue(r.Difficulte, Difficultes) {
		r.Difficulte = DifficulteOrigine
	}
	if !connue(r.Affichage, Affichages) {
		r.Affichage = AffichageFenetre
	}
	if r.Regles != ReglesOrigine {
		r.Regles = ReglesRemaster
	}
	if !connue(r.Animations, NiveauxAnimations) {
		r.Animations = AnimationsCompletes
	}
	r.Perso = r.Perso.Bornee()
	r.VolumeMusique = min(max(r.VolumeMusique, 0), VolumeMax)
	r.VolumeBruitages = min(max(r.VolumeBruitages, 0), VolumeMax)
	r.Touches = touchesValides(Actions, r.Touches, false)
	r.TouchesRemaster = touchesValides(ActionsRemaster, r.TouchesRemaster, true)
	return r
}

func connue(code string, codes []string) bool {
	for _, d := range codes {
		if d == code {
			return true
		}
	}
	return false
}

// Remaster dit si les règles du remaster (races, classes, talents) s'appliquent.
func (r Reglages) Remaster() bool { return r.Regles != ReglesOrigine }

// CodeScores : le code de la table des scores des règles et de la difficulté choisies
// (vide ou « origine » : la table du jeu d'origine ; « remaster », « remaster-facile »…).
func (r Reglages) CodeScores() string {
	if !r.Remaster() {
		return DifficulteOrigine
	}
	if r.Difficulte == DifficulteOrigine || r.Difficulte == "" {
		return ReglesRemaster
	}
	return ReglesRemaster + "-" + r.Difficulte
}

// DifficulteDeJeu renvoie les leviers de la difficulté choisie.
func (r Reglages) DifficulteDeJeu() jeu.Difficulte {
	if !r.Remaster() {
		return jeu.PreReglageOrigine // l'Origine 1986 se joue telle quelle
	}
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
