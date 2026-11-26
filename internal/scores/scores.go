// Package scores tient la table des quinze meilleures parties.
//
// Le classement reproduit l'original (0x74D8, regles/05 §6.3) : les victoires passent devant
// toutes les morts, puis l'or décroissant départage ; à or égal, la nouvelle entrée passe
// devant. Le fichier MORIA4.SCR d'origine n'est pas repris : son format texte chiffré
// perdait des entrées (octet 0x1A, contrôle signé, nom de 16 caractères, cases vides
// repérées par l'or, Saroumane confondu avec une case vide : regles/05 B2 à B8). La table
// est un fichier JSON lisible, et une case vide est simplement absente.
//
// Chaque difficulté a sa table (CheminPour) : la table d'origine garde son fichier, les
// autres en prennent un suffixé du code de la difficulté (scores-facile.json…), et les
// règles Remaster de même (scores-remaster.json, scores-remaster-facile.json…).
//
// Exemple :
//
//	t, err := scores.Charger(chemin)
//	t = t.Inserer(scores.Entree{Nom: "Aragorn", Niveau: 0, Or: 9206, Cause: 'g'})
//	err = t.Enregistrer(chemin)
package scores

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Taille est le nombre d'entrées de la table.
const Taille = 15

// CauseVictoire est la cause d'une sortie de Moria (« g » dans l'original).
const CauseVictoire = 'g'

// Entree est une partie inscrite.
type Entree struct {
	Nom    string `json:"nom"`
	Niveau int    `json:"niveau"`
	Or     int    `json:"or"`
	Cause  int    `json:"cause"`            // 1..35 = monstre, sinon lettre de l'original
	Race   int    `json:"race,omitempty"`   // jeu.Race (Remaster), 0 en Origine
	Classe int    `json:"classe,omitempty"` // jeu.Classe (Remaster), 0 en Origine
}

// Table est la liste triée des meilleures parties (au plus Taille entrées).
type Table []Entree

// Inserer renvoie la table avec la nouvelle entrée à sa place (la quinzième est perdue).
func (t Table) Inserer(e Entree) Table {
	i := 0
	if e.Cause == CauseVictoire {
		for i < len(t) && t[i].Or > e.Or && t[i].Cause == CauseVictoire {
			i++
		}
	} else {
		for i < len(t) && t[i].Cause == CauseVictoire {
			i++
		}
		for i < len(t) && t[i].Or > e.Or {
			i++
		}
	}
	if i >= Taille {
		return t
	}
	out := make(Table, 0, len(t)+1)
	out = append(out, t[:i]...)
	out = append(out, e)
	out = append(out, t[i:]...)
	if len(out) > Taille {
		out = out[:Taille]
	}
	return out
}

// Rang renvoie la place (0-based) d'une entrée identique, ou -1.
func (t Table) Rang(e Entree) int {
	for i, x := range t {
		if x == e {
			return i
		}
	}
	return -1
}

// NomPris renvoie l'entrée qui porte déjà ce nom : l'original refuse un nom inscrit
// (regles/05 §2.1).
func (t Table) NomPris(nom string) (Entree, bool) {
	for _, x := range t {
		if x.Nom == nom {
			return x, true
		}
	}
	return Entree{}, false
}

// CheminPour renvoie le fichier de la table d'une difficulté : base pour le jeu d'origine
// (code vide ou « origine »), base suffixé de « -code » avant l'extension sinon.
func CheminPour(base, code string) string {
	if code == "" || code == "origine" {
		return base
	}
	ext := filepath.Ext(base)
	return strings.TrimSuffix(base, ext) + "-" + code + ext
}

// Charger lit la table ; un fichier absent donne une table vide.
func Charger(chemin string) (Table, error) {
	brut, err := os.ReadFile(chemin)
	if errors.Is(err, fs.ErrNotExist) {
		return Table{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lecture des scores : %w", err)
	}
	var t Table
	if err := json.Unmarshal(brut, &t); err != nil {
		return nil, fmt.Errorf("scores mal formés (%s) : %w", chemin, err)
	}
	if len(t) > Taille {
		t = t[:Taille]
	}
	return t, nil
}

// Enregistrer écrit la table, en créant le dossier si besoin. L'écriture passe par un
// fichier temporaire renommé, pour ne jamais laisser une table à moitié écrite.
func (t Table) Enregistrer(chemin string) error {
	if err := os.MkdirAll(filepath.Dir(chemin), 0o755); err != nil {
		return fmt.Errorf("dossier des scores : %w", err)
	}
	brut, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return fmt.Errorf("encodage des scores : %w", err)
	}
	tmp := chemin + ".tmp"
	if err := os.WriteFile(tmp, brut, 0o644); err != nil {
		return fmt.Errorf("écriture des scores : %w", err)
	}
	if err := os.Rename(tmp, chemin); err != nil {
		return fmt.Errorf("écriture des scores : %w", err)
	}
	return nil
}
