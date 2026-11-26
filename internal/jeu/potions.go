package jeu

// Potions (0xC8DD, regles/03 §4.1).

// Types de potions (ordre de MORIA4.DON).
const (
	potGuerison = iota + 1
	potExtraGuerison
	potConstitution
	potForce
	potConfusion
	potEmpoisonnee
	potAmnesiante
	potParalysante
	potAccelerante
	potRalentissante
	potHallucinogene
	potAveuglante
	potNourrissante
	potExperience
	potPerteNiveau
	potExtralucidite
	potDesorientation
	potPasseMuraille
	potLevitation
	potDesalterante
	potInvisibilite
	potGazeifiante
	potDexterite
	potRegeneration
)

// messagesPotions : message normal et message sous hallucination (0 = aucun).
var messagesPotions = map[int][2]int{
	potGuerison: {104, 103}, potExtraGuerison: {30, 104}, potConstitution: {306, 106},
	potForce: {108, 107}, potConfusion: {111, 110}, potEmpoisonnee: {36, 109},
	potAmnesiante: {39, 39}, potParalysante: {41, 112}, potHallucinogene: {307, 307},
	potAveuglante: {47, 47}, potNourrissante: {48, 48}, potExperience: {115, 115},
	potLevitation: {71, 71}, potDexterite: {85, 85},
}

// identifieesEnBuvant : potions dont l'effet trahit le type (0xD1D5).
var identifieesEnBuvant = map[int]bool{
	potConfusion: true, potEmpoisonnee: true, potParalysante: true, potAccelerante: true,
	potRalentissante: true, potAveuglante: true, potDesorientation: true,
	potPasseMuraille: true, potInvisibilite: true, potGazeifiante: true,
}

const (
	msgRespireMieux  = 113
	msgCoeur         = 114
	msgAirDense      = 49
	msgDifficultes   = 51
	msgHips          = 172
	msgAhh           = 173
	msgSurprenant    = 425
	msgDoigtRepousse = 209
	msgArmureExplose = 86
	msgRenommezLa    = 116
	msgNommezLe      = 101
	amuletteRegen    = 7
)

// boire reproduit 0xC8DD : hydratation, effet, armure qui éclate, consommation, renommage.
func (p *Partie) boire(o *Objet) {
	j := &p.Joueur
	p.objetUtilise(o)
	j.compteurs[EffetSoif] += p.diff.apport(200 + p.g.Intn(100))
	t := o.Type
	if m, ok := messagesPotions[t]; ok {
		if j.A(EffetHallucine) {
			p.msg(m[1])
		} else {
			p.msg(m[0])
		}
	}
	p.effetPotion(t)
	if identifieesEnBuvant[t] {
		p.ident.identifie[CatPotion][t] = true
	}
	if j.Force > forceMaxArmure && p.equipement.Armure != nil {
		a := p.equipement.Armure
		p.desequiper(a)
		p.consommer(a)
		p.msg(msgArmureExplose)
	}
	p.consommer(o)
	if t != potAmnesiante {
		p.proposerNom(o)
	}
}

func (p *Partie) effetPotion(t int) {
	j := &p.Joueur
	g := p.g
	switch t {
	case potGuerison:
		if j.PV == j.PVMax {
			j.PVMax += 1 + g.Intn(6)
			j.PV = j.PVMax
		} else {
			j.PV = min(j.PV+2*j.NiveauXP+g.Intn(3*j.NiveauXP), j.PVMax)
		}
		j.effets[EffetAmnesique] = false
	case potExtraGuerison:
		if j.PV == j.PVMax {
			j.PVMax += 1 + g.Intn(15)
		}
		j.PV = j.PVMax
		j.effets[EffetAmnesique], j.effets[EffetAveugle] = false, false
	case potConstitution:
		j.Force += 1 + g.Intn(4)/3
		j.ForceMax = max(j.ForceMax+1, j.Force)
	case potForce:
		if j.Force < j.ForceMax {
			j.Force = j.ForceMax
		} else {
			j.Force += 2 + g.Intn(2)
			j.ForceMax = j.Force
		}
	case potConfusion:
		j.activer(EffetConfus, 100+g.Intn(50))
	case potEmpoisonnee:
		if !p.sauve70(anneauConserveForce) {
			j.Force -= 1 + g.Intn(3)
			if j.Force < 0 {
				p.terminer(CauseEpuisement)
			}
		}
	case potAmnesiante:
		p.amnesie(50 + g.Intn(75))
	case potParalysante:
		j.paralysie = 20 + g.Intn(10)
	default:
		p.effetPotionSuite(t)
	}
}

func (p *Partie) effetPotionSuite(t int) {
	j := &p.Joueur
	g := p.g
	switch t {
	case potAccelerante:
		if j.Ralenti() {
			j.ralenti = 0
			p.msg(msgRespireMieux)
		} else {
			j.activer(EffetAccelere, 10+g.Intn(5))
			p.msg(msgCoeur)
		}
	case potRalentissante:
		if j.A(EffetAccelere) {
			j.effets[EffetAccelere] = false
			p.msg(msgAirDense)
		} else {
			j.ralenti = 30 + g.Intn(5)
			p.msg(msgDifficultes)
		}
	case potHallucinogene:
		j.activer(EffetHallucine, 350+g.Intn(50))
		j.Int--
		if j.Int < 1 {
			p.terminer(CauseFolie)
		}
	case potAveuglante:
		j.activer(EffetAveugle, 200+g.Intn(100))
	case potNourrissante:
		j.Nourriture += p.diff.apport(500 + g.Intn(100))
	case potExperience:
		p.gagnerNiveau()
		if s, ok := PalierSuivant(j.NiveauXP); ok {
			bas := paliersExperience[j.NiveauXP-1]
			j.XP = bas + g.Intn(s-bas)/2
		}
	case potPerteNiveau:
		p.perdreNiveau()
		if j.NiveauXP > 1 {
			s, _ := PalierSuivant(j.NiveauXP)
			j.XP = max(s-g.Intn(s-paliersExperience[j.NiveauXP-1]), 0)
		} else {
			j.XP = 0
		}
	case potExtralucidite:
		j.activer(EffetExtralucide, 300+g.Intn(100))
	case potDesorientation:
		j.activer(EffetDesoriente, 150+g.Intn(100))
		j.effets[EffetExtralucide] = false
	case potPasseMuraille:
		j.activer(EffetPasseMuraille, 15+g.Intn(10))
	case potLevitation:
		j.activer(EffetLevitation, 100+g.Intn(50))
	default:
		p.effetPotionFin(t)
	}
}

func (p *Partie) effetPotionFin(t int) {
	j := &p.Joueur
	g := p.g
	switch t {
	case potDesalterante:
		assoiffe := j.Soif() < seuilPrefixeSoif
		j.compteurs[EffetSoif] += p.diff.apport(400 + g.Intn(200))
		// Correction de regles/02 B9 : « Ahh! » quand on avait soif, « Hips ! » sinon.
		if assoiffe {
			p.msg(msgAhh)
		} else {
			p.msg(msgHips)
		}
	case potInvisibilite:
		j.activer(EffetInvisible, 25+g.Intn(15))
	case potGazeifiante:
		j.activer(EffetGazeux, 25+g.Intn(15))
		for _, o := range append([]*Objet(nil), p.sac...) {
			if p.equipe(o) || (o.Categorie == CatPotion && o.Type == potGazeifiante) {
				continue
			}
			for p.contient(o) {
				p.consommer(o)
			}
		}
	case potDexterite:
		j.Dex++
	case potRegeneration:
		a := p.amulette(amuletteRegen)
		if j.Doigts < doigtsDepart && a != nil && p.porteAnneau(anneauRegeneration) {
			for k := 1; k <= j.Doigts; k++ {
				if r := p.equipement.Anneaux[k]; r != nil && r.Type == anneauRegeneration {
					r.Valeur--
					break
				}
			}
			p.consommer(a)
			j.Doigts++
			p.msg(msgDoigtRepousse)
		} else {
			p.msg(msgSurprenant)
		}
	}
}

func (p *Partie) contient(o *Objet) bool {
	for _, x := range p.sac {
		if x == o {
			return true
		}
	}
	return false
}

// sauve70 : protection d'un anneau qui joue si Reel ≤ 0,7 (poison, regles/03 §4.3).
func (p *Partie) sauve70(anneau int) bool {
	return p.porteAnneau(anneau) && p.g.Reel() <= 0.7
}

// amnesie reproduit la potion amnésiante : tout ce qui était su est oublié, cartes et
// apparences comprises.
func (p *Partie) amnesie(tours int) {
	p.Joueur.activer(EffetAmnesique, tours)
	p.ident = identification{}
	for _, o := range p.sac {
		if o.Categorie == CatArme || o.Categorie == CatArmure {
			o.Connu = false
		}
	}
	for _, e := range p.etages {
		if e != nil {
			e.vu = [Hauteur + 1][Largeur + 1]bool{}
			e.Cartographie = false
		}
	}
}

// proposerNom reproduit 0xBAFC : après usage d'un type inconnu et sans nom, le joueur peut
// le nommer.
func (p *Partie) proposerNom(o *Objet) {
	c, t := o.Categorie, o.Type
	if p.ident.identifie[c][t] || p.ident.renomme[c][t] != "" {
		return
	}
	p.effacerLigne()
	if c == CatPotion {
		p.msg(msgRenommezLa)
	} else {
		p.msg(msgNommezLe)
	}
	p.attente, p.nomPour = QuestionNom, o
}

// nommerType range le nom donné par le joueur au type de l'objet (vide : pas de nom).
func (p *Partie) nommerType(nom string) {
	if o := p.nomPour; o != nil {
		p.ident.renomme[o.Categorie][o.Type] = nom
	}
	p.nomPour = nil
}
