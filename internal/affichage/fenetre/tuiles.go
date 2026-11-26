package fenetre

import (
	"fmt"

	"github.com/Lelio88/moria/internal/ecrans"
)

// Images des tuiles (dossier images/, tirées des tuiles de Dungeon Crawl, CC0 ; leur
// provenance exacte est dans images/SOURCES.md). Une seule image par catégorie d'objet :
// une image par type trahirait une potion ou un anneau non identifiés.

// imagesMonstres[espèce] : 1..35, dans l'ordre des espèces de l'original (MORIA4.DON).
var imagesMonstres = [...]string{
	"", "air", "araignee", "balrog", "chauve-souris", "crebain", "dragon", "dragon-aile", "oeil",
	"fee", "galgal", "gobelin", "huorn", "loup", "loup-garou", "mewlip", "moricaud", "nazgul",
	"oliphant", "orc", "rat", "serpent", "succube", "troll", "uruk-hai", "variag", "voleur",
	"wharg", "woose", "carcharoth", "glaurung", "ungoliant", "saroumane", "guetteur", "sauron",
	"morgoth",
}

// imagesObjets[catégorie] : jeu.CatOr (0) … jeu.CatAmulette (8).
var imagesObjets = [...]string{
	"or", "nourriture", "potion", "parchemin", "anneau", "baguette", "armure", "arme", "amulette",
}

// imagesTerrains[ecrans.Terrain*].
var imagesTerrains = [ecrans.NbTerrains]string{
	ecrans.TerrainSol:      "terrain-sol",
	ecrans.TerrainMur:      "terrain-mur",
	ecrans.TerrainEscalier: "terrain-escalier",
	ecrans.TerrainEau:      "terrain-eau",
	ecrans.TerrainMagasin:  "terrain-magasin",
	ecrans.TerrainTrappe:   "terrain-trappe",
	ecrans.TerrainPiege:    "terrain-piege",
}

// nomImage renvoie le nom de fichier (sans dossier) de l'image d'une tuile ; faux pour la
// tuile zéro ou un code inconnu (la case montre alors son caractère).
func nomImage(t ecrans.Tuile) (string, bool) {
	c := t.Code
	switch t.Genre {
	case ecrans.TuileTerrain:
		if c >= 0 && c < len(imagesTerrains) {
			return imagesTerrains[c] + ".png", true
		}
	case ecrans.TuileMonstre:
		if c >= 1 && c < len(imagesMonstres) {
			return fmt.Sprintf("monstre-%02d-%s.png", c, imagesMonstres[c]), true
		}
	case ecrans.TuileObjet:
		if c >= 0 && c < len(imagesObjets) {
			return fmt.Sprintf("objet-%d-%s.png", c, imagesObjets[c]), true
		}
	case ecrans.TuileJoueur:
		if c == ecrans.JoueurGazeux {
			return "joueur-gazeux.png", true
		}
		return "joueur.png", true
	}
	return "", false
}
