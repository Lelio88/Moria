package jeu

// Équipement et sac du joueur (regles/03 §1.3). Les pièces portées sont des objets du sac.
type Equipement struct {
	Arme, Armure, Heaume, Gantelets, Cape *Objet
	Anneaux                               [doigtsDepart + 1]*Objet // doigts 1..Doigts
}

// Messages du ramassage (0x9099, 0x8F6E).
const (
	msgTrouve         = 117
	msgPlusDePlace    = 74
	msgAnneauSeul     = 84
	chanceAnneauSeul  = 0.91
	capaciteMin       = 15
	capaciteBase      = 6
	quantiteFlechesDe = 7
	quantiteFlechesR  = 14
)

// Sac renvoie les objets portés, dans l'ordre des lettres (a, b, c…).
func (p *Partie) Sac() []*Objet { return p.sac }

// Equipement renvoie les pièces portées.
func (p *Partie) Equipement() *Equipement { return &p.equipement }

// Capacite reproduit 0xD7C9 : max(15, 6 + 2 × Force).
func (p *Partie) Capacite() int {
	return max(capaciteMin, capaciteBase+2*p.Joueur.Force)
}

// Charge est le poids porté : chaque unité pèse, sauf les flèches d'un même lot.
func (p *Partie) Charge() int {
	c := 0
	for _, o := range p.sac {
		c += o.Poids * unites(o)
	}
	return c
}

func unites(o *Objet) int {
	if o.EstFleche() {
		return 1
	}
	return o.Quantite
}

// nombreObjets est le compteur ds:B8C0 (noyade) : les unités, un lot de flèches compte un.
func (p *Partie) nombreObjets() int {
	n := 0
	for _, o := range p.sac {
		n += unites(o)
	}
	return n
}

// kitDeDepart reproduit 0x477E : une ration, un arc et des flèches connus.
func (p *Partie) kitDeDepart() {
	p.lots = 1
	fleches := &Objet{Categorie: CatArme, Type: ArmeFleche, Lot: 1, Connu: true,
		Quantite: quantiteFlechesDe + p.g.Intn(quantiteFlechesR), Poids: 2}
	p.sac = []*Objet{
		{Categorie: CatNourriture, Quantite: 1, Poids: 2},
		{Categorie: CatArme, Type: ArmeArc, Quantite: 1, Connu: true, Poids: 2},
		fleches,
	}
}

// ramasser reproduit 0x9099 : « Vous avez trouvé … » ; l'or va dans la bourse ; un anneau
// peut s'enfiler seul ; sinon l'objet entre au sac s'il reste de la place.
func (p *Partie) ramasser() {
	e := p.Etage()
	o := e.objetEn(p.Joueur.Position)
	if o == nil {
		return
	}
	p.effacerLigne()
	p.msg(msgTrouve)
	p.designer(o)
	if o.Categorie == CatOr {
		p.Joueur.Or += o.Valeur
		e.retirer(o)
		return
	}
	tropLourd := p.Charge()+o.Poids > p.Capacite()
	enfile := false
	if o.Categorie == CatAnneau && o.Type != AnneauUnique && p.g.Reel() > chanceAnneauSeul {
		enfile = true
	}
	if tropLourd && !enfile {
		p.encore()
		p.effacerLigne()
		p.msg(msgPlusDePlace)
		return
	}
	e.retirer(o)
	lettre := p.ranger(o)
	p.lettre(lettre)
	if enfile {
		p.enfilerSeul(o)
	}
}

// ranger reproduit l'insertion 0x9246..0x9540 : potions, parchemins et rations de même type
// s'empilent, comme les flèches d'un même lot ; sinon l'objet prend place avant les objets
// de sa catégorie. Elle renvoie la lettre (1-based) de la ligne.
func (p *Partie) ranger(o *Objet) int {
	for i, x := range p.sac {
		if x.Categorie != o.Categorie {
			continue
		}
		empile := (o.Categorie == CatPotion || o.Categorie == CatParchemin) && x.Type == o.Type
		empile = empile || o.Categorie == CatNourriture || (o.EstFleche() && x.EstFleche() && x.Lot == o.Lot)
		if empile {
			x.Quantite += o.Quantite
			return i + 1
		}
	}
	i := 0
	if len(p.sac) > 0 && p.sac[0].Categorie <= o.Categorie {
		i = 1
		for i < len(p.sac) && p.sac[i].Categorie < o.Categorie {
			i++
		}
	}
	p.sac = append(p.sac, nil)
	copy(p.sac[i+1:], p.sac[i:])
	p.sac[i] = o
	return i + 1
}

// lettre écrit « (c/) » après la désignation de l'objet rangé.
func (p *Partie) lettre(k int) {
	p.texte("objet.parenthese")
	p.ecritures = append(p.ecritures, Ecriture{Type: EcrLettre, Nombre: k})
	p.texte("objet.parenthese_fin")
}

// enfilerSeul reproduit 0x8F6E : l'anneau devient maudit et prend le premier doigt libre,
// sinon la place du premier anneau à +0.
func (p *Partie) enfilerSeul(o *Objet) {
	o.Malefice = true
	eq := &p.equipement
	doigt := 0
	for k := 1; k <= p.Joueur.Doigts && doigt == 0; k++ {
		if eq.Anneaux[k] == nil {
			doigt = k
		}
	}
	for k := 1; k <= p.Joueur.Doigts && doigt == 0; k++ {
		// Correction de regles/03 B16 : un anneau maudit ne se fait pas déloger.
		if eq.Anneaux[k].Valeur == 0 && !eq.Anneaux[k].Malefice {
			doigt = k
		}
	}
	if doigt == 0 {
		return
	}
	eq.Anneaux[doigt] = o
	p.encore()
	p.msg(-msgAnneauSeul)
	p.apresEnfilage(o)
}

// apresEnfilage applique les anneaux qui agissent à l'enfilage (identification, coupe-doigt) ;
// complétée avec les effets des anneaux.
func (p *Partie) apresEnfilage(*Objet) {}

// porteAnneau reproduit 0x6D5 : un doigt porte un anneau de type t (lévitation et faiblesse
// doivent en plus être chargés). Correction de regles/02 B14 : le type 0 ne veut rien dire.
func (p *Partie) porteAnneau(t int) bool {
	for k := 1; k <= p.Joueur.Doigts; k++ {
		a := p.equipement.Anneaux[k]
		if a == nil || a.Type != t {
			continue
		}
		if (t == anneauLevitation || t == anneauFaiblesse) && a.Valeur <= 0 {
			continue
		}
		return true
	}
	return false
}

// sommeAnneaux reproduit 0x84B : somme des +N des anneaux de type t enfilés.
func (p *Partie) sommeAnneaux(t int) int {
	s := 0
	for k := 1; k <= p.Joueur.Doigts; k++ {
		if a := p.equipement.Anneaux[k]; a != nil && a.Type == t {
			s += a.Valeur
		}
	}
	return s
}

// porteAmulette : les amulettes agissent dès qu'elles sont dans le sac (ds:B894 + 4t).
func (p *Partie) porteAmulette(t int) bool { return p.amulette(t) != nil }

func (p *Partie) amulette(t int) *Objet {
	for _, o := range p.sac {
		if o.Categorie == CatAmulette && o.Type == t {
			return o
		}
	}
	return nil
}

// possedeSilmaril : le Silmaril est dans le sac. Calculé à chaque fois, ce qui corrige
// regles/03 B4 et B5 (drapeau effacé par le vol d'une autre amulette, ou jamais effacé).
func (p *Partie) possedeSilmaril() bool { return p.porteAmulette(AmuletteSilmaril) }

// valeurAmulettes : or ajouté au score par les amulettes du sac (0x7364).
func (p *Partie) valeurAmulettes() int {
	v := 0
	for _, o := range p.sac {
		if o.Categorie == CatAmulette && o.Type != AmuletteSilmaril {
			v += o.Prix
		}
	}
	return v
}

// tropCharge reproduit 0xD7C9 : trop chargé, il faut abandonner un objet. Correction de
// regles/06 O8 : le pas est refusé tant que la charge dépasse la capacité (l'original
// avançait quand même et l'abandon s'esquivait par une mauvaise lettre).
func (p *Partie) tropCharge() bool {
	if p.Charge() <= p.Capacite() {
		return false
	}
	p.effacerLigne()
	p.msg(msgTropCharge)
	p.encore()
	p.selection(CmdLaisser)
	if p.attente == QuestionObjet {
		p.attente = QuestionAbandonForce
	}
	return true
}

const msgTropCharge = 328

// retirable reproduit 0x8BD (sans l'effet) : une pièce portée maudite ne s'ôte pas.
// Correction de regles/03 B11 : le maléfice de l'arme en main compte aussi.
func (p *Partie) retirable(o *Objet) bool {
	return !p.equipe(o) || !o.Malefice
}

// equipe dit si l'objet est porté (arme, armure, anneau…).
func (p *Partie) equipe(o *Objet) bool {
	eq := &p.equipement
	if o == eq.Arme || o == eq.Armure || o == eq.Heaume || o == eq.Gantelets || o == eq.Cape {
		return true
	}
	for k := 1; k <= p.Joueur.Doigts; k++ {
		if eq.Anneaux[k] == o {
			return true
		}
	}
	return false
}

// desequiper ôte l'objet de l'équipement, avec ses effets sur la CA et l'arme.
func (p *Partie) desequiper(o *Objet) {
	eq := &p.equipement
	j := &p.Joueur
	switch o {
	case eq.Arme:
		eq.Arme, j.ClasseArme = nil, 0
	case eq.Armure:
		eq.Armure, j.CAArmure = nil, 0
	case eq.Heaume:
		eq.Heaume, j.CAHeaume = nil, 0
	case eq.Gantelets:
		eq.Gantelets = nil
	case eq.Cape:
		eq.Cape, j.Cape = nil, 0
	}
	for k := 1; k <= j.Doigts; k++ {
		if eq.Anneaux[k] == o {
			eq.Anneaux[k] = nil
		}
	}
}

// consommer retire une unité de l'objet du sac (une pile de flèches part entière) ; la
// dernière unité quitte aussi l'équipement.
func (p *Partie) consommer(o *Objet) {
	if o.Quantite > 1 && !o.EstFleche() {
		o.Quantite--
		return
	}
	p.desequiper(o)
	for i, x := range p.sac {
		if x == o {
			p.sac = append(p.sac[:i], p.sac[i+1:]...)
			return
		}
	}
}
