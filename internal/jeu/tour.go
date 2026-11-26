package jeu

// Constantes de la boucle de tour (regles/02 §7, regles/05 §4.1).
const (
	nourritureMax       = 4000 // au-delà : mort de gourmandise
	periodeApparitions  = 20   // un passage de génération quand nourriture mod 20 = 0
	faimMortelle        = -200
	diviseurEvanouir    = 300
	faimAffaiblissement = 50
	periodeAffaiblir    = 25
	faimAnnonce         = 100
	soifAnnonce1        = 400
	soifAnnonce2        = 100
	msgPlusParalyse     = 177
	msgMoinsRalenti     = 180
	msgEvanoui          = 171
	msgAffaibli         = 80
	msgFaim             = 81
	msgSoif1            = 195
	msgSoif2            = 196
)

// avancer reproduit le haut de la boucle 0xF5F2 jusqu'à la prochaine lecture de touche :
// découverte, boulimie, tours de paralysie, repos automatique après un escalier.
func (p *Partie) avancer() {
	for p.fin == nil {
		p.decouvrir()
		if p.Joueur.Nourriture > nourritureMax {
			p.terminer(CauseGourmandise)
			return
		}
		switch {
		case p.Joueur.Paralyse():
			p.Joueur.paralysie--
			if p.Joueur.paralysie == 0 {
				p.effacerLigne()
				p.msg(msgPlusParalyse)
				p.encore()
			}
			if !p.milieuDuTour() {
				return
			}
		case p.reposAuto:
			p.reposAuto = false
			if p.lireCommande(Commande{Type: CmdAttendre}) && !p.milieuDuTour() {
				return
			}
		default:
			return
		}
	}
}

// milieuDuTour enchaîne ce que coûte un tour (0xF65B..0xF727) : apparitions, faim, effets.
// Accéléré, le joueur rejoue avant la suite du tour : on rend la main (faux) et la commande
// bonus terminera le tour.
func (p *Partie) milieuDuTour() bool {
	if p.Joueur.Nourriture%periodeApparitions == 0 {
		p.apparitions()
		if p.porteAnneau(anneauMonstres) || p.porteAmulette(amuletteMonstres) {
			p.apparitions()
			p.apparitions()
			p.apparitions()
		}
	}
	p.digerer()
	p.minuteries()
	p.annulation()
	if p.fin != nil {
		return true
	}
	if p.Joueur.A(EffetAccelere) {
		p.bonusEnAttente = true
		return false
	}
	p.finDuTour()
	return true
}

// finDuTour reproduit 0xF743..0xF830 : régénération, monstres, ralentissement.
func (p *Partie) finDuTour() {
	if p.fin != nil {
		return
	}
	j := &p.Joueur
	switch {
	case j.compteRegen == 0 && j.PV < j.PVMax:
		j.PV++
		j.compteRegen = p.diff.attenteRegen((NiveauMax - p.Courant) / 2)
	case j.compteRegen > 0:
		j.compteRegen--
	}
	p.regenerationAnneaux()
	if j.PV <= 0 {
		p.terminer(CauseImprudence)
		return
	}
	p.tourDesMonstres()
	if j.Ralenti() {
		p.tourDesMonstres()
		j.ralenti--
		if j.ralenti == 0 {
			p.effacerLigne()
			p.msg(msgMoinsRalenti)
		}
	}
	p.anneauxDeFinDeTour()
}

// digerer reproduit 0xA518 (faim) et la fin de cette routine (soif).
func (p *Partie) digerer() {
	j := &p.Joueur
	if j.Force == 0 {
		p.terminer(CauseEpuisement)
		return
	}
	if !p.digere() {
		p.soifDuTour()
		return
	}
	p.consommerNourriture()
	switch {
	case j.Nourriture < faimMortelle:
		p.terminer(CauseFaim)
		return
	case j.Nourriture < 0:
		if p.g.Reel() > float64(j.Nourriture)/diviseurEvanouir+1 {
			p.msg(-msgEvanoui)
			j.paralysie = 1
		}
	case j.Nourriture < faimAffaiblissement:
		if j.Nourriture%periodeAffaiblir == 0 {
			p.affaiblirParLaFaim()
		}
	case j.Nourriture == faimAffaiblissement:
		p.msg(-msgAffaibli)
		p.affaiblirParLaFaim()
	case j.Nourriture == faimAnnonce:
		p.msg(-msgFaim)
	}
	p.soifDuTour()
}

// soifDuTour : fin de 0xA518, l'amulette de dessèchement puis les annonces de soif.
func (p *Partie) soifDuTour() {
	j := &p.Joueur
	p.dessecher()
	switch j.Soif() {
	case soifAnnonce1:
		p.msg(-msgSoif1)
	case soifAnnonce2:
		p.msg(-msgSoif2)
	}
}

func (p *Partie) affaiblirParLaFaim() {
	p.Joueur.Force--
	if p.Joueur.Force == 0 {
		p.terminer(CauseEpuisement)
	}
}

// messagesFinEffet : message affiché quand un effet s'éteint (0xEF1D), 0 = aucun.
var messagesFinEffet = [nbEffets]int{
	EffetAccelere: 3, EffetAveugle: 12, EffetAmnesique: 24, EffetConfus: 331,
	EffetHallucine: 6, EffetLevitation: 160,
}

// minuteries décompte les effets (0xF691) ; à 0, l'effet s'éteint avec son message, suivi
// de « -- encore -- ». L'hydratation à 0 tue de soif.
func (p *Partie) minuteries() {
	j := &p.Joueur
	for e := Effet(0); e < nbEffets && p.fin == nil; e++ {
		if !j.effets[e] {
			continue
		}
		j.compteurs[e]--
		if j.compteurs[e] > 0 {
			continue
		}
		j.effets[e] = false
		if e == EffetSoif {
			p.terminer(CauseSoif)
			return
		}
		p.effacerLigne()
		if n := messagesFinEffet[e]; n != 0 {
			p.msg(n)
		}
		if e <= EffetLevitation {
			p.encore()
		}
	}
}
