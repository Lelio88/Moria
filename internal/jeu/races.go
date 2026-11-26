package jeu

// Races et classes du remaster (docs/regles/08-races-classes.md). Le jeu d'origine n'en a
// pas : une création sans race ni classe (RaceAucune, ClasseAucune) est le mode Origine,
// exact à l'original, sans un tirage au hasard de plus. Avec une race et une classe, le
// héros reçoit leurs modificateurs de caractéristiques, l'équipement de départ de sa classe
// (arme en main) et deux talents, un de race et un de classe.
//
// Invariants :
//   - race et classe vont ensemble : toutes deux nulles (Origine) ou toutes deux choisies ;
//   - un talent ne tire au hasard que pour le héros qui l'a : une partie Origine rejoue
//     l'original graine pour graine ;
//   - les caractéristiques restent dans 3..18 après modificateurs, les PV au moins à 1.

// Race du héros.
type Race int

// Races (0 : aucune, mode Origine).
const (
	RaceAucune Race = iota
	RaceHumain
	RaceNain
	RaceElfe
	RaceHobbit
	NbRaces = int(RaceHobbit)
)

// Classe du héros.
type Classe int

// Classes (0 : aucune, mode Origine).
const (
	ClasseAucune Classe = iota
	ClasseGuerrier
	ClasseRodeur
	ClasseMage
	ClasseVoleur
	NbClasses = int(ClasseVoleur)
)

// Réglage des talents (fiche 08).
const (
	bonusVueElfe       = 3    // Nyctalope : portée de vue
	pourcentXPHumain   = 15   // Ambitieux : expérience gagnée en plus
	bonusDegatsGuerrie = 1    // Bras solide : dégâts au corps à corps
	bonusTirRodeur     = 0.15 // Tir précis : chance de toucher en lançant
	economieMage       = 3    // Économie de la magie : une charge épargnée sur economieMage
	distanceDiscretion = 6    // Discrétion : au-delà, un monstre peut perdre la trace
	flechesRodeur      = 10
	orVoleur           = 50
	chargesMage        = 6
	ArmeDague          = 2
	armureCuir         = 1
)

// Modificateurs : Force, Dextérité, Intelligence, PV.
type modificateurs struct{ force, dex, intel, pv int }

var modsRaces = [NbRaces + 1]modificateurs{
	RaceNain:   {force: 2, dex: -2, pv: 3},
	RaceElfe:   {force: -2, dex: 2, intel: 1, pv: -2},
	RaceHobbit: {force: -3, dex: 3},
}

var modsClasses = [NbClasses + 1]modificateurs{
	ClasseGuerrier: {force: 2},
	ClasseRodeur:   {dex: 2},
	ClasseMage:     {intel: 3, pv: -2},
	ClasseVoleur:   {dex: 2},
}

// Remaster : la création choisit une race et une classe (hors mode Origine).
func (c Creation) Remaster() bool { return c.Race != RaceAucune }

func (c Creation) raceEtClasseValides() bool {
	if c.Race == RaceAucune || c.Classe == ClasseAucune {
		return c.Race == RaceAucune && c.Classe == ClasseAucune
	}
	return c.Race > 0 && int(c.Race) <= NbRaces && c.Classe > 0 && int(c.Classe) <= NbClasses
}

// appliquerRaceEtClasse ajoute les modificateurs au héros neuf.
func (j *Joueur) appliquerRaceEtClasse(r Race, c Classe) {
	j.Race, j.Classe = r, c
	if r == RaceAucune {
		return
	}
	borne := func(v int) int { return min(max(v, minCaracteristique), maxCaracteristique) }
	for _, m := range []modificateurs{modsRaces[r], modsClasses[c]} {
		j.Force = borne(j.Force + m.force)
		j.Dex = borne(j.Dex + m.dex)
		j.Int = borne(j.Int + m.intel)
		j.PVMax = max(j.PVMax+m.pv, 1)
	}
	j.ForceMax, j.PV = j.Force, j.PVMax
}

// equipementDeClasse complète le kit d'origine selon la classe : arme en main, armure,
// flèches, baguette, or.
func (p *Partie) equipementDeClasse() {
	j := &p.Joueur
	eq := &p.equipement
	arc := p.sac[1]
	brandir := func(o *Objet) { eq.Arme, j.ClasseArme = o, classeArme(o) }
	switch j.Classe {
	case ClasseGuerrier:
		epee := &Objet{Categorie: CatArme, Type: ArmeEpee, Quantite: 1, Connu: true, Poids: poidsObjet(CatArme, ArmeEpee)}
		cuir := &Objet{Categorie: CatArmure, Type: armureCuir, Quantite: 1, Connu: true, Poids: poidsObjet(CatArmure, armureCuir)}
		p.ranger(epee)
		p.ranger(cuir)
		brandir(epee)
		eq.Armure = cuir
		p.recalculerCA()
	case ClasseRodeur:
		p.sac[2].Quantite += flechesRodeur
		brandir(arc)
	case ClasseMage:
		p.ranger(&Objet{Categorie: CatBaguette, Type: bagCombat, Quantite: 1, Valeur: chargesMage,
			Poids: poidsObjet(CatBaguette, bagCombat)})
		p.ident.identifie[CatBaguette][bagCombat] = true
		brandir(arc)
	case ClasseVoleur:
		dague := &Objet{Categorie: CatArme, Type: ArmeDague, Quantite: 1, Connu: true, Poids: poidsObjet(CatArme, ArmeDague)}
		p.ranger(dague)
		brandir(dague)
		j.Or += orVoleur
	}
}

// race et classe du héros (talents).
func (p *Partie) estRace(r Race) bool     { return p.Joueur.Race == r }
func (p *Partie) estClasse(c Classe) bool { return p.Joueur.Classe == c }

// talentNain : Œil de mineur, les pièges et trappes cachés des cases voisines se révèlent.
func (p *Partie) talentNain() {
	if !p.estRace(RaceNain) {
		return
	}
	pos := p.Joueur.Position
	carte := &p.Etage().Carte
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			q := Position{Y: pos.Y + dy, X: pos.X + dx}
			if !DansLaCarte(q) {
				continue
			}
			switch carte.A(q) {
			case TrappeCachee:
				carte.Poser(q, Trappe)
			case PiegeCache:
				carte.Poser(q, Piege)
			}
		}
	}
}

// bonusXPHumain : Ambitieux, 15 % d'expérience en plus, les fractions gardées d'un gain à
// l'autre.
func (p *Partie) bonusXPHumain(xp int) int {
	if !p.estRace(RaceHumain) || xp <= 0 {
		return 0
	}
	p.resteXPHumain += xp * pourcentXPHumain
	bonus := p.resteXPHumain / 100
	p.resteXPHumain %= 100
	return bonus
}

// chargeEpargnee : Économie de la magie, une chance sur trois de ne pas user la charge.
func (p *Partie) chargeEpargnee() bool {
	return p.estClasse(ClasseMage) && p.g.Intn(economieMage) == 0
}

// perdLaTrace : Discrétion, un monstre éloigné du Voleur erre une fois sur deux.
func (p *Partie) perdLaTrace(m *Monstre) bool {
	if !p.estClasse(ClasseVoleur) {
		return false
	}
	j := p.Joueur.Position
	if max(abs(j.Y-m.Position.Y), abs(j.X-m.Position.X)) <= distanceDiscretion {
		return false
	}
	return p.g.Intn(2) == 0
}
