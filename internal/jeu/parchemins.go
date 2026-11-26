package jeu

// Parchemins (0xBD2D, regles/03 §4.2).

// Types de parchemins (ordre de MORIA4.DON).
const (
	parEnchanterArmures = iota + 1
	parProtegerArmures
	parEnchanterArme
	parTopographique
	parIdentification
	parTeleportation
	parHyperTeleportation
	parInvoquer
	parProtection
	parDetecterMagie
	parDetecterNourriture
	parReperesMonstres
	parDetecterOr
	parEnsorcellement
	parSommeil
	parVierge
	parEnleverSorts
	parDemolition
	parDestruction
	parEffrayer
	parEparpillement
	parEnchanterAnneaux
	parDegradationAnneaux
	parIntelligence
)

const (
	msgCharabia      = 204
	msgArmureBrille  = 303
	msgVoileDore     = 7
	msgArmeVibre     = 8
	msgCarte         = 9
	msgIdentParch    = 10
	msgMilleFeux     = 191
	msgPouf          = 304
	msgVierge1       = 13 // 13..19
	msgMusique       = 20
	msgTornade       = 72
	msgEngourdis     = 198
	msgClair         = 90
	enchantementMax  = 5
	enchantAnneauMax = 4
	amuletteMonstres = 3
)

// lire reproduit 0xBD2D : lecture ratée possible, effet, conservation éventuelle du
// parchemin, renommage.
func (p *Partie) lire(o *Objet) {
	j := &p.Joueur
	p.objetUtilise(o)
	t := o.Type
	rate := j.NiveauXP/2+j.Int < p.g.Intn(21)
	if rate && p.porteAmulette(amuletteMonstres) {
		rate = j.NiveauXP/2+j.Int < p.g.Intn(25)
	}
	if rate {
		p.msg(msgCharabia)
		p.consommer(o)
		return
	}
	if t == parIdentification || t == parSommeil {
		p.ident.identifie[CatParchemin][t] = true
	}
	p.effetParchemin(o)
	// Conservation (0xBCD0) : le parchemin reste si Random(a) = 0. Les octets nuls de
	// MORIA4.DON valent −40, lus par Random comme un mot de 65 496.
	if p.g.Intn(int(uint16(conservationParchemin[t]))) != 0 {
		p.consommer(o)
	}
	if t != parSommeil && t != parVierge && p.attente == AucuneQuestion {
		p.proposerNom(o)
	}
}

func (p *Partie) effetParchemin(o *Objet) {
	j := &p.Joueur
	g := p.g
	eq := &p.equipement
	switch o.Type {
	case parEnchanterArmures:
		// Correction de regles/03 B17 : le message vaut pour l'armure, le heaume et la cape.
		for _, x := range []*Objet{eq.Armure, eq.Heaume, eq.Cape} {
			if x != nil && x.Valeur < enchantementMax {
				x.Valeur++
				x.Malefice = false
				p.recalculerCA()
				p.msg(msgArmureBrille)
				break
			}
		}
	case parProtegerArmures:
		if eq.Armure != nil {
			eq.Armure.Protege = true
			p.msg(msgVoileDore)
		}
	case parEnchanterArme:
		if eq.Arme != nil {
			eq.Arme.Valeur++
			j.ClasseArme = classeArme(eq.Arme)
			p.msg(msgArmeVibre)
		}
	case parTopographique:
		if !j.A(EffetAmnesique) {
			p.Etage().Cartographie = true
			p.msg(msgCarte)
		}
	case parIdentification:
		p.msg(-msgIdentParch)
		if j.Or = int(float64(j.Or)*0.95 - 50); j.Or < 0 {
			j.Or = 0
			j.PVMax = max(j.PVMax-1, 1)
			j.PV = j.PV/2 + 1
		}
		p.selection(cmdIdentifier)
	case parTeleportation:
		p.teleporter()
	case parHyperTeleportation:
		p.monterDe(1 + g.Intn(2))
	case parInvoquer:
		p.invoquer()
	case parProtection:
		j.activer(EffetProtege, 70+g.Intn(50))
		p.msg(msgMilleFeux)
	default:
		p.effetParcheminSuite(o)
	}
}

func (p *Partie) effetParcheminSuite(o *Objet) {
	j := &p.Joueur
	g := p.g
	eq := &p.equipement
	switch o.Type {
	case parDetecterMagie:
		p.detecter(func(x *Objet) bool { return x.Categorie >= CatPotion && x.Categorie <= CatArme })
	case parDetecterNourriture:
		p.detecter(func(x *Objet) bool { return x.Categorie == CatNourriture })
	case parDetecterOr:
		p.detecter(func(x *Objet) bool { return x.Categorie == CatOr })
	case parReperesMonstres:
		p.monstresReveles = true
	case parEnsorcellement:
		for _, x := range p.piecesEtAnneaux() {
			x.Malefice = true
		}
		if eq.Armure != nil {
			eq.Armure.Protege = false
		}
		if eq.Arme != nil {
			eq.Arme.Valeur--
			j.ClasseArme = classeArme(eq.Arme)
		}
		p.recalculerCA()
	case parSommeil:
		j.paralysie = 30 + g.Intn(20)
		if j.Force < j.ForceMax {
			j.Force++
		}
	case parVierge:
		if g.Intn(8) == 0 {
			p.msg(msgPouf)
		} else {
			p.msg(msgVierge1 + g.Intn(7))
		}
	case parEnleverSorts:
		for _, x := range p.piecesEtAnneaux() {
			x.Malefice = false
		}
	default:
		p.effetParcheminFin(o)
	}
}

func (p *Partie) effetParcheminFin(o *Objet) {
	j := &p.Joueur
	g := p.g
	pos := j.Position
	c := &p.Etage().Carte
	switch o.Type {
	case parDemolition:
		if pos.Y%2 == 0 && pos.X%2 == 0 {
			for _, d := range vecteurs[Bas:] {
				p.abattre(Position{Y: pos.Y + d.Y, X: pos.X + d.X})
			}
		}
	case parDestruction:
		for x := 2; x < Largeur; x++ {
			p.abattre(Position{Y: pos.Y, X: x})
		}
		for y := 2; y < Hauteur; y++ {
			p.abattre(Position{Y: y, X: pos.X})
		}
	case parEffrayer:
		for _, m := range p.Etage().Monstres {
			if m.Espece == EspeceSauron {
				continue
			}
			m.Fuite = true
			if m.Espece == EspeceMorgoth {
				m.Minuterie = 5 + g.Intn(6)
			}
			if m.estFixe() {
				m.Endormi = false
			}
		}
		p.msg(msgMusique)
	case parEparpillement:
		p.msg(msgTornade)
		for _, x := range append([]*Objet(nil), p.sac...) {
			if x == o || g.Intn(2) != 0 || !p.retirable(x) {
				continue
			}
			p.desequiper(x)
			for p.contient(x) {
				pose := p.deposer(x)
				pose.Position = p.Etage().PositionLibre(g, func(q Position) bool { return p.Etage().objetEn(q) != nil })
			}
		}
	case parEnchanterAnneaux, parDegradationAnneaux:
		for k := 1; k <= j.Doigts; k++ {
			a := p.equipement.Anneaux[k]
			if a == nil || (a.Type != anneauDegats && a.Type != anneauProtection && a.Type != anneauRegeneration) {
				continue
			}
			if o.Type == parDegradationAnneaux {
				a.Valeur--
			} else if a.Valeur < enchantAnneauMax {
				a.Valeur++
			}
		}
		p.msg(msgEngourdis)
	case parIntelligence:
		j.Int++
		p.msg(msgClair)
	}
	_ = c
}

// abattre transforme un mur en sol. Correction de regles/01 B4 : le cadre ne s'ouvre pas,
// ni les piliers de la grande salle.
func (p *Partie) abattre(q Position) {
	c := &p.Etage().Carte
	if EstSurLeCadre(q) || !DansLaCarte(q) || !c.A(q).EstMur() || c.A(q).EstRenforce() {
		return
	}
	c.Poser(q, Sol)
}

func (p *Partie) piecesEtAnneaux() []*Objet {
	eq := &p.equipement
	var out []*Objet
	for _, x := range []*Objet{eq.Armure, eq.Heaume, eq.Cape, eq.Gantelets} {
		if x != nil {
			out = append(out, x)
		}
	}
	for k := 1; k <= p.Joueur.Doigts; k++ {
		if a := eq.Anneaux[k]; a != nil {
			out = append(out, a)
		}
	}
	return out
}

// detecter montre les objets du niveau qui répondent au critère (parchemins 10, 11, 13).
func (p *Partie) detecter(critere func(*Objet) bool) {
	for _, x := range p.Etage().Objets {
		if critere(x) {
			x.Detecte = true
		}
	}
}

// monterDe : l'hyper-téléportation fait monter de n niveaux (au moins jusqu'au niveau 1),
// sur une case libre.
func (p *Partie) monterDe(n int) {
	p.quitterNiveau()
	p.entrer(max(1, p.Courant-n))
	p.Joueur.TenuParHuorn = false
	p.Joueur.Position = p.Etage().PositionLibre(p.g, p.occupee)
	p.decouvrir()
}
