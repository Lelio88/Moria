package jeu

// Effet est un effet temporaire du joueur : un drapeau et un compteur décrémenté à chaque
// tour (ds:B8EC + i et ds:B8F9 + 2i, regles/03 §4).
type Effet int

// Les treize effets de l'original, dans l'ordre de leurs indices.
const (
	EffetAccelere Effet = iota
	EffetAveugle
	EffetAmnesique
	EffetConfus
	EffetHallucine
	EffetLevitation
	EffetDesoriente
	EffetPasseMuraille
	EffetSoif // toujours actif : le compteur est l'hydratation, à 0 mort de soif
	EffetInvisible
	EffetGazeux
	EffetProtege
	EffetExtralucide
	nbEffets
)

// Valeurs de départ du personnage (regles/02 §2).
const (
	pvDepart           = 12
	nourritureDepart   = 1000
	soifDepart         = 3000
	regenDepart        = 5
	doigtsDepart       = 4
	pointsCreation     = 44
	forceStandard      = 16
	dexStandard        = 14
	minCaracteristique = 3
	maxCaracteristique = 18
)

// Réserves de départ en nourriture et en eau : l'échelle des jauges d'un affichage.
const (
	NourritureDepart = nourritureDepart
	SoifDepart       = soifDepart
)

// Joueur est l'état du héros. Les champs reprennent les variables de l'original (adresses
// dans regles/02 §1).
type Joueur struct {
	Nom             string
	Position        Position
	PV, PVMax       int
	Force, ForceMax int
	Dex, Int        int
	CAArmure        int // CA de l'armure de corps
	CAHeaume        int
	ClasseArme      int
	Cape            int // +N de la cape elfique portée
	XP, NiveauXP    int
	Or              int
	Nourriture      int
	Doigts          int
	compteRegen     int
	effets          [nbEffets]bool
	compteurs       [nbEffets]int
	paralysie       int // tours restants sans commande (ds:B91A), 0 = libre
	ralenti         int // tours restants de ralentissement (ds:B91C)
	TenuParHuorn    bool
	Race            Race   // RaceAucune en mode Origine
	Classe          Classe // ClasseAucune en mode Origine
}

// CA est la classe d'armure affichée (ds:B880 = armure + heaume).
func (j *Joueur) CA() int { return j.CAArmure + j.CAHeaume }

// Soif est l'hydratation restante (compteur de l'effet 8).
func (j *Joueur) Soif() int { return j.compteurs[EffetSoif] }

// A dit si l'effet est actif.
func (j *Joueur) A(e Effet) bool { return j.effets[e] }

// Paralyse dit si le joueur passe ses tours sans commande.
func (j *Joueur) Paralyse() bool { return j.paralysie > 0 }

// Ralenti dit si les monstres jouent deux fois par tour.
func (j *Joueur) Ralenti() bool { return j.ralenti > 0 }

func (j *Joueur) activer(e Effet, tours int) {
	j.effets[e] = true
	j.compteurs[e] = tours
}

// Creation décrit le choix du joueur à la création (regles/02 §2).
type Creation struct {
	Nom string
	// Standard donne Force 16, Dextérité 14, Intelligence 14.
	Standard bool
	// Force et Dex sont saisies hors personnage standard ; l'intelligence reçoit le reste
	// des 44 points.
	Force, Dex int
	// Difficulte : leviers du remaster ; la valeur zéro donne le jeu d'origine.
	Difficulte Difficulte
	// Race et Classe (races.go) : toutes deux nulles pour le mode Origine.
	Race   Race
	Classe Classe
	// Usure : l'équipement s'use (usure.go) ; ignorée hors du remaster.
	Usure bool
}

// Caracteristiques renvoie Force, Dextérité et Intelligence de la création.
func (c Creation) Caracteristiques() (force, dex, intel int) {
	if c.Standard {
		return forceStandard, dexStandard, pointsCreation - forceStandard - dexStandard
	}
	return c.Force, c.Dex, pointsCreation - c.Force - c.Dex
}

// Valide dit si la répartition est acceptable. Correction de regles/02 B3 et regles/05
// B13 : l'original ne contrôlait rien (Int négative, héros fou au premier tour) ; chaque
// caractéristique doit être entre 3 et 18.
func (c Creation) Valide() bool {
	if !c.raceEtClasseValides() {
		return false
	}
	f, d, i := c.Caracteristiques()
	for _, v := range []int{f, d, i} {
		if v < minCaracteristique || v > maxCaracteristique {
			return false
		}
	}
	return true
}

// nouveauJoueur reproduit 0x447B (hors inventaire, posé par la partie).
func nouveauJoueur(c Creation) Joueur {
	f, d, i := c.Caracteristiques()
	j := Joueur{
		Nom: c.Nom, PV: pvDepart, PVMax: pvDepart,
		Force: f, ForceMax: f, Dex: d, Int: i,
		NiveauXP: 1, Nourriture: nourritureDepart,
		Doigts: doigtsDepart, compteRegen: regenDepart,
	}
	j.activer(EffetSoif, soifDepart)
	j.appliquerRaceEtClasse(c.Race, c.Classe)
	return j
}
