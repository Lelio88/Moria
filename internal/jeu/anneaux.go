package jeu

// Effets passifs des anneaux et des amulettes (regles/03 §4.3 et §4.7), appelés par la
// boucle de tour.

const (
	anneauDigestion      = 3
	amuletteDessechement = 2
	amuletteFaim         = 5
	chanceTeleportAnneau = 15
	chanceFaiblesse      = 200
	msgHmpf              = 422
	msgAarrgh            = 423
	perteForceIdent      = 5
	perteForceIdentGarde = 3
)

// digere dit si la nourriture baisse ce tour : l'anneau « ralentir sa digestion » épargne
// 3 tours sur 4, sauf avec l'amulette de faim (0xA52E).
func (p *Partie) digere() bool {
	return !p.porteAnneau(anneauDigestion) || p.g.Intn(4) == 0 || p.porteAmulette(amuletteFaim)
}

// consommerNourriture : 1 par tour, ou (S div 2)·2 − 2 avec l'amulette de faim.
func (p *Partie) consommerNourriture() {
	j := &p.Joueur
	if p.porteAmulette(amuletteFaim) {
		j.Nourriture = (j.Nourriture/2)*2 - 2
		return
	}
	j.Nourriture--
}

// dessecher reproduit l'amulette de dessèchement : l'hydratation arrondie au pair chaque
// tour (regles/02 B8 : effet presque nul, gardé tel quel faute d'intention connue).
func (p *Partie) dessecher() {
	if p.porteAmulette(amuletteDessechement) {
		p.Joueur.compteurs[EffetSoif] = (p.Joueur.Soif() / 2) * 2
	}
}

// annulation reproduit 0xF6EA : le compte à rebours de l'amulette d'annulation ; à 0, un
// objet non équipé du sac est détruit (0x1885).
func (p *Partie) annulation() {
	a := p.amulette(AmuletteAnnulation)
	if a == nil {
		return
	}
	a.Valeur--
	if a.Valeur == 0 {
		var libres []*Objet
		for _, o := range p.sac {
			if !p.equipe(o) && o != a {
				libres = append(libres, o)
			}
		}
		if len(libres) > 0 {
			p.consommer(libres[p.g.Intn(len(libres))])
		}
	}
	if a.Valeur < 0 {
		a.Valeur = -1
	}
}

// regenerationAnneaux reproduit 0xF550 : la somme des anneaux de régénération rend (ou ôte)
// des PV.
func (p *Partie) regenerationAnneaux() {
	s := p.sommeAnneaux(anneauRegeneration)
	if s == 0 || p.g.Intn(abs(s)+3) <= 2 {
		return
	}
	j := &p.Joueur
	j.PV = min(j.PV+signe(s)*p.g.Intn(abs(s)/2+2), j.PVMax)
}

// anneauxDeFinDeTour reproduit 0xF7B5..0xF82D : l'Anneau unique s'use et asservit, la
// lévitation s'épuise, la faiblesse ronge la Force.
func (p *Partie) anneauxDeFinDeTour() {
	j := &p.Joueur
	if a := p.anneauPorte(AnneauUnique); a != nil {
		a.Valeur--
		if a.Valeur <= 0 {
			p.terminer(CauseAnneau)
			return
		}
	}
	if a := p.anneauPorte(anneauLevitation); a != nil && a.Valeur > 0 {
		a.Valeur--
	}
	if p.porteAnneau(anneauFaiblesse) && p.g.Intn(chanceFaiblesse) == 0 && j.Force > 1 {
		if a := p.anneauPorte(anneauFaiblesse); a != nil {
			a.Valeur--
		}
		j.Force--
		j.ForceMax = j.Force
	}
}

func (p *Partie) anneauPorte(t int) *Objet {
	for k := 1; k <= p.Joueur.Doigts; k++ {
		if a := p.equipement.Anneaux[k]; a != nil && a.Type == t {
			return a
		}
	}
	return nil
}

// chargeDetection : un anneau de détection des trappes chargé révèle la trappe et perd une
// charge.
func (p *Partie) chargeDetection() bool {
	for k := p.Joueur.Doigts; k >= 1; k-- {
		if a := p.equipement.Anneaux[k]; a != nil && a.Type == anneauTrappes && a.Valeur > 0 {
			a.Valeur--
			return true
		}
	}
	return false
}

// apresEnfilage applique les anneaux qui agissent à l'enfilage.
func (p *Partie) apresEnfilage(o *Objet) {
	switch {
	case o.Type == anneauIdentification && o.Valeur == 1:
		p.identifierTout()
		o.Valeur = 0
	case o.Type == anneauCoupeDoigt:
		p.couperDoigt(o)
	}
}

// identifierTout reproduit 0x8E03 : tout le sac est identifié, au prix de PV et de Force.
func (p *Partie) identifierTout() {
	for _, o := range p.sac {
		if o.Categorie >= CatPotion && o.Categorie <= CatBaguette {
			p.ident.identifie[o.Categorie][o.Type] = true
		}
		o.Connu = true
		if o.Categorie == CatAmulette {
			o.Malefice = false
		}
	}
	j := &p.Joueur
	j.PV = j.PV/10 + 1
	j.PVMax = int(float64(j.PVMax)*0.9) + 1
	perte := perteForceIdent
	if p.porteAnneau(anneauConserveForce) {
		perte = perteForceIdentGarde
	}
	j.Force = max(j.Force-perte, 0)
	j.ForceMax -= perte
	p.msg(-msgHmpf)
}

// couperDoigt : le coupe-doigt prend le doigt qui le porte. Correction de regles/03 B2 :
// c'est ce doigt qui disparaît (l'original vidait le dernier et dupliquait un anneau).
func (p *Partie) couperDoigt(o *Objet) {
	eq := &p.equipement
	j := &p.Joueur
	for k := 1; k <= j.Doigts; k++ {
		if eq.Anneaux[k] != o {
			continue
		}
		copy(eq.Anneaux[k:], eq.Anneaux[k+1:j.Doigts+1])
		eq.Anneaux[j.Doigts] = nil
		j.Doigts--
		j.Dex -= 2
		p.encore()
		p.msg(-msgAarrgh)
		return
	}
}
