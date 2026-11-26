package ecrans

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
	// Code : jeu.Case pour un terrain, espèce affichée (1..35) pour un monstre,
	// jeu.Categorie pour un objet, JoueurNormal ou JoueurGazeux pour le joueur.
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
