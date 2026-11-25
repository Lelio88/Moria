package jeu

// Constantes des déplacements (0xE96E, 0xE7DA, regles/01 §2.5).
const (
	anneauTeleportation = 5
	chanceTeleportation = 15 // 1 chance sur 15 par pas
	anneauChutePlume    = 14
	anneauNage          = 16
	anneauLevitation    = 18
	anneauConserveForce = 2
	amuletteChance      = 1
	facteurChute        = 0.7
	chanceTenuHuorn     = 0.8 // le Huorn retient 8 fois sur 10
	chanceSauve         = 0.8 // eau empoisonnée, noyade : sauvé si Reel ≤ 0,8
	soifBoire           = 3000
	objetsNoyade        = 20
	degatsPiege         = 4
	desPiege            = 4
	facesPiege          = 5
	msgTenu             = 5
	msgEmpoisonne       = 36
	msgPasDescente      = 32
	msgPasMontee        = 60
	msgPiege            = 422 // + Random(2)
)

// leve dit si le joueur flotte (lévitation ou anneau de lévitation) : trappes, pièges et
// eau sont sans effet, et l'on ne peut pas descendre.
func (p *Partie) leve() bool {
	return p.Joueur.A(EffetLevitation) || p.porteAnneau(anneauLevitation)
}

// franchissable reproduit 0xE8AD, bornée : le cadre arrête même le passe-muraille
// (correction de regles/01 B3, la carte renvoie un pilier renforcé hors des bornes).
func (p *Partie) franchissable(q Position) bool {
	c := p.Etage().Carte.A(q)
	if (!c.EstMur() || p.Joueur.A(EffetPasseMuraille)) && !c.EstRenforce() && !c.EstCoin() {
		return true
	}
	return p.monstreEn(q) != nil
}

// deplacer reproduit 0xE96E ; elle dit si le joueur a agi (sinon le tour n'est pas compté).
func (p *Partie) deplacer(d Direction) bool {
	j := &p.Joueur
	if j.A(EffetConfus) {
		d = Direction(p.g.Intn(4) + 1)
	}
	if d < Bas || d > Haut {
		return false
	}
	cible := Position{Y: j.Position.Y + vecteurs[d].Y, X: j.Position.X + vecteurs[d].X}
	if !p.franchissable(cible) {
		return false
	}
	if j.A(EffetGazeux) {
		j.Position = cible
		p.decouvrir()
		return true
	}
	ramasser := p.pas(cible)
	if p.fin != nil {
		return true
	}
	p.surLaCase(ramasser)
	return true
}

// pas traite le pas vers cible : téléportation par l'anneau, attaque d'un monstre, Huorn qui
// retient, ou déplacement. Elle dit si l'on peut ramasser ce qui est sur la case d'arrivée.
func (p *Partie) pas(cible Position) bool {
	j := &p.Joueur
	if p.porteAnneau(anneauTeleportation) && p.g.Intn(chanceTeleportation) == 0 {
		p.teleporter()
		return true
	}
	if m := p.monstreEn(cible); m != nil && !(p.leve() && m.rampant()) {
		p.attaquer(m)
		return false
	}
	if j.TenuParHuorn {
		if p.g.Reel() < chanceTenuHuorn {
			p.effacerLigne()
			p.msg(msgTenu)
			return true
		}
	}
	j.TenuParHuorn = false
	p.verifierCharge()
	j.Position = cible
	p.decouvrir()
	return true
}

// teleporter pose le joueur sur une case libre du niveau (0x2363) et le libère du Huorn.
func (p *Partie) teleporter() {
	p.Joueur.Position = p.Etage().PositionLibre(p.g, p.occupee)
	p.Joueur.TenuParHuorn = false
	p.decouvrir()
}

// surLaCase applique l'eau, le ramassage, les trappes et les pièges de la case du joueur
// (0xEB33..0xEECF), dans cet ordre.
func (p *Partie) surLaCase(ramasser bool) {
	pos := p.Joueur.Position
	carte := &p.Etage().Carte
	if carte.A(pos) == Eau && !p.leve() && !p.Joueur.A(EffetGazeux) {
		p.entrerDansLEau()
		if p.fin != nil {
			return
		}
	}
	if ramasser && !p.leve() {
		p.ramasser()
	}
	if p.leve() || p.Joueur.A(EffetGazeux) {
		return
	}
	switch carte.A(pos) {
	case Trappe, TrappeCachee:
		p.chuter()
	case Piege, PiegeCache:
		p.declencherPiege(pos)
	}
}

// entrerDansLEau : « Plouf! », rouille, boire si l'on a soif (eau peut-être empoisonnée),
// sinon risque de noyade avec 20 objets ou plus.
func (p *Partie) entrerDansLEau() {
	j := &p.Joueur
	p.effacerLigne()
	p.texte(clePlouf)
	p.rouiller()
	if j.Soif() < soifAnnonce1 {
		j.compteurs[EffetSoif] = soifBoire
		if p.Etage().EauEmpoisonnee && !p.sauve(anneauConserveForce) && !p.sauveParLaChance() {
			j.Force -= 1 + p.g.Intn(2)
			if j.Force < 1 {
				p.terminer(CauseEpuisement)
				return
			}
			p.msg(msgEmpoisonne)
		}
		return
	}
	n := p.nombreObjets()
	if n >= objetsNoyade && p.g.Reel() > float64(30-n)/10 &&
		!p.porteAnneau(anneauNage) && !p.sauveParLaChance() {
		p.terminer(CauseNoyade)
	}
}

// sauve : un anneau protecteur évite le mal si Reel ≤ 0,8 (tiré seulement s'il est porté).
func (p *Partie) sauve(anneau int) bool {
	return p.porteAnneau(anneau) && p.g.Reel() <= chanceSauve
}

func (p *Partie) sauveParLaChance() bool {
	return p.porteAmulette(amuletteChance) && p.g.Reel() <= chanceSauve
}

// declencherPiege : 4 + 4 × (1d5 − 1) dégâts, deux fois au niveau 15 ; le piège disparaît.
func (p *Partie) declencherPiege(pos Position) {
	j := &p.Joueur
	fois := 1
	if p.Courant == NiveauMax {
		fois = 2
	}
	for f := 0; f < fois; f++ {
		d := degatsPiege
		for k := 0; k < desPiege; k++ {
			d += p.g.Intn(facesPiege)
		}
		j.PV -= d
	}
	p.Etage().Carte.Poser(pos, Sol)
	p.msg(msgPiege + p.g.Intn(2))
}

// chuter reproduit 0xE7DA(faux) : la trappe devient un trou visible, on tombe au niveau
// suivant et l'on perd 30 % de ses PV (sauf anneau de chute de plume).
//
// Correction de regles/01 B1 : l'original gardait (y, x) et pouvait murer le joueur dans un
// pilier ; on atterrit sur la salle libre la plus proche de ce point.
func (p *Partie) chuter() {
	j := &p.Joueur
	p.Etage().Carte.Poser(j.Position, Trappe)
	p.quitterNiveau()
	p.entrer(p.Courant + 1)
	j.TenuParHuorn = false
	j.Position = p.atterrissage(j.Position)
	if !p.porteAnneau(anneauChutePlume) {
		j.PV = int(float64(j.PV)*facteurChute) + 1
	}
	p.decouvrir()
}

// atterrissage renvoie la salle de sol libre la plus proche de q (parcours en largeur sur
// la grille des salles, toujours connexe en largeur : on ignore les murs pour la recherche).
func (p *Partie) atterrissage(q Position) Position {
	depart := Position{Y: q.Y &^ 1, X: q.X &^ 1}
	depart.Y = min(max(depart.Y, 2), 2*lignesDeSalles)
	depart.X = min(max(depart.X, 2), 2*sallesParLigne)
	vu := map[Position]bool{depart: true}
	file := []Position{depart}
	for len(file) > 0 {
		s := file[0]
		file = file[1:]
		if p.Etage().Carte.A(s) == Sol && !p.occupee(s) {
			return s
		}
		for _, d := range vecteurs[Bas:] {
			v := Position{Y: s.Y + 2*d.Y, X: s.X + 2*d.X}
			if EstSalle(v) && !vu[v] {
				vu[v] = true
				file = append(file, v)
			}
		}
	}
	return p.Etage().PositionLibre(p.g, p.occupee)
}

// descendre reproduit « < » (0xF141).
func (p *Partie) descendre() {
	j := &p.Joueur
	e := p.Etage()
	if !p.escalierEn(j.Position) || p.leve() {
		return
	}
	if !e.AUneDescente() || j.Position != e.Descente {
		p.msg(msgPasDescente)
		return
	}
	p.quitterNiveau()
	p.entrer(p.Courant + 1)
	j.TenuParHuorn = false
	j.Position = p.Etage().Montee
	p.reposAuto = true
}

// monter reproduit « > » (0xF1CA). Au niveau 1, l'escalier de montée est la sortie : il
// n'existe aux yeux du joueur qu'avec le Silmaril (correction de regles/01 B5 : la sortie
// reste dans la carte et n'est masquée qu'à l'affichage).
func (p *Partie) monter() {
	j := &p.Joueur
	e := p.Etage()
	if !p.escalierEn(j.Position) {
		return
	}
	if j.Position != e.Montee {
		p.msg(msgPasMontee)
		return
	}
	if p.Courant == 1 {
		p.terminer(CauseVictoire)
		return
	}
	p.quitterNiveau()
	p.entrer(p.Courant - 1)
	j.Position = p.Etage().Descente
	p.reposAuto = true
}

// escalierEn dit si le joueur voit un escalier en q : la sortie du niveau 1 sans Silmaril
// passe pour du sol, comme dans l'original où elle valait ' '.
func (p *Partie) escalierEn(q Position) bool {
	e := p.Etage()
	if e.Carte.A(q) != Escalier {
		return false
	}
	return p.Courant != 1 || q != e.Montee || p.SortieVisible()
}

// Points d'accroche complétés par les objets et les monstres.
func (p *Partie) quitterNiveau()              {}
func (p *Partie) rouiller()                   {}
func (p *Partie) ramasser()                   {}
func (p *Partie) verifierCharge()             {}
func (p *Partie) nombreObjets() int           { return 0 }
func (p *Partie) porteAmulette(int) bool      { return false }
func (p *Partie) occupee(Position) bool       { return false }
func (p *Partie) attaquer(*Monstre)           {}
func (p *Partie) monstreEn(Position) *Monstre { return nil }

// Monstre est un monstre vivant ; complété avec les monstres (regles/04 §2).
type Monstre struct {
	Espece int
}

// rampant dit si l'espèce ne peut pas atteindre un joueur en lévitation (ds:B80F ∪ {g}).
func (m *Monstre) rampant() bool {
	switch especes[m.Espece].Symbole {
	case 'S', 'A', 'R', 'L', 'W', 'g':
		return true
	}
	return false
}
