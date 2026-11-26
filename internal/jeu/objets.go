package jeu

// Categorie est la famille d'un objet (octet +0 de l'objet d'origine, regles/03 §1.1).
type Categorie int

// Catégories d'objets.
const (
	CatOr Categorie = iota
	CatNourriture
	CatPotion
	CatParchemin
	CatAnneau
	CatBaguette
	CatArmure // armures de corps, heaume, cape, gantelets
	CatArme
	CatAmulette // type 0 : le Silmaril
	nbCategories
)

// Types remarquables (1-based, ordre des noms de MORIA4.DON).
const (
	ArmeEpee           = 7
	ArmeArc            = 11
	ArmeFleche         = 12
	ArmeEpeeVampire    = 15
	ArmureHeaume       = 7
	ArmureCape         = 8
	ArmureGantDex      = 9
	ArmureGantMaladr   = 10
	ArmureGantForce    = 11
	AnneauUnique       = 6 // l'Anneau d'invisibilité, un seul par partie
	AmuletteSilmaril   = 0
	AmuletteAnnulation = 4
)

// glyphesObjets : symbole de chaque catégorie sur la carte (ds:B9C6).
var glyphesObjets = [nbCategories]rune{'$', ':', '¡', '?', '°', '/', '⌂', '=', '☼'}

// Objet est un objet du jeu, au sol ou dans le sac (enregistrement de 26 octets, §1.2).
type Objet struct {
	Categorie Categorie
	Type      int
	Quantite  int
	Position  Position
	Valeur    int // +N, charges, montant d'or, compte à rebours
	Poids     int
	Prix      int // valeur marchande d'une amulette
	Lot       int // lot des flèches ; gemme (1..10) d'une amulette
	Connu     bool
	Malefice  bool // ne s'ôte pas ; pour une amulette : valeur encore inconnue
	Protege   bool // armure protégée de la rouille
	Detecte   bool // montré par un parchemin de détection
	Usure     int  // usure accumulée (usure.go), 0 : neuf
}

// Glyphe renvoie le symbole de l'objet sur la carte.
func (o *Objet) Glyphe() rune { return glyphesObjets[o.Categorie] }

// EstFleche dit si l'objet est une flèche (les flèches d'un même lot s'empilent).
func (o *Objet) EstFleche() bool { return o.Categorie == CatArme && o.Type == ArmeFleche }

// EstSilmaril dit si l'objet est un Silmaril.
func (o *Objet) EstSilmaril() bool { return o.Categorie == CatAmulette && o.Type == AmuletteSilmaril }

// poidsObjet reproduit 0x260C.
func poidsObjet(c Categorie, t int) int {
	switch c {
	case CatOr:
		return 0
	case CatPotion, CatParchemin, CatAnneau:
		return 1
	case CatArmure:
		if t >= 1 && t <= 6 {
			return t/2 + 4
		}
		return 2
	case CatArme:
		switch t {
		case 1, 2, 11, 12, 13:
			return 2
		case 8, 10:
			return 5
		}
		return 4
	}
	return 2
}

// Seuils de la génération des objets (regles/03 §2).
const (
	seuilArmes        = 0.2
	seuilArmures      = 0.4
	seuilParchemins   = 0.6
	seuilPotions      = 0.7
	seuilAnneaux      = 0.9
	chanceVampirique  = 20
	chanceNegatif     = 0.5
	diviseurEnchant   = 15
	niveauParBonus    = 5
	finValeurAmulette = 0.75
)

// categorieFavorisee reproduit le premier tirage de 0x40C0.
func categorieFavorisee(r float64) Categorie {
	switch {
	case r < seuilArmes:
		return CatArme
	case r < seuilArmures:
		return CatArmure
	case r < seuilParchemins:
		return CatParchemin
	case r < seuilPotions:
		return CatPotion
	case r < seuilAnneaux:
		return CatAnneau
	}
	return CatBaguette
}

// genererObjets reproduit 0x40C0 : pour chaque catégorie, une base, un tirage et un bonus
// pour la catégorie favorisée ; chaque objet est posé sur une case libre.
func (p *Partie) genererObjets(e *Etage) {
	fav := categorieFavorisee(p.g.Reel())
	for c := CatOr; c < nbCategories; c++ {
		n := objetsParNiveau[0][c]
		if t := objetsParNiveau[1][c]; t > 0 {
			n += p.g.Intn(t)
		}
		if c == fav {
			n += p.g.Intn(objetsParNiveau[2][c]) + 1
		}
		for k := 0; k < n; k++ {
			o := p.creerObjet(c, e.Numero)
			o.Position = e.PositionLibre(p.g, func(q Position) bool { return e.objetEn(q) != nil })
			e.Objets = append(e.Objets, o)
		}
	}
}

// creerObjet reproduit 0x26CF : un objet neuf de la catégorie, au niveau donné.
func (p *Partie) creerObjet(c Categorie, niv int) *Objet {
	o := &Objet{Categorie: c, Quantite: 1}
	g := p.g
	switch c {
	case CatOr:
		o.Valeur = 7*niv + 25*g.Intn(niv+1) + g.Intn(5)
	case CatPotion, CatParchemin, CatBaguette, CatArmure, CatArme, CatAmulette:
		o.Type = p.tirerType(c)
	case CatAnneau:
		o.Type = p.tirerType(c)
		for o.Type == AnneauUnique && p.anneauUniqueCree {
			o.Type = p.tirerType(c)
		}
	}
	switch c {
	case CatArme:
		if o.Type == ArmeEpee && g.Intn(chanceVampirique) == 0 {
			o.Type = ArmeEpeeVampire
		}
		p.enchanter(o, niv, 2)
		if o.EstFleche() {
			p.lots++
			o.Lot = p.lots
			o.Quantite = 5 + g.Intn(10)
		}
	case CatArmure:
		p.enchanter(o, niv, 3)
		switch o.Type {
		case ArmureGantDex, ArmureGantForce:
			o.Valeur = 0
		case ArmureGantMaladr:
			o.Valeur = -1
		}
	case CatBaguette:
		a := chargesBaguette[o.Type]
		o.Valeur = a/2 + g.Intn(a/2) + 1
	case CatAnneau:
		p.chargerAnneau(o, niv)
	case CatAmulette:
		p.evaluerAmulette(o)
	}
	if c != CatOr && c != CatAmulette {
		o.Malefice = o.Valeur < 0 || (c == CatAnneau && (o.Type == anneauTeleportation || o.Type == anneauFaiblesse))
	}
	o.Poids = poidsObjet(c, o.Type)
	return o
}

// tirerType : r = R(100) + 1, cumul des chances jusqu'à r (chaque catégorie somme à 100).
func (p *Partie) tirerType(c Categorie) int {
	r := p.g.Intn(100) + 1
	cumul := 0
	for t := 1; t < len(poidsGeneration[c]); t++ {
		cumul += poidsGeneration[c][t]
		if cumul >= r {
			return t
		}
	}
	return len(poidsGeneration[c]) - 1
}

// enchanter : enchanté si Reel < (niv + k)/15, +N = niv div 5 + R(3), négatif une fois sur deux.
func (p *Partie) enchanter(o *Objet, niv, k int) {
	if p.g.Reel() >= float64(niv+k)/diviseurEnchant {
		return
	}
	o.Valeur = niv/niveauParBonus + p.g.Intn(3)
	if p.g.Reel() > chanceNegatif {
		o.Valeur = -o.Valeur
	}
}

// Anneaux dont la création fixe la valeur (regles/03 §2.2).
const (
	anneauDegats         = 4
	anneauProtection     = 7
	anneauIdentification = 8
	anneauRegeneration   = 9
	anneauMonstres       = 11
	anneauCoupeDoigt     = 12
	anneauResurrection   = 15
	anneauFaiblesse      = 19
)

func (p *Partie) chargerAnneau(o *Objet, niv int) {
	g := p.g
	signe := func(v int) int {
		if g.Reel() > chanceNegatif {
			return -v
		}
		return v
	}
	switch o.Type {
	case anneauDegats:
		o.Valeur = signe((niv+2)/5 + g.Intn(2))
	case anneauProtection, anneauRegeneration:
		o.Valeur = signe((niv+3)/6 + g.Intn(2))
	case AnneauUnique:
		o.Valeur = 40 + g.Intn(40)
		p.anneauUniqueCree = true
	case anneauIdentification, anneauResurrection:
		o.Valeur = 1
	case anneauTrappes, anneauFaiblesse:
		o.Valeur = 4 + g.Intn(4)
	case anneauMonstres:
		o.Valeur = 1
		if g.Reel() < 0.2 {
			o.Valeur = -1
		}
	case anneauLevitation:
		o.Valeur = 20 + g.Intn(40) + g.Intn(40)
	}
}

// evaluerAmulette fixe la valeur marchande, la gemme et le compte à rebours d'annulation.
func (p *Partie) evaluerAmulette(o *Objet) {
	g := p.g
	if o.Type == AmuletteAnnulation {
		o.Valeur = 10 + g.Intn(15)
	}
	for {
		o.Prix += 60 + g.Intn(200)
		if g.Intn(10) == 0 {
			o.Prix += 100
		}
		if g.Reel() > finValeurAmulette {
			break
		}
	}
	for _, m := range []struct{ chance, facteur int }{{20, 2}, {50, 3}, {100, 5}, {500, 10}} {
		if g.Intn(m.chance) == 0 {
			o.Prix *= m.facteur
		}
	}
	o.Lot = g.Intn(10) + 1
	o.Malefice = true
}

// objetEn renvoie l'objet posé en q, ou nil.
func (e *Etage) objetEn(q Position) *Objet {
	for _, o := range e.Objets {
		if o.Position == q {
			return o
		}
	}
	return nil
}

// ObjetEn renvoie l'objet posé en q sur le niveau courant (pour l'affichage), ou nil.
func (p *Partie) ObjetEn(q Position) *Objet { return p.Etage().objetEn(q) }

func (e *Etage) retirer(o *Objet) {
	for i, x := range e.Objets {
		if x == o {
			e.Objets = append(e.Objets[:i], e.Objets[i+1:]...)
			return
		}
	}
}
