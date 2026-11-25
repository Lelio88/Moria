package jeu

// NbEspeces est le nombre d'espèces de monstres de l'original (28 ordinaires, 7 uniques).
const NbEspeces = 35

// Numéros d'espèces utilisés par les règles (index de especes, regles/04 §1.2).
const (
	EspeceAir        = 1
	EspeceFee        = 9
	EspeceOeil       = 8
	EspeceHuorn      = 12
	EspeceVoleur     = 26
	EspeceCarcharoth = 29
	EspeceGlaurung   = 30
	EspeceUngoliant  = 31
	EspeceSaroumane  = 32
	EspeceGuetteur   = 33
	EspeceSauron     = 34
	EspeceMorgoth    = 35
	// derniereOrdinaire est la dernière espèce tirée par les apparitions (0x3544).
	derniereOrdinaire = 28
)

// Espece est la fiche d'un monstre dans MORIA4.DON (regles/04 §1.1). Les noms sont dans
// internal/langue (clé « monstre.N »).
type Espece struct {
	Symbole        rune
	PV             int // PV initiaux
	Defense        int // esquive, retranchée au toucher du joueur
	Niveau         int // attaque et défense
	NbDes, Faces   int // dégâts NbDes d Faces
	XPFiche        int // jamais utilisée : l'XP vient de la formule 0x1d47
	DeAttaque      int // bonus aléatoire de toucher
	Creuse         int // creusement des murs (≥ 9 pour réussir)
	ChanceObjet    int // porte un objet si Random(ChanceObjet) = 0
	CategorieObjet int
	PasseMuraille  int // traverse un mur si Random(PasseMuraille+1) = 6
	Invisible      bool
	Endormi        bool
	Unique         bool
	Frequence      [NiveauMax + 1]int // % par passage de génération, par niveau
}

// FicheEspece renvoie la fiche de l'espèce i (1..35).
func FicheEspece(i int) Espece {
	return especes[i]
}
