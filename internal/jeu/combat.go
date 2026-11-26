package jeu

import "math"

// Messages et constantes du combat (regles/02 §3 et §5, regles/04 §5).
const (
	msgFrappez         = 185
	msgManquez         = 188
	msgTapezAveugle    = 179
	msgLoupezAveugle   = 152
	msgTue             = 181
	msgSauron          = 147
	msgBienvenue       = 145
	msgMaladroit       = 50
	msgBrasAlourdi     = 199
	msgAffaibliCombat  = 149
	msgPlusBete        = 205
	msgVolonte         = 62
	msgTranspercee     = 73
	msgTaxe            = 151
	msgTaxeAveugle     = 150
	msgVole            = 420
	msgRouille         = 148
	msgRouilleEvitee   = 65
	armeDague          = 2
	armeEpeeElfique    = 9
	armeDagueElfique   = 13
	armeEpeeGlace      = 14
	bonusElfique       = 3
	forceMaxDegats     = 25
	amuletteVulnerab   = 8
	amuletteAntimagie  = 9
	amuletteExperience = 10
	anneauAntiFeu      = 13
	anneauProtegeArm   = 1
	parcheminProtect   = 8 // malus au toucher du parchemin de protection
	pertesIntSauron    = 5
)

// attaquer reproduit « moi_tape_mstr » (0x8573) : le joueur frappe le monstre m.
func (p *Partie) attaquer(m *Monstre) {
	j := &p.Joueur
	eq := &p.equipement
	ench, typeArme := 0, 0                         // correction de regles/02 B4 : à mains nues, ni enchantement ni type
	if arme := p.enService(eq.Arme); arme != nil { // brisée, l'arme frappe comme le poing
		ench, typeArme = arme.Valeur, arme.Type
	}
	t := p.g.Intn(p.dexteriteDeCombat()) + j.NiveauXP + ench - m.Niveau - m.Defense + 1
	if typeArme == armeEpeeElfique || typeArme == armeDagueElfique {
		t += bonusElfique
	}
	if t <= 0 {
		p.evenement(Evenement{Type: EvRate, Vers: m.Position, Monstre: true, Apparence: m.Apparence})
		if j.A(EffetAveugle) {
			p.msg(msgLoupezAveugle)
		} else {
			p.messageMonstre(msgManquez, m)
		}
		return
	}
	m.Endormi = false
	p.demasquer(m)
	p.user(eq.Arme, 1)
	if j.A(EffetAveugle) {
		p.msg(msgTapezAveugle)
	} else {
		p.messageMonstre(msgFrappez, m)
	}
	d := p.degatsDuJoueur()
	d = p.coupSpecial(m, d, ench, typeArme)
	if p.fin != nil || !p.vivant(m) {
		return
	}
	m.PV -= d
	p.evenement(Evenement{Type: EvCoup, Vers: m.Position, Valeur: d, Monstre: true, Apparence: m.Apparence})
	if typeArme == ArmeEpeeVampire && p.g.Intn(4) == 0 {
		j.PV = min(j.PV+d/2, j.PVMax)
	}
	if m.PV <= 0 {
		p.tuer(m, true)
		return
	}
	switch m.Espece {
	case EspeceUngoliant, EspeceMorgoth:
		m.Minuterie = 1
	}
	if m.estFixe() {
		m.Fuite = true
	}
}

// dexteriteDeCombat : la dextérité, gantelets compris. Correction de regles/04 B2 : jamais
// moins de 1 (une dextérité négative donnait un toucher presque sûr).
func (p *Partie) dexteriteDeCombat() int {
	d := max(p.Joueur.Dex, 1)
	if g := p.enService(p.equipement.Gantelets); g != nil {
		switch g.Type {
		case ArmureGantDex:
			d += 2
		case ArmureGantMaladr:
			d = max(d-4, 1)
		}
	}
	return d
}

func (p *Partie) degatsDuJoueur() int {
	j := &p.Joueur
	f := min(j.Force, forceMaxDegats)
	if g := p.enService(p.equipement.Gantelets); g != nil && g.Type == ArmureGantForce {
		f += 2
	}
	classe := j.ClasseArme
	if p.HorsDUsage(p.equipement.Arme) {
		classe = 0
	}
	d := 0
	if classe >= 0 {
		d = p.g.Intn(j.NiveauXP*f/10+classe+1) + 1
	}
	d += p.sommeAnneaux(anneauDegats)
	if p.estClasse(ClasseGuerrier) {
		d += bonusDegatsGuerrie
	}
	if d < 0 {
		d = 1
	}
	return d
}

// coupSpecial applique les règles propres à certains monstres frappés (0x877D..0x8C7E).
func (p *Partie) coupSpecial(m *Monstre, d, ench, typeArme int) int {
	j := &p.Joueur
	glace := typeArme == armeEpeeGlace
	switch {
	case m.Espece == EspeceMorgoth || m.Espece == EspeceUngoliant:
		j.effets[EffetAccelere] = false
		if ench < 5 {
			d = 2
		}
		if m.Espece == EspeceMorgoth && m.Fuite && (typeArme == armeDague || typeArme == armeDagueElfique) && m.Objet != nil {
			p.lacherPres(m.Objet, j.Position)
			m.Objet = nil
		}
	case m.Espece == EspeceSauron:
		if m.PV < 40 && m.Objet != nil && m.Objet.Categorie == CatAnneau && m.Objet.Type == AnneauUnique {
			m.Invisible = true
			m.Position = p.Etage().PositionLibre(p.g, p.occupee)
		}
		if ench < 3 {
			d = 1
		}
		if glace { // correction de regles/04 B10 : la branche de l'épée de glace était morte
			d *= 2
		}
	case m.Espece == EspeceSaroumane:
		if p.g.Reel() < 0.3-float64(j.Cape+p.antimagie())/20 {
			p.sortDeSaroumane(m)
			if ench < 4 {
				d = 1
			}
		}
	case m.Symbole == 'H' && typeArme == armeHache:
		d *= 2
	case m.Symbole == 'B' && glace:
		d *= 2
	case m.Symbole == 's' && ench < 4:
		d = 1
	case m.Symbole == 'D' || m.Symbole == 'Æ':
		if glace {
			d *= 2
		}
		p.souffle(m)
	}
	return d
}

func (p *Partie) antimagie() int {
	if p.porteAmulette(amuletteAntimagie) {
		return 1
	}
	return 0
}

// sortDeSaroumane : blessé, il invoque et fuit ; sinon il jette un sort (Random(5)).
func (p *Partie) sortDeSaroumane(m *Monstre) {
	j := &p.Joueur
	g := p.g
	if m.PV < 25 {
		for k := 0; k < 4; k++ {
			p.invoquer()
		}
		m.Position = p.Etage().PositionLibre(g, p.occupee)
		return
	}
	switch g.Intn(5) {
	case 0:
		j.activer(EffetConfus, 5+g.Intn(11))
	case 1:
		j.ralenti = 5 + g.Intn(6)
	case 2:
		j.activer(EffetDesoriente, 10+g.Intn(10))
	case 3:
		j.activer(EffetAveugle, 5+g.Intn(6))
	case 4:
		j.activer(EffetAmnesique, 12+g.Intn(12))
		p.Etage().vu = [Hauteur + 1][Largeur + 1]bool{}
	}
}

// souffle : le dragon frappé riposte par le feu si Reel > (cape + antimagie)/20 + 0,7.
func (p *Partie) souffle(m *Monstre) {
	j := &p.Joueur
	if p.g.Reel() <= float64(j.Cape+p.antimagie())/20+0.7 {
		return
	}
	d := 0
	for k := 0; k < m.NbDes; k++ {
		d += 1 + p.g.Intn(max(m.Faces, 1))
	}
	if p.porteAnneau(anneauAntiFeu) {
		d = d/3 + 1
	}
	pertes := p.diff.degats(d)
	j.PV -= pertes
	p.evenement(Evenement{Type: EvSouffle, De: m.Position, Valeur: pertes, Monstre: true, Apparence: m.Apparence})
	if j.PV < 1 {
		p.mourirSousLesCoups(m)
		return
	}
	p.bruler()
}

// bruler reproduit 0x7DAB : chaque potion ou parchemin du sac brûle avec 1 chance sur 20.
func (p *Partie) bruler() {
	for _, o := range append([]*Objet(nil), p.sac...) {
		if (o.Categorie == CatPotion || o.Categorie == CatParchemin) && p.g.Intn(20) == 0 {
			p.consommer(o)
		}
	}
}

// demasquer reproduit 0x7D66 : Sauron se révèle ; la vue de son vrai visage coûte 5
// d'intelligence, sauf si l'on est aveugle ou que l'on hallucine.
func (p *Partie) demasquer(m *Monstre) {
	if m.Espece != EspeceSauron || m.Apparence == EspeceSauron {
		return
	}
	m.Apparence, m.SymboleVu = m.Espece, m.Symbole
	j := &p.Joueur
	if j.A(EffetAveugle) || j.A(EffetHallucine) {
		return
	}
	p.msg(msgSauron)
	j.Int -= pertesIntSauron
}

// attaqueDuMonstre reproduit « mstr_tape_moi » (0x7EBC).
func (p *Partie) attaqueDuMonstre(m *Monstre) {
	j := &p.Joueur
	t := p.g.Intn(max(m.DeAttaque, 1)) + m.Niveau - j.NiveauXP - j.CA() + 1
	if j.A(EffetProtege) {
		t -= parcheminProtect
	}
	t -= p.sommeAnneaux(anneauProtection)
	if p.porteAmulette(amuletteVulnerab) {
		t += p.g.Intn(5) + 1
	}
	p.nomDuFrappeur(m)
	if t <= 0 {
		p.evenement(Evenement{Type: EvEsquive, De: m.Position, Monstre: true, Apparence: m.Apparence})
		p.texte("combat.rate")
		return
	}
	p.demasquer(m)
	p.texte("combat.frappe")
	d := 0
	for k := 0; k < m.NbDes && m.Faces != 0; k++ {
		d += 1 + p.g.Intn(m.Faces)
	}
	pertes := p.diff.degats(d)
	j.PV -= pertes
	p.userArmures()
	p.evenement(Evenement{Type: EvTouche, De: m.Position, Valeur: pertes, Monstre: true, Apparence: m.Apparence})
	if j.PV < 1 {
		p.mourirSousLesCoups(m)
		return
	}
	p.effetDuCoup(m)
}

func (p *Partie) nomDuFrappeur(m *Monstre) {
	if p.Joueur.A(EffetAveugle) {
		p.texte("combat.ca")
		return
	}
	p.nommer(m)
}

// mourirSousLesCoups : un anneau de résurrection chargé ramène le joueur, sinon il meurt.
// Correction de regles/02 B5 et regles/04 B12 : on ne parcourt que les doigts existants,
// sans lire de doigt vide.
func (p *Partie) mourirSousLesCoups(m *Monstre) {
	j := &p.Joueur
	for k := 1; k <= j.Doigts; k++ {
		a := p.equipement.Anneaux[k]
		if a == nil || a.Type != anneauResurrection || a.Valeur <= 0 {
			continue
		}
		j.PVMax = max(j.PVMax-5-p.g.Intn(6), 1)
		j.PV = j.PVMax
		j.ForceMax -= 2
		j.Force -= 2
		j.Int--
		a.Valeur--
		return
	}
	p.terminer(Cause(m.Espece))
}

// effetDuCoup applique le pouvoir du monstre qui a touché (regles/04 §5.1).
func (p *Partie) effetDuCoup(m *Monstre) {
	j := &p.Joueur
	g := p.g
	switch m.Symbole {
	case 'Ω', 'Φ':
		j.effets[EffetAccelere] = false
	case 'M':
		p.rouiller()
	case '£':
		if g.Reel() > 0.85 {
			j.Dex = max(j.Dex-1, 1) // correction de regles/04 B5 : plancher
			p.msg(msgBrasAlourdi)
		}
	case 'G', 'N':
		seuil := 0.5
		if m.Symbole == 'N' {
			seuil = 0.1
		}
		if g.Reel() <= seuil && (!p.porteAnneau(anneauConserveForce) || g.Reel() <= 0.1) {
			j.Force--
			p.msg(msgAffaibliCombat)
			if j.Force < 0 {
				p.terminer(CauseEpuisement)
			}
		}
	case '₧':
		if g.Reel() > 0.96 {
			j.Int--
			p.msg(msgPlusBete)
			if j.Int < 1 {
				p.terminer(CauseFolie)
			}
		}
	case 's':
		if g.Reel() > 0.7 {
			j.XP = max(j.XP-10-g.Intn(10), 0) // correction de regles/02 B11 : jamais négative
			if j.XP < paliersExperience[j.NiveauXP-1] {
				p.perdreNiveau()
			}
		}
	case 'E':
		if r := g.Intn(5); r <= 3 {
			m.Endormi, m.Fuite = true, false
			if r == 3 {
				p.msg(msgVolonte)
				j.paralysie = 100 + g.Intn(50)
			} else {
				p.msg(msgTranspercee)
				j.paralysie = 15 + g.Intn(5)
			}
		}
	case 'H':
		j.TenuParHuorn = true
	case 'F':
		p.volDeLaFee(m)
	case 'V':
		p.volDuVoleur(m)
	}
}

// volDeLaFee : la Fée prend un objet (la Mithril portée de préférence) et disparaît.
func (p *Partie) volDeLaFee(m *Monstre) {
	if len(p.sac) == 0 {
		return
	}
	var pris *Objet
	if a := p.equipement.Armure; a != nil && a.Type == armureMithril && !a.Malefice && p.g.Reel() > 0.65 {
		pris = a
	}
	for k := 0; pris == nil && k < 10; k++ {
		o := p.objetDeRang(p.g.Intn(p.nombreObjetsDetailles()) + 1)
		if p.retirable(o) {
			pris = o
		}
	}
	if pris == nil {
		return
	}
	p.desequiper(pris)
	if p.Joueur.A(EffetAveugle) {
		p.texte("vol.quelquun")
	} else {
		p.texte("vol.elle")
	}
	p.msg(msgVole)
	p.texte("espace")
	p.designer(pris)
	p.texte("vol.exclamation")
	p.consommer(pris)
	p.Etage().retirerMonstre(m)
}

const armureMithril = 6

// nombreObjetsDetailles compte les unités du sac, flèches comprises une à une (la Fée tire
// un rang en quantités, regles/04 §5.1).
func (p *Partie) nombreObjetsDetailles() int {
	n := 0
	for _, o := range p.sac {
		n += o.Quantite
	}
	return max(n, 1)
}

func (p *Partie) objetDeRang(r int) *Objet {
	for _, o := range p.sac {
		if r <= o.Quantite {
			return o
		}
		r -= o.Quantite
	}
	return p.sac[len(p.sac)-1]
}

// volDuVoleur : il prend (15 + R(11)) × niveau pièces d'or et disparaît avec.
func (p *Partie) volDuVoleur(m *Monstre) {
	j := &p.Joueur
	s := min((15+p.g.Intn(11))*p.Courant, j.Or)
	j.Or -= s
	if s == 0 {
		return
	}
	if j.A(EffetAveugle) {
		p.msg(msgTaxeAveugle)
	} else {
		p.msg(msgTaxe)
	}
	p.texte("vol.votre_or")
	p.Etage().retirerMonstre(m)
}

// tuer reproduit 0x79EA. avecXP : le joueur a tué (sinon noyade, disparition, mur).
func (p *Partie) tuer(m *Monstre, avecXP bool) {
	e := p.Etage()
	e.retirerMonstre(m)
	if !avecXP {
		return
	}
	p.evenement(Evenement{Type: EvMort, Vers: m.Position, Monstre: true, Apparence: m.Apparence})
	p.msg(msgTue)
	if p.Joueur.A(EffetAveugle) {
		p.texte("combat.ca_point")
	} else {
		p.nommer(m)
		p.texte("ponctuation.point")
	}
	pos := p.Joueur.Position
	if m.Objet != nil {
		p.lacherPres(m.Objet, pos)
	}
	switch m.Symbole {
	case 'V':
		p.lacherPres(p.creerObjet(CatOr, p.Courant), pos)
	case 'F':
		p.lacherPres(p.creerObjet(Categorie(1+p.g.Intn(5)), p.Courant), pos)
	case 'H':
		p.Joueur.TenuParHuorn = false
	}
	p.tues[m.Espece]++
	p.gagnerExperience(p.experienceDe(m))
}

// lacherPres reproduit 0x491D : la première case de sol libre en glissant vers le bas, la
// gauche, la droite puis le haut ; à défaut une case libre du niveau.
func (p *Partie) lacherPres(o *Objet, depuis Position) {
	e := p.Etage()
	o.Position = e.PositionLibre(p.g, func(q Position) bool { return e.objetEn(q) != nil })
	for _, d := range vecteurs[Bas:] {
		q := depuis
		for {
			q = Position{Y: q.Y + d.Y, X: q.X + d.X}
			c := e.Carte.A(q)
			if c.EstMur() || c.EstCoin() {
				break
			}
			if c == Sol && e.objetEn(q) == nil {
				o.Position = q
				e.Objets = append(e.Objets, o)
				return
			}
		}
	}
	e.Objets = append(e.Objets, o)
}

// experienceDe reproduit la formule 0x1D47 (regles/04 §5.4).
func (p *Partie) experienceDe(m *Monstre) int {
	j := &p.Joueur
	n := float64(j.NiveauXP)
	a := float64((j.NiveauXP + 2) / 2)
	b := float64(m.Niveau+m.Defense) / (n + 1 + float64(j.Dex))
	c := 2 * float64(especes[m.Espece].PV) / float64(j.NiveauXP*j.Force/10+8)
	d := float64((j.NiveauXP-1)/2+j.NiveauXP) / float64(m.Niveau+1+m.DeAttaque)
	e := float64(m.NbDes) * float64(m.Faces+1) / 2
	if e < 1 {
		e = 70
	}
	f := 7.5*(n-1) + 12
	l := math.Log(a) + 3*b*math.Log(math.Max(c, 1e-9)) - d*math.Log(f/e)
	l = math.Min(l, 10)
	xp := int(math.Round(math.Exp(l)))
	xp = max(xp, 1)
	if m.Creuse > 9 {
		xp += 10
	}
	if m.PasseMur > 6 {
		xp += 10
	}
	if containsRune("GH£MN₧s", m.Symbole) {
		xp += 10
	}
	switch m.Symbole {
	case 'F', 'V':
		xp = 20
	case 'D', 'Æ':
		xp += xp / 2
	case 'E':
		xp = 5
	}
	return max(xp/max(m.DiviseurXP, 1), 1)
}

// gagnerExperience reproduit 0x7B62. Corrections : regles/02 B2 et regles/04 B17 (le bonus de
// l'amulette n'est compté qu'une fois) ; regles/02 B1 (au niveau 14 le plafond reprend le
// dernier écart au lieu d'un palier lu hors des données).
func (p *Partie) gagnerExperience(xp int) {
	j := &p.Joueur
	xp += p.bonusXPHumain(xp)
	if p.porteAmulette(amuletteExperience) {
		p.cumulXP += float64(xp) / 5
	}
	bonus := int(p.cumulXP)
	xp += bonus
	p.cumulXP -= float64(bonus)
	niv := min(j.NiveauXP, len(paliersExperience)-1)
	if plafond := (paliersExperience[niv] - paliersExperience[niv-1]) / 2; xp > plafond {
		xp = plafond
	}
	j.XP = max(j.XP+xp, 0)
	if s, ok := PalierSuivant(j.NiveauXP); ok && j.XP >= s {
		p.gagnerNiveau()
	}
}

// gagnerNiveau reproduit 0x772E.
func (p *Partie) gagnerNiveau() {
	j := &p.Joueur
	if j.NiveauXP >= NiveauXPMax {
		return
	}
	j.NiveauXP++
	p.msg(msgBienvenue)
	p.texte("espace")
	p.nombre(j.NiveauXP)
	r1 := p.g.Intn(p.Courant) / 2
	r2 := p.g.Intn(j.NiveauXP)
	r3 := p.g.Intn(6)
	j.PVMax += 1 + (r3 + 1) + (r2 + 1) + r1
	j.PV = min(j.PV+1+p.g.Intn(j.NiveauXP+6+p.Courant), j.PVMax)
}

// perdreNiveau reproduit 0x77FE. Correction de regles/02 B12 : au niveau 1 rien n'est
// retiré, et les PV max restent d'au moins 1.
func (p *Partie) perdreNiveau() {
	j := &p.Joueur
	p.msg(msgMaladroit)
	if j.NiveauXP == 1 {
		return
	}
	j.NiveauXP--
	j.PVMax = max(j.PVMax-3-p.g.Intn(j.NiveauXP+6), 1)
	j.PV = min(j.PV, j.PVMax)
}

// rouiller reproduit 0x7849 : une armure de corps en métal (types 3 à 5) perd un point,
// sauf protection (qui ne cède qu'une fois sur sept environ).
func (p *Partie) rouiller() {
	a := p.equipement.Armure
	j := &p.Joueur
	if a == nil || a.Type < 3 || a.Type > 5 || j.CAArmure <= 1 {
		return
	}
	if (a.Protege || p.porteAnneau(anneauProtegeArm)) && p.g.Reel() <= 0.85 {
		p.msg(msgRouilleEvitee)
		return
	}
	j.CAArmure--
	a.Valeur--
	p.msg(msgRouille)
	p.user(a, usureRouille)
}

// invoquer reproduit 0x7923. Correction de regles/04 B4 et regles/01 B6 : seul le monstre
// créé par ce passage est amené près du joueur ; si rien n'apparaît, rien ne bouge.
func (p *Partie) invoquer() {
	e := p.Etage()
	avant := len(e.Monstres)
	p.apparitions()
	if len(e.Monstres) == avant {
		return
	}
	m := e.Monstres[0]
	m.Position = Position{}
	q := p.Joueur.Position
	for _, d := range vecteurs[Bas:] {
		v := Position{Y: q.Y + d.Y, X: q.X + d.X}
		if c := e.Carte.A(v); !c.EstMur() && !c.EstCoin() && !p.occupee(v) {
			m.Position = v
			return
		}
	}
	if q, ok := p.presDuJoueur(); ok {
		m.Position = q
		return
	}
	e.retirerMonstre(m)
}
