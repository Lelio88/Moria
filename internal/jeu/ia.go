package jeu

// Constantes du tour des monstres (0xE193, regles/04 §4).
const (
	pvMaxMorgoth       = 500
	pvMaxUngoliant     = 350
	pvMaxSauron        = 150
	pvMaxSaroumane     = 100
	piegeMorgoth       = 65
	piegeSaroumane     = 70
	chanceErratique    = 0.5
	chanceRetente      = 0.3
	chanceRamasse      = 0.5
	chanceSouiller     = 0.1
	chanceInvisFA      = 0.6
	chanceInvisDragons = 0.4
	passeMurReussi     = 6
	creuseReussi       = 9
)

// tourDesMonstres reproduit 0xE193 : chaque monstre du niveau joue, dans l'ordre de la liste.
func (p *Partie) tourDesMonstres() {
	e := p.Etage()
	p.eveilCollectif(e)
	for _, m := range append([]*Monstre(nil), e.Monstres...) {
		if p.fin != nil {
			return
		}
		if !p.vivant(m) {
			continue
		}
		p.jouerMonstre(m)
	}
}

func (p *Partie) vivant(m *Monstre) bool {
	for _, x := range p.Etage().Monstres {
		if x == m {
			return true
		}
	}
	return false
}

// eveilCollectif reproduit 0x76A4. Correction de regles/04 B6 : on compte les Œils et
// Huorns encore endormis au lieu d'un compteur qui dérivait.
func (p *Partie) eveilCollectif(e *Etage) {
	dormeurs := 0
	for _, m := range e.Monstres {
		if m.estFixe() && m.Endormi && !m.Fuite {
			dormeurs++
		}
	}
	if dormeurs <= niveauFixes {
		return
	}
	for _, m := range e.Monstres {
		if m.estFixe() {
			m.Fuite, m.Endormi = true, false
			m.Niveau++
		}
	}
}

// jouerMonstre fait agir un monstre une fois, deux s'il est accéléré.
func (p *Partie) jouerMonstre(m *Monstre) {
	for {
		p.regenererUnique(m)
		if m.Paralysie > 0 {
			m.Paralysie--
		}
		if !p.agit(m) {
			return
		}
		if m.Ralenti && m.bascule {
			m.bascule = false
			return
		}
		if !p.pasDuMonstre(m) {
			return // le monstre a disparu (noyé, voleur parti)
		}
		m.bascule = !m.bascule
		if m.Accelere || m.Ralenti {
			m.Minuterie--
			if m.Minuterie <= 0 {
				m.Accelere, m.Ralenti = false, false
			}
		}
		if !p.eauSousLeMonstre(m) {
			return
		}
		if !m.Accelere || m.bascule || p.fin != nil {
			return
		}
	}
}

// regenererUnique : Morgoth, Ungoliant, Sauron et Saroumane reprennent des forces ; Morgoth et
// Saroumane posent des pièges. Correction (regles/04 B18) : le piège ne remplace que du sol,
// jamais un escalier.
func (p *Partie) regenererUnique(m *Monstre) {
	g := p.g
	switch m.Espece {
	case EspeceMorgoth:
		if m.PV < pvMaxMorgoth {
			m.PV++
		}
		if g.Intn(piegeMorgoth) == 0 {
			p.poserPiege(m.Position)
		}
	case EspeceUngoliant:
		if m.PV < pvMaxUngoliant && g.Reel() > 0.2 {
			m.PV++
		}
	case EspeceSauron:
		if m.PV < pvMaxSauron && g.Reel() > 0.97 {
			m.PV++
		}
	case EspeceSaroumane:
		if m.PV < pvMaxSaroumane && g.Reel() > 0.5 {
			m.PV++
		}
		if g.Intn(piegeSaroumane) == 0 {
			p.poserPiege(m.Position)
		}
	}
}

func (p *Partie) poserPiege(q Position) {
	if p.Etage().Carte.A(q) == Sol {
		p.Etage().Carte.Poser(q, PiegeCache)
	}
}

// agit reproduit les étapes 4 à 6 : invisibilité du joueur, gaz, sommeil, paralysie.
func (p *Partie) agit(m *Monstre) bool {
	j := &p.Joueur
	if j.A(EffetInvisible) || p.porteAnneau(AnneauUnique) {
		switch {
		case m.Unique || m.Symbole == 'N' || m.Symbole == 'E':
		case (m.Symbole == 'F' || m.Symbole == 'a') && p.g.Reel() > chanceInvisFA:
		case (m.Symbole == 'B' || m.Symbole == 'D' || m.Symbole == 'Æ') && p.g.Reel() > chanceInvisDragons:
		default:
			return false
		}
	}
	if j.A(EffetGazeux) {
		return false
	}
	if m.Endormi && m.Symbole != 'H' && m.Symbole != 'X' {
		return false
	}
	return m.Paralysie == 0
}

// pasDuMonstre reproduit les étapes 8 à 11 : choix du pas, déplacement ou attaque, ramassage.
// Elle dit si le monstre est encore là.
func (p *Partie) pasDuMonstre(m *Monstre) bool {
	j := &p.Joueur
	dy, dx := signe(j.Position.Y-m.Position.Y), signe(j.Position.X-m.Position.X)
	switch {
	case (m.Symbole == 'C' || m.Symbole == 'a') && p.g.Reel() > chanceErratique:
		dy, dx = p.g.Intn(3)-1, p.g.Intn(3)-1
	case m.Espece == EspeceMorgoth && m.Fuite:
		// Correction de regles/04 B14 : Morgoth effrayé fuit au lieu de rester figé.
		m.Minuterie--
		if m.Minuterie < 0 {
			m.Fuite = false
		}
		dy, dx = -dy, -dx
	case m.estFixe():
		if m.Symbole == 'H' && m.Endormi && adjacent(m.Position, j.Position) && p.porteHache() {
			m.Endormi = false
		}
		if m.Endormi && !m.Fuite {
			return true
		}
	case m.Fuite:
		dy, dx = -dy, -dx
	case p.perdLaTrace(m):
		dy, dx = p.g.Intn(3)-1, p.g.Intn(3)-1
	}
	q, ok := p.chemin(m, dy, dx)
	if !ok {
		return true
	}
	if q == j.Position {
		if p.leve() && m.rampant() {
			return true
		}
		p.attaqueDuMonstre(m)
		return p.vivant(m)
	}
	p.evenement(Evenement{Type: EvPas, De: m.Position, Vers: q, Monstre: true, Apparence: m.Apparence})
	m.Position = q
	p.ramasserParMonstre(m)
	return true
}

func signe(v int) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	}
	return 0
}

func adjacent(a, b Position) bool {
	d := abs(a.Y-b.Y) + abs(a.X-b.X)
	return d == 1
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// chemin reproduit 0xDC2B/0xDB14 : l'axe du plus grand écart d'abord (à égalité, les
// colonnes), puis l'autre ; à défaut, si Reel > 0,3, un pas au hasard est retenté une fois.
func (p *Partie) chemin(m *Monstre, dy, dx int) (Position, bool) {
	j := p.Joueur.Position
	essais := []Position{{0, dx}, {dy, 0}}
	if abs(j.Y-m.Position.Y) > abs(j.X-m.Position.X) {
		essais[0], essais[1] = essais[1], essais[0]
	}
	for _, d := range essais {
		if d == (Position{}) {
			continue
		}
		if q, ok := p.accessible(m, Position{Y: m.Position.Y + d.Y, X: m.Position.X + d.X}); ok {
			return q, true
		}
	}
	if p.g.Reel() > chanceRetente {
		d := Position{Y: p.g.Intn(3) - 1, X: p.g.Intn(3) - 1}
		if d != (Position{}) {
			return p.accessible(m, Position{Y: m.Position.Y + d.Y, X: m.Position.X + d.X})
		}
	}
	return Position{}, false
}

// accessible reproduit 0xD873 : sol sans monstre, mur traversé (Random(passe+1) = 6),
// case du joueur ; sinon un mur peut être creusé (Random(creuse+1) = 9).
func (p *Partie) accessible(m *Monstre, q Position) (Position, bool) {
	if q.Y < 2 || q.Y > Hauteur-1 || q.X < 2 || q.X > Largeur-1 {
		return Position{}, false
	}
	if q == p.Joueur.Position {
		return q, true
	}
	c := p.Etage().Carte.A(q)
	if !c.EstMur() {
		return q, p.monstreEn(q) == nil
	}
	if p.g.Intn(m.PasseMur+1) == passeMurReussi && p.monstreEn(q) == nil {
		return q, true
	}
	if p.g.Intn(m.Creuse+1) == creuseReussi {
		p.Etage().Carte.Poser(q, Sol)
		return q, p.monstreEn(q) == nil
	}
	return Position{}, false
}

// ramasseurs : espèces qui prennent un objet en passant (ds:B7CF), une fois sur deux.
const ramasseurs = "VFOgUTND☺B"

func (p *Partie) ramasserParMonstre(m *Monstre) {
	if m.Objet != nil {
		return
	}
	o := p.Etage().objetEn(m.Position)
	if o == nil || !containsRune(ramasseurs, m.Symbole) || p.g.Reel() <= chanceRamasse {
		return
	}
	p.Etage().retirer(o)
	m.Objet = o
}

// eauSousLeMonstre reproduit la fin de l'étape 12 ; elle dit si le monstre vit encore.
func (p *Partie) eauSousLeMonstre(m *Monstre) bool {
	e := p.Etage()
	if e.Carte.A(m.Position) != Eau {
		return true
	}
	switch {
	case containsRune("AgV", m.Symbole):
		e.retirerMonstre(m) // noyé : sans XP, l'objet porté est perdu
		return false
	case m.Symbole == 'D' || m.Symbole == 'Æ':
		e.Carte.Poser(m.Position, Sol)
	case containsRune("MNBs☺", m.Symbole) && p.g.Reel() > chanceSouiller:
		e.EauEmpoisonnee = true
	}
	return true
}

// rampant dit si l'espèce ne peut pas atteindre un joueur en lévitation (ds:B80F ∪ {g}).
func (m *Monstre) rampant() bool { return containsRune("SARLWg", m.Symbole) }

func containsRune(s string, r rune) bool {
	for _, x := range s {
		if x == r {
			return true
		}
	}
	return false
}

// porteHache : le joueur tient ou porte une hache (0x1CD1).
func (p *Partie) porteHache() bool {
	for _, o := range p.sac {
		if o.Categorie == CatArme && o.Type == armeHache {
			return true
		}
	}
	return false
}

const armeHache = 10
