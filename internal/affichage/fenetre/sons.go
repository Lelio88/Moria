package fenetre

import (
	"embed"
	"slices"

	"github.com/Lelio88/moria/internal/ecrans"
)

// Son de la fenêtre : bruitages et musiques, choisis à l'écoute (sons/SOURCES.md et
// musique/SOURCES.md : CC0, CC-BY, CC-BY-SA). Ce fichier ne fait que choisir, en fonctions
// pures : quels bruits joue un lot d'animations, quels morceaux accompagnent un moment de
// jeu ; audio.go les fait entendre.
//
// Choix non évidents :
//   - Les bruits suivent les animations du lot (ecrans.Animation), donc la règle « on
//     n'entend que ce qu'on voit » des écrans : aucun bruit ne trahit un monstre invisible.
//     Les pas sont muets : ils reviendraient à chaque touche.
//   - Un genre d'animation ne sonne qu'une fois par lot (cinq flèches qui tombent ne font
//     pas cinq bruits superposés).
//   - Les variantes d'un même bruit (deux coups, trois « whoosh ») alternent selon le numéro
//     du lot, sans tirage : le son ne touche à aucun hasard.
//   - Les catégories et types d'objets sont des nombres de MORIA4.DON, comme pour la poupée
//     (poupee.go) : ce paquet n'importe pas le cœur.

//go:embed sons/*.ogg musique/*.ogg
var sonsFS embed.FS

// Catégories d'objets (jeu.Cat*) et types d'armures (jeu.Armure*) que les bruits distinguent.
const (
	catNourriture   = 1
	catPotion       = 2
	catParchemin    = 3
	catAnneau       = 4
	catArmure       = 6
	catArme         = 7
	armureMetal     = 3 // cotte de mailles et au-delà (1 et 2 : cuir)
	armureHeaume    = 7
	armureCape      = 8
	armureGantelets = 9 // gantelets : types 9 à 11
	nbNiveaux       = 15
)

// bruits : les variantes de chaque bruit, fichiers de sons/ sans extension.
var bruits = map[string][]string{
	"coup":           {"coup-1", "coup-2"},
	"rate":           {"rate-1", "rate-2", "rate-3"},
	"mort-monstre":   {"mort-monstre"},
	"araignee":       {"araignee"},
	"douleur":        {"douleur-1", "douleur-2", "douleur-3"},
	"armure-choc":    {"armure-choc"},
	"sort":           {"sort-1", "sort-2"},
	"teleport":       {"teleport-1", "teleport-2"},
	"souffle":        {"souffle"},
	"potion":         {"potion"},
	"or":             {"or-1", "or-2"},
	"escalier":       {"escalier"},
	"brandir-epee":   {"brandir-epee"},
	"brandir-lame":   {"brandir-lame"},
	"brandir-arc":    {"brandir-arc"},
	"brandir-lance":  {"brandir-lance"},
	"brandir-hache":  {"brandir-hache"},
	"brandir-massue": {"brandir-massue-1", "brandir-massue-2"},
	"armure-cuir":    {"armure-cuir-1", "armure-cuir-2"},
	"armure-metal":   {"armure-metal"},
	"heaume":         {"heaume"},
	"anneau":         {"anneau"},
	"cape":           {"cape-1", "cape-2"},
	"manger":         {"manger-1", "manger-2"},
	"parchemin":      {"parchemin"},
}

// bruitMortHeros : le dernier cri, joué quand la partie s'achève sur une mort.
const bruitMortHeros = "mort-heros"

// araignees : espèces affichées (ecrans.Tuile.Code) qui mordent : l'Araignée, Ungoliant.
var araignees = map[int]bool{2: true, 31: true}

// bruitsArmes[type] : armes 1..15, dans l'ordre de MORIA4.DON (comme armesPoupee).
var bruitsArmes = [...]string{"", "brandir-lame", "brandir-lame", "brandir-lance", "brandir-massue",
	"brandir-epee", "brandir-epee", "brandir-epee", "brandir-epee", "brandir-epee", "brandir-hache",
	"brandir-arc", "brandir-arc", "brandir-lame", "brandir-epee", "brandir-epee"}

// bruitsDe : les fichiers à jouer pour le lot d'animations numéro lot ; poupee dit si le
// héros porte une armure (le métal sonne sous les coups).
func bruitsDe(anims []ecrans.Animation, poupee ecrans.Poupee, lot int) []string {
	var familles []string
	vus := map[ecrans.GenreAnimation]bool{}
	for _, a := range anims {
		if vus[a.Genre] {
			continue
		}
		vus[a.Genre] = true
		for _, f := range famillesDe(a, poupee) {
			if !slices.Contains(familles, f) { // un coup et un souffle : une seule douleur
				familles = append(familles, f)
			}
		}
	}
	out := make([]string, 0, len(familles))
	for i, f := range familles {
		v := bruits[f]
		out = append(out, v[(lot+i)%len(v)])
	}
	return out
}

// famillesDe : les bruits d'une animation, par famille.
func famillesDe(a ecrans.Animation, poupee ecrans.Poupee) []string {
	switch a.Genre {
	case ecrans.AnimCoup:
		return []string{"coup"}
	case ecrans.AnimRate, ecrans.AnimEsquive:
		return []string{"rate"}
	case ecrans.AnimMort:
		return []string{"mort-monstre"}
	case ecrans.AnimTouche:
		var out []string
		if a.Tuile.Genre == ecrans.TuileMonstre && araignees[a.Tuile.Code] {
			out = append(out, "araignee")
		}
		out = append(out, "douleur")
		if poupee.Armure > 0 {
			out = append(out, "armure-choc")
		}
		return out
	case ecrans.AnimBlessure:
		return []string{"douleur"}
	case ecrans.AnimSouffle:
		return []string{"souffle", "douleur"}
	case ecrans.AnimProjectile:
		if a.Valeur == ecrans.ProjectileSort {
			return []string{"sort"}
		}
		return []string{"rate"}
	case ecrans.AnimOr:
		return []string{"or"}
	case ecrans.AnimTeleportation:
		return []string{"teleport"}
	case ecrans.AnimNiveau:
		return []string{"escalier"}
	case ecrans.AnimObjet:
		if f := bruitObjet(a.Valeur, a.TypeObjet); f != "" {
			return []string{f}
		}
	}
	return nil
}

// bruitObjet : le bruit d'un objet utilisé, selon sa catégorie et son type.
func bruitObjet(categorie, typ int) string {
	switch categorie {
	case catArme:
		if typ > 0 && typ < len(bruitsArmes) {
			return bruitsArmes[typ]
		}
	case catArmure:
		switch {
		case typ == armureCape:
			return "cape"
		case typ >= armureHeaume:
			return "heaume" // heaume et gantelets
		case typ >= armureMetal:
			return "armure-metal"
		case typ > 0:
			return "armure-cuir"
		}
	case catAnneau:
		return "anneau"
	case catPotion:
		return "potion"
	case catNourriture:
		return "manger"
	case catParchemin:
		return "parchemin"
	}
	return ""
}

// pistes : les morceaux d'un moment de jeu, fichiers de musique/ sans extension, et s'ils
// reprennent au premier une fois le dernier fini (la mort et la victoire ne jouent qu'une
// fois). La descente s'assombrit : trois paliers de niveaux, puis le repaire de Morgoth.
func pistes(m ecrans.Musique) ([]string, bool) {
	switch m.Genre {
	case ecrans.MusiqueNiveau:
		switch {
		case m.Niveau >= nbNiveaux:
			return []string{"niveau-dark-lands"}, true
		case m.Niveau >= 11:
			return []string{"niveau-dungeon-04", "niveau-dark-lands"}, true
		case m.Niveau >= 6:
			return []string{"niveau-rpg-ambience-dungeon", "niveau-dread-castle", "niveau-whispering-shadows"}, true
		}
		return []string{"niveau-dungeon-02", "niveau-dungeon-03"}, true
	case ecrans.MusiqueMort:
		return []string{"mort-game-over-ii"}, false
	case ecrans.MusiqueVictoire:
		return []string{"victoire-precipice-of-victory"}, false
	}
	return []string{"menu-first-light"}, true
}

// ambiance : le fond sonore qui tourne sous la musique d'un niveau (aucun hors partie) ;
// les deux ambiances alternent d'un niveau à l'autre.
func ambiance(m ecrans.Musique) string {
	if m.Genre != ecrans.MusiqueNiveau {
		return ""
	}
	if m.Niveau%2 == 1 {
		return "ambiance-dungeon-yd"
	}
	return "ambiance-loopable-dungeon"
}

// dureeFondu : images (60 par seconde) d'un fondu entre deux musiques.
const dureeFondu = 90

// gainFondu : le gain d'une musique e images après le début d'un fondu, entrante (de 0 à
// 1) ou sortante (de 1 à 0).
func gainFondu(e int, entrant bool) float64 {
	f := min(max(float64(e)/dureeFondu, 0), 1)
	if entrant {
		return f
	}
	return 1 - f
}
