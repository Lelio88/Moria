package ecrans

import "github.com/Lelio88/moria/internal/jeu"

// Tuile dit ce que représente une case de la carte, pour un affichage qui dessine la carte
// en images (la fenêtre) au lieu de caractères. Le terminal l'ignore.
//
// Choix non évident : l'étiquette est posée par les écrans au moment où ils choisissent le
// caractère (dessinerCarte), jamais recalculée par l'affichage. Elle suit donc exactement ce
// que voit le joueur de l'original : apparence d'un monstre (déguisement de Sauron,
// illusion), hallucination, carte révélée, case jamais vue. Le caractère ne suffirait pas :
// « L » est le Loup comme Carcharoth, « D » le Dragon comme Glaurung.
//
// Invariant : une case hors de la carte (messages, barre d'état, autres écrans) porte la
// tuile zéro (TuileAucune) ; une case de carte jamais vue aussi.
type Tuile struct {
	Genre GenreTuile
	// Code : Terrain* pour un terrain, espèce affichée (1..35) pour un monstre,
	// jeu.Categorie pour un objet (CatOr = 0 … CatAmulette = 8), Joueur* pour le joueur.
	Code int
}

// GenreTuile est la famille d'une tuile.
type GenreTuile uint8

// Familles de tuiles.
const (
	TuileAucune  GenreTuile = iota // texte, ou case de carte jamais vue
	TuileTerrain                   // sol vu, mur, escalier, eau, magasin, trappe, piège
	TuileMonstre
	TuileObjet
	TuileJoueur
)

// Aspects du joueur (Tuile.Code d'une TuileJoueur).
const (
	JoueurNormal = iota
	JoueurGazeux // forme gazeuse : « ~ » dans l'original
)

// Terrains tels que l'affichage les dessine (Tuile.Code d'une TuileTerrain). Les affichages
// n'importent pas le cœur : les écrans traduisent jeu.Case en l'une de ces valeurs.
const (
	TerrainSol = iota // sol vu, et aussi trappe ou piège encore cachés
	TerrainMur        // segments, piliers et coins : un seul mur
	TerrainEscalier
	TerrainEau
	TerrainMagasin
	TerrainTrappe
	TerrainPiege
	NbTerrains
)

// tuileTerrain traduit un terrain du cœur. Une trappe ou un piège cachés sont du sol : la
// tuile ne doit rien révéler que le caractère de l'original ne montre pas.
func tuileTerrain(c jeu.Case) Tuile {
	t := Tuile{Genre: TuileTerrain, Code: TerrainSol}
	switch {
	case c.EstMur() || c.EstCoin():
		t.Code = TerrainMur
	case c == jeu.Escalier:
		t.Code = TerrainEscalier
	case c == jeu.Eau:
		t.Code = TerrainEau
	case c == jeu.Magasin:
		t.Code = TerrainMagasin
	case c == jeu.Trappe:
		t.Code = TerrainTrappe
	case c == jeu.Piege:
		t.Code = TerrainPiege
	}
	return t
}
