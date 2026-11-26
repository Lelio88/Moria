package jeu

// Baguettes (0xB032, 0xAA1D), objets lancés (0xB8C7) et renommage (0x9A91), regles/03 §3.5,
// §4.4 et §5.

const (
	msgDirection      = 159
	msgRienDInteress  = 21
	msgGene           = 202
	msgRienLancer     = 83
	msgAtteint        = 189
	msgAtteintAveugle = 186 // correction de regles/02 B6 : l'original écrivait msg 187
	msgPasRenommer    = 64
	msgDejaIdentifie  = 119
)

// Types de baguettes (ordre de MORIA4.DON).
const (
	bagTeleportation = iota + 1
	bagTransmorphie
	bagDestruction
	bagCreerMurs
	bagRalentir
	bagAccelerer
	bagAffaiblir
	bagEffrayer
	bagSourcier
	bagInvoquerMonstre
	bagInvoquerObjet
	bagCombat
	bagComblerTrappes
	bagAssoupir
	bagParalyser
	bagInvisibilite
	bagCreerTrappes
	bagRenforcer
	bagCapricieuse
	bagIllusion
	bagPurifier
	bagAbsorber
)

// preparerBaguette : la direction est demandée avant tout contrôle (0xA85C).
func (p *Partie) preparerBaguette(o *Objet) { p.demanderDirection(o) }

// preparerLancer : l'objet sera lancé dans la direction demandée.
func (p *Partie) preparerLancer(o *Objet) { p.demanderDirection(o) }

func (p *Partie) demanderDirection(o *Objet) {
	p.objetDirige = o
	p.msg(msgDirection)
	p.attente = QuestionDirection
}

// diriger reçoit la direction pour la baguette ou l'objet lancé (0 : annulé).
func (p *Partie) diriger(d Direction) {
	o := p.objetDirige
	p.objetDirige = nil
	p.effacerLigne()
	if o == nil || d < Bas || d > Haut {
		return
	}
	if o.Categorie == CatBaguette && p.attenteCmd == CmdBaguette {
		p.utiliserBaguette(o, d)
		return
	}
	p.lancer(o, d)
}

// rayon reproduit 0xA91F : case par case depuis le joueur, jusqu'à la portée, un mur ou un
// monstre. Correction de regles/02 B7 : on ne recule d'une case que si l'arrêt est sur un mur.
func (p *Partie) rayon(d Direction, portee int) (Position, *Monstre) {
	q := p.Joueur.Position
	for k := 0; k < portee; k++ {
		s := Position{Y: q.Y + vecteurs[d].Y, X: q.X + vecteurs[d].X}
		if c := p.Etage().Carte.A(s); c.EstMur() || c.EstCoin() {
			return q, nil
		}
		q = s
		if m := p.monstreEn(q); m != nil {
			return q, m
		}
	}
	return q, nil
}

// utiliserBaguette reproduit 0xB032 : sans charge, rien ; sinon l'effet, puis une charge de
// moins dans tous les cas.
func (p *Partie) utiliserBaguette(o *Objet, d Direction) {
	if o.Valeur == 0 {
		p.msg(msgRienDInteress)
		return
	}
	pos := p.Joueur.Position
	voisin := Position{Y: pos.Y + vecteurs[d].Y, X: pos.X + vecteurs[d].X}
	if !p.effetSurCase(o.Type, voisin) {
		fin, m := p.rayon(d, porteeBaguette[o.Type])
		if fin != pos {
			p.evenement(Evenement{Type: EvProjectile, De: pos, Vers: fin, Valeur: ProjectileSort})
		}
		if m != nil {
			m.DiviseurXP++
			p.effetSurMonstre(o, m)
		}
	}
	switch {
	case p.chargeEpargnee():
	case o.Valeur > 0:
		o.Valeur--
	default:
		o.Valeur++
	}
}

// effetSurCase applique les baguettes qui agissent sur la case voisine ; faux pour les autres.
func (p *Partie) effetSurCase(t int, q Position) bool {
	e := p.Etage()
	c := e.Carte.A(q)
	switch t {
	case bagDestruction:
		if o := e.objetEn(q); o != nil {
			e.retirer(o)
		}
		if !(q.Y%2 == 1 && q.X%2 == 1) {
			p.abattre(q)
		}
	case bagCreerMurs:
		p.creerMur(q)
	case bagSourcier:
		if c == Sol && !p.occupee(q) {
			e.Carte.Poser(q, Eau)
		}
	case bagInvoquerMonstre:
		p.invoquer()
	case bagInvoquerObjet:
		if !c.EstMur() && !c.EstCoin() && e.objetEn(q) == nil {
			o := p.creerObjet(Categorie(p.g.Intn(5)+1), p.Courant)
			o.Position = q
			e.Objets = append(e.Objets, o)
		}
	case bagComblerTrappes:
		if c == Trappe || c == TrappeCachee {
			e.Carte.Poser(q, Sol)
		}
	case bagCreerTrappes:
		if c == Sol && !p.occupee(q) {
			e.Carte.Poser(q, TrappeCachee)
		}
	case bagPurifier:
		if c == Eau {
			e.EauEmpoisonnee = false
		}
	default:
		return false
	}
	return true
}

// creerMur reproduit 0xB155 (correction de regles/01 B12 : un pilier redevient ┼, et le
// cadre ne bouge pas). Un monstre non unique pris dans le mur meurt, sans XP.
func (p *Partie) creerMur(q Position) {
	e := p.Etage()
	if !DansLaCarte(q) || EstSurLeCadre(q) || e.Carte.A(q) == Escalier || (q.Y%2 == 0 && q.X%2 == 0) {
		return
	}
	if o := e.objetEn(q); o != nil {
		e.retirer(o)
	}
	switch {
	case q.Y%2 == 1 && q.X%2 == 1:
		e.Carte.Poser(q, Pilier)
	case q.Y%2 == 1:
		e.Carte.Poser(q, MurHorizontal)
	default:
		e.Carte.Poser(q, MurVertical)
	}
	if m := p.monstreEn(q); m != nil && !m.Unique {
		p.tuer(m, false)
	}
}

func (p *Partie) effetSurMonstre(o *Objet, m *Monstre) {
	j := &p.Joueur
	g := p.g
	switch o.Type {
	case bagTeleportation, bagInvisibilite:
		if o.Type == bagInvisibilite {
			m.Invisible = true // correction de regles/03 B9 : elle ne téléporte plus
			return
		}
		if m.Espece == EspeceMorgoth || m.Espece == EspeceSauron {
			return
		}
		if m.Symbole == 'H' {
			j.TenuParHuorn = false
		}
		m.Position = p.Etage().PositionLibre(g, p.occupee)
	case bagTransmorphie:
		if !m.Unique {
			p.transformer(m)
		}
	case bagRalentir:
		if m.Accelere {
			m.Accelere = false
		} else {
			m.Ralenti, m.Minuterie = true, p.duree(m, 10, 10, 5, 5)
		}
	case bagAccelerer:
		if m.Ralenti {
			m.Ralenti = false
		} else {
			m.Accelere, m.Minuterie = true, 10+g.Intn(10)
		}
	case bagAffaiblir:
		if m.Unique {
			m.PV = int(float64(m.PV)*0.7) + 1
		} else {
			m.PV = m.PV/5 + 1
		}
		j.PV = j.PV/2 + 1
	case bagEffrayer:
		if !m.Unique {
			m.Fuite = true
		}
	default:
		p.effetSurMonstreSuite(o, m)
	}
}

func (p *Partie) effetSurMonstreSuite(o *Objet, m *Monstre) {
	j := &p.Joueur
	g := p.g
	switch o.Type {
	case bagCombat:
		if m.Unique {
			m.PV -= g.Intn(11)
		} else {
			m.PV -= 10 + g.Intn(j.NiveauXP+m.Niveau)
		}
		if m.PV <= 0 { // correction de regles/04 B3 : mort à 0 PV comme en mêlée
			p.tuer(m, true)
		}
	case bagAssoupir:
		if !m.Unique {
			m.Endormi = true
		}
	case bagParalyser:
		m.Paralysie = p.duree(m, 10, 7, 2, 3)
	case bagRenforcer:
		m.PV += m.PV/2 + 1
		j.PV = j.PV/2 + 1
	case bagCapricieuse:
		if g.Intn(2) == 0 {
			if !m.Unique {
				m.PV = 1
			}
			j.PV = g.Intn(j.PVMax) + 1
		} else {
			m.PV = especes[m.Espece].PV
			j.PV = 1
		}
	case bagIllusion:
		i := p.especeOrdinaire()
		m.Apparence, m.SymboleVu = i, especes[i].Symbole
	case bagAbsorber:
		n := 1
		if !m.Unique {
			n = g.Intn(3) + 1
		} else {
			o.Valeur = 1 // tombe à 0 après la charge de ce coup
		}
		pv := n * (g.Intn(10) + 1)
		m.Niveau -= n
		m.PV -= pv
		j.PV = min(j.PV+pv, j.PVMax)
		if m.Niveau <= 0 || m.PV <= 0 {
			p.tuer(m, true)
		}
	}
}

func (p *Partie) duree(m *Monstre, base, tirage, baseUnique, tirageUnique int) int {
	if m.Unique {
		return baseUnique + p.g.Intn(tirageUnique)
	}
	return base + p.g.Intn(tirage)
}

func (p *Partie) especeOrdinaire() int {
	for {
		if i := p.g.Intn(NbEspeces) + 1; !especes[i].Unique {
			return i
		}
	}
}

// transformer : correction de regles/04 B7, toute la fiche de la nouvelle espèce est reprise.
func (p *Partie) transformer(m *Monstre) {
	n := p.creerMonstre(p.especeOrdinaire(), p.Courant)
	n.Position, n.DiviseurXP, n.Objet = m.Position, m.DiviseurXP, m.Objet
	*m = *n
}

// lancer reproduit 0xB8C7 (regles/02 §4). Corrections : regles/03 B12 (« Le monstre vous
// gêne ! » avant de déséquiper), regles/03 B1 (dégâts lus au bon rang de la table).
func (p *Partie) lancer(o *Objet, d Direction) {
	j := &p.Joueur
	portee := p.g.Intn(j.Force/4+1) + j.Force/4 + 1
	fin, m := p.rayon(d, portee)
	if m == nil {
		if fin == j.Position {
			p.msg(msgRienLancer)
			return
		}
		if !p.oter(o) {
			return
		}
		p.evenement(Evenement{Type: EvProjectile, De: j.Position, Vers: fin, Valeur: int(o.Categorie)})
		p.lacherUne(o, fin)
		return
	}
	dist := abs(fin.Y-j.Position.Y) + abs(fin.X-j.Position.X)
	if dist <= 1 && !m.Endormi && !m.rampant() {
		p.msg(msgGene)
		return
	}
	if !p.oter(o) {
		return
	}
	p.evenement(Evenement{Type: EvProjectile, De: j.Position, Vers: m.Position, Valeur: int(o.Categorie)})
	tir := float64(j.NiveauXP+j.Dex-m.Niveau-dist)/50 + 0.4
	if p.estClasse(ClasseRodeur) {
		tir += bonusTirRodeur
	}
	if p.g.Reel() >= tir {
		p.evenement(Evenement{Type: EvRate, Vers: m.Position, Monstre: true, Apparence: m.Apparence})
		if j.A(EffetAveugle) {
			p.msg(msgLoupezAveugle)
		} else {
			p.messageMonstre(msgManquez, m)
		}
		p.lacherUne(o, m.Position)
		return
	}
	m.Endormi = false
	if j.A(EffetAveugle) {
		p.msg(msgAtteintAveugle)
	} else {
		p.messageMonstre(msgAtteint, m)
	}
	blessure := p.degatsLances(o)
	m.PV -= blessure
	p.evenement(Evenement{Type: EvCoup, Vers: m.Position, Valeur: blessure, Monstre: true, Apparence: m.Apparence})
	p.retirerUne(o)
	if m.PV <= 0 {
		p.tuer(m, true)
	}
}

func (p *Partie) degatsLances(o *Objet) int {
	arc := p.enService(p.equipement.Arme)
	switch {
	case o.EstFleche() && arc != nil && arc.Type == ArmeArc:
		p.user(arc, 1)
		return 6 + p.g.Intn(7) + o.Valeur + arc.Valeur
	case o.Categorie == CatArme:
		return degatsLances[o.Type]
	case o.Categorie == CatArmure:
		return o.Valeur + caArmure[o.Type]
	}
	return 1
}

// retirerUne ôte une seule unité du sac, flèche comprise (0x15D3 avec tout = faux).
func (p *Partie) retirerUne(o *Objet) {
	if o.Quantite > 1 {
		o.Quantite--
		return
	}
	p.consommer(o)
}

// lacherUne pose une unité de o en q (ou sur la case libre la plus proche).
func (p *Partie) lacherUne(o *Objet, q Position) {
	pose := o
	if o.Quantite > 1 {
		copie := *o
		copie.Quantite = 1
		pose = &copie
	}
	p.retirerUne(o)
	if p.Etage().objetEn(q) == nil && p.Etage().Carte.A(q) == Sol {
		pose.Position = q
		p.Etage().Objets = append(p.Etage().Objets, pose)
		return
	}
	p.lacherPres(pose, q)
}

// renommer reproduit 0x9A91 : « C'est … » puis « Comment la renommer ? ».
func (p *Partie) renommer(o *Objet) {
	c := o.Categorie
	if c < CatPotion || c > CatBaguette {
		p.msg(msgPasRenommer)
		return
	}
	if p.ident.identifie[c][o.Type] {
		p.msg(msgDejaIdentifie)
		return
	}
	if o.Quantite > 1 {
		p.texte("renommer.ce_sont")
	} else {
		p.texte("renommer.c_est")
	}
	p.designer(o)
	p.texte("renommer.comment")
	switch {
	case o.Quantite > 1:
		p.texte("renommer.les")
	case c == CatPotion || c == CatBaguette:
		p.texte("renommer.la")
	default:
		p.texte("renommer.le")
	}
	p.texte("renommer.renommer")
	p.attente, p.nomPour = QuestionNom, o
}
