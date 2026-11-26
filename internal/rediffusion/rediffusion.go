// Package rediffusion enregistre, range et vérifie les rediffusions des parties.
//
// Une partie du cœur est déterministe : une graine et une suite de commandes la rejouent à
// l'identique (internal/jeu, Partie). Une rediffusion n'est donc que cela, plus ce que
// l'affichage tire de son côté (la graine des hallucinations), le héros créé et l'issue
// annoncée. Rejouer les commandes dans le cœur, sans rien afficher, et retrouver l'issue
// annoncée prouve le résultat : c'est ainsi qu'on vérifie un défi reçu d'un autre joueur.
//
// Choix non évidents :
//   - Le fichier est un JSON lisible aux clés courtes (quelques Ko pour mille commandes),
//     indépendant des noms de champs du cœur : Heros et Coup en sont la copie figée.
//   - Une rediffusion faite avec d'autres règles (autre version du jeu) ne retrouve pas son
//     issue : Verifier le dit (NonConforme) au lieu de montrer une autre partie.
//   - Le dossier garde les Gardees dernières parties, plus au plus MaxFavoris favoris qui ne
//     s'effacent jamais ; l'âge d'un fichier est sa date de modification, si bien qu'un
//     fichier reçu et déposé dans le dossier compte comme récent.
//
// Exemple :
//
//	r := rediffusion.Nouvelle(graine, graineAffichage, creation, "2026-11-26 14:03:05")
//	r.Noter(commande) // à chaque commande jouée
//	r.Terminer(fin)
//	nom, err := rediffusion.Dossier(chemin).Enregistrer(r)
package rediffusion

import (
	"github.com/Lelio88/moria/internal/hasard"
	"github.com/Lelio88/moria/internal/jeu"
)

// Format : version du fichier ; un fichier d'un autre format n'est pas lu.
const Format = 1

// Rediffusion est une partie enregistrée.
type Rediffusion struct {
	Format          int    `json:"format"`
	Date            string `json:"date"` // « AAAA-MM-JJ hh:mm:ss », heure locale du début
	Graine          uint32 `json:"graine"`
	GraineAffichage uint32 `json:"graine_affichage"`
	Heros           Heros  `json:"heros"`
	Coups           []Coup `json:"coups"`
	Fin             *Issue `json:"fin,omitempty"`  // nil : partie interrompue
	Defi            string `json:"defi,omitempty"` // jour du défi (« AAAA-MM-JJ »), vide sinon
	Notee           bool   `json:"notee,omitempty"`
	Favori          bool   `json:"favori,omitempty"`
}

// Heros est la création du héros (jeu.Creation).
type Heros struct {
	Nom          string `json:"nom"`
	Standard     bool   `json:"standard,omitempty"`
	Force        int    `json:"force,omitempty"`
	Dex          int    `json:"dex,omitempty"`
	Apparitions  int    `json:"apparitions"`
	Degats       int    `json:"degats"`
	Nourriture   int    `json:"nourriture"`
	Regeneration int    `json:"regeneration"`
	Race         int    `json:"race,omitempty"`
	Classe       int    `json:"classe,omitempty"`
	// Usure : l'équipement s'use (absente des rediffusions plus anciennes, qui n'en avaient pas).
	Usure bool `json:"usure,omitempty"`
}

// Coup est une commande jouée (jeu.Commande).
type Coup struct {
	Type      int    `json:"t"`
	Direction int    `json:"d,omitempty"`
	Lettre    rune   `json:"l,omitempty"`
	Texte     string `json:"x,omitempty"`
	Article   int    `json:"a,omitempty"`
}

// Issue est la fin de la partie (jeu.Fin).
type Issue struct {
	Cause  int `json:"cause"`
	Niveau int `json:"niveau"`
	Or     int `json:"or"`
}

// Nouvelle commence l'enregistrement d'une partie.
func Nouvelle(graine, graineAffichage uint32, c jeu.Creation, date string) *Rediffusion {
	return &Rediffusion{Format: Format, Date: date, Graine: graine, GraineAffichage: graineAffichage,
		Heros: Heros{Nom: c.Nom, Standard: c.Standard, Force: c.Force, Dex: c.Dex,
			Apparitions: c.Difficulte.Apparitions, Degats: c.Difficulte.Degats,
			Nourriture: c.Difficulte.Nourriture, Regeneration: c.Difficulte.Regeneration,
			Race: int(c.Race), Classe: int(c.Classe), Usure: c.Usure}}
}

// Creation renvoie la création du héros.
func (r *Rediffusion) Creation() jeu.Creation {
	h := r.Heros
	return jeu.Creation{Nom: h.Nom, Standard: h.Standard, Force: h.Force, Dex: h.Dex,
		Difficulte: jeu.Difficulte{Apparitions: h.Apparitions, Degats: h.Degats,
			Nourriture: h.Nourriture, Regeneration: h.Regeneration},
		Race: jeu.Race(h.Race), Classe: jeu.Classe(h.Classe), Usure: h.Usure}
}

// Noter ajoute une commande jouée.
func (r *Rediffusion) Noter(c jeu.Commande) {
	r.Coups = append(r.Coups, Coup{Type: int(c.Type), Direction: int(c.Direction), Lettre: c.Lettre,
		Texte: c.Texte, Article: c.Article})
}

// Commandes renvoie les commandes jouées, dans l'ordre.
func (r *Rediffusion) Commandes() []jeu.Commande {
	out := make([]jeu.Commande, len(r.Coups))
	for i, c := range r.Coups {
		out[i] = jeu.Commande{Type: jeu.TypeCommande(c.Type), Direction: jeu.Direction(c.Direction),
			Lettre: c.Lettre, Texte: c.Texte, Article: c.Article}
	}
	return out
}

// Terminer note l'issue de la partie.
func (r *Rediffusion) Terminer(f jeu.Fin) {
	r.Fin = &Issue{Cause: int(f.Cause), Niveau: f.Niveau, Or: f.Or}
}

// Partie commence la partie de la rediffusion, avant sa première commande.
func (r *Rediffusion) Partie() *jeu.Partie {
	return jeu.NouvellePartie(hasard.Nouveau(r.Graine), r.Creation())
}

// Verdict est le résultat de la vérification d'une rediffusion.
type Verdict int

// Verdicts possibles.
const (
	Verifiee    Verdict = iota // les commandes mènent à l'issue annoncée
	Interrompue                // partie arrêtée en cours, et les commandes ne la finissent pas
	NonConforme                // autre issue : fichier retouché ou autres règles du jeu
)

// Verifier rejoue la partie dans le cœur, sans affichage, et compare son issue à celle
// annoncée.
func (r *Rediffusion) Verifier() Verdict {
	if !r.Jouable() {
		return NonConforme
	}
	p := r.Partie()
	for _, c := range r.Commandes() {
		p.Appliquer(c)
	}
	fin, finie := p.Terminee()
	switch {
	case r.Fin == nil && !finie:
		return Interrompue
	case r.Fin != nil && finie && *r.Fin == (Issue{Cause: int(fin.Cause), Niveau: fin.Niveau, Or: fin.Or}):
		return Verifiee
	}
	return NonConforme
}

// Jouable dit si le héros est une création que le jeu accepte (un fichier retouché peut
// porter n'importe quoi) : sinon la partie ne se relit pas.
func (r *Rediffusion) Jouable() bool {
	c := r.Creation()
	if !c.Valide() {
		return false
	}
	return (c.Race == 0 && c.Classe == 0) || c.Remaster()
}
