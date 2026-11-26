package jeu

import (
	"strings"

	"github.com/Lelio88/moria/internal/langue"
)

// Monstre est un monstre vivant (enregistrement de 54 octets, regles/04 §2.1).
type Monstre struct {
	Espece     int // type réel (1..35)
	Apparence  int // type affiché : déguisement de Sauron, hallucination, illusion
	Symbole    rune
	SymboleVu  rune
	Niveau     int
	PV         int
	Defense    int
	NbDes      int
	Faces      int
	Creuse     int
	DeAttaque  int
	PasseMur   int
	Position   Position
	Minuterie  int  // accéléré / ralenti, fuite de Morgoth
	Fuite      bool // +0x22 ; pour E et H : réveillé
	Accelere   bool
	Ralenti    bool
	bascule    bool // une action sur deux
	Invisible  bool
	Endormi    bool
	Unique     bool
	Paralysie  int
	DiviseurXP int // 1 + coups de baguette reçus
	Objet      *Objet
}

// Constantes des monstres (regles/04).
const (
	maxMonstresParNiveau = 25
	minuterieOeil        = 65535 // l'Œil naît accéléré pour 65 535 tours
	ecartMin             = 4
	ecartTirage          = 5
	essaisPlacement      = 1000
	niveauFixes          = 9 // au-delà, tous les Œils et Huorns se réveillent
)

// creerMonstre reproduit 0x2D29 (sans le tirage de position, que l'appelant remplace).
func (p *Partie) creerMonstre(i, niv int) *Monstre {
	f := especes[i]
	m := &Monstre{
		Espece: i, Apparence: i, Symbole: f.Symbole, SymboleVu: f.Symbole,
		Niveau: f.Niveau, PV: f.PV, Defense: f.Defense, NbDes: f.NbDes, Faces: f.Faces,
		Creuse: f.Creuse, DeAttaque: f.DeAttaque, PasseMur: f.PasseMuraille,
		Invisible: f.Invisible, Endormi: f.Endormi, Unique: f.Unique, DiviseurXP: 1,
	}
	if m.Symbole == 'E' {
		m.Minuterie, m.Accelere = minuterieOeil, true
	}
	j := &p.Joueur
	if (m.Symbole == 'B' || m.Symbole == '₧') && m.Niveau+m.DeAttaque < j.NiveauXP+j.CA()+5 {
		m.Niveau++
		m.DeAttaque = j.NiveauXP + j.CA() + 6 - m.Niveau
	}
	if f.ChanceObjet > 0 && p.g.Intn(f.ChanceObjet) == 0 {
		m.Objet = p.creerObjet(Categorie(f.CategorieObjet), niv)
	}
	return m
}

// estFixe : l'Œil et le Huorn, immobiles tant qu'on ne les réveille pas.
func (m *Monstre) estFixe() bool { return m.Symbole == 'E' || m.Symbole == 'H' }

// Monstres renvoie les monstres du niveau courant (le premier est la tête de liste).
func (p *Partie) Monstres() []*Monstre { return p.Etage().Monstres }

// monstreEn renvoie le monstre en q sur le niveau courant, ou nil.
func (p *Partie) monstreEn(q Position) *Monstre {
	for _, m := range p.Etage().Monstres {
		if m.Position == q {
			return m
		}
	}
	return nil
}

// MonstreVisible renvoie le monstre que le joueur voit en q (éclairé, non invisible), ou
// tout monstre du niveau quand il est extralucide.
func (p *Partie) MonstreVisible(q Position) *Monstre {
	m := p.monstreEn(q)
	if m == nil || m.Invisible {
		return nil
	}
	if p.Visible(q) || p.Joueur.A(EffetExtralucide) || p.monstresReveles {
		return m
	}
	return nil
}

// apparitions reproduit 0x3544 : un passage sur les 28 espèces ordinaires, au plus un
// exemplaire de chacune, à 4..8 cases du joueur sur chaque axe.
func (p *Partie) apparitions() {
	e := p.Etage()
	for i := 1; i <= derniereOrdinaire; i++ {
		if len(e.Monstres) >= maxMonstresParNiveau {
			return
		}
		f := especes[i].Frequence[p.Courant]
		if f == 0 {
			continue
		}
		if p.porteAnneau(anneauMonstres) {
			f *= 2
		}
		if p.g.Reel() >= p.diff.chanceApparition(f) {
			continue
		}
		m := p.creerMonstre(i, p.Courant)
		if q, ok := p.presDuJoueur(); ok {
			m.Position = q
			e.Monstres = append([]*Monstre{m}, e.Monstres...)
		}
	}
}

// presDuJoueur reproduit 0x23DA. Corrections de regles/04 B13 (signe tiré par Random(2),
// plus de division par zéro) et regles/01 B10 (bornes testées d'abord, essais bornés).
func (p *Partie) presDuJoueur() (Position, bool) {
	pos := p.Joueur.Position
	for k := 0; k < essaisPlacement; k++ {
		dy := (p.g.Intn(2)*2 - 1) * (ecartMin + p.g.Intn(ecartTirage))
		dx := (p.g.Intn(2)*2 - 1) * (ecartMin + p.g.Intn(ecartTirage))
		q := Position{Y: pos.Y + dy, X: pos.X + dx}
		if q.Y < 2 || q.Y > Hauteur-1 || q.X < 2 || q.X > Largeur-1 {
			continue
		}
		if p.Etage().Carte.A(q) == Sol && !p.occupee(q) {
			return q, true
		}
	}
	return Position{}, false
}

// Niveaux des uniques posés en début de partie (0x48B7, regles/04 §3.3).
type uniqueAPoser struct {
	espece, base, tirage int
}

var uniques = [...]uniqueAPoser{
	{EspeceSauron, 10, 3}, {EspeceUngoliant, 14, 0}, {EspeceCarcharoth, 8, 2},
	{EspeceGlaurung, 12, 2}, {EspeceSaroumane, 10, 0}, {EspeceMorgoth, 15, 0},
}

// poserUniques reproduit 0x48B7 : le Silmaril du niveau 15, puis les uniques, chacun pour
// son niveau. Correction de regles/01 B2 : l'original tirait leur case sur le niveau 1 ; on
// les garde en attente et on les pose sur une salle libre quand leur niveau est généré.
func (p *Partie) poserUniques() {
	p.objetsEnAttente[NiveauMax] = append(p.objetsEnAttente[NiveauMax],
		&Objet{Categorie: CatAmulette, Type: AmuletteSilmaril, Quantite: 1, Poids: 2})
	for _, u := range uniques {
		niv := u.base
		if u.tirage > 0 {
			niv += p.g.Intn(u.tirage)
		}
		m := p.creerMonstre(u.espece, niv)
		switch u.espece {
		case EspeceSauron:
			p.deguiser(m)
			if !p.anneauUniqueCree {
				m.Objet = &Objet{Categorie: CatAnneau, Type: AnneauUnique, Quantite: 1,
					Valeur: 50 + p.g.Intn(50), Poids: 1}
				p.anneauUniqueCree = true
			}
		case EspeceMorgoth:
			// Correction de regles/03 B15 : le Silmaril porté a un poids et des drapeaux nets.
			m.Objet = &Objet{Categorie: CatAmulette, Type: AmuletteSilmaril, Quantite: 1, Poids: 2}
		}
		p.monstresEnAttente[niv] = append(p.monstresEnAttente[niv], m)
	}
}

// deguiser reproduit 0x3288 : Sauron prend l'apparence d'une espèce non unique, hors de a,
// E et H.
func (p *Partie) deguiser(m *Monstre) {
	for {
		j := p.g.Intn(NbEspeces) + 1
		f := especes[j]
		if !f.Unique && !strings.ContainsRune("aEH", f.Symbole) {
			m.Apparence, m.SymboleVu = j, f.Symbole
			return
		}
	}
}

// deposerEnAttente pose sur un niveau tout juste généré ses uniques et ses objets prévus,
// chacun sur une salle libre.
func (p *Partie) deposerEnAttente(e *Etage) {
	n := e.Numero
	for _, o := range p.objetsEnAttente[n] {
		o.Position = p.salleLibre(e)
		e.Objets = append(e.Objets, o)
	}
	for _, m := range p.monstresEnAttente[n] {
		m.Position = p.salleLibre(e)
		e.Monstres = append([]*Monstre{m}, e.Monstres...)
	}
	p.objetsEnAttente[n], p.monstresEnAttente[n] = nil, nil
}

func (p *Partie) salleLibre(e *Etage) Position {
	for {
		q := e.PositionLibre(p.g, func(q Position) bool {
			return e.objetEn(q) != nil || e.monstreEn(q) != nil
		})
		if EstSalle(q) {
			return q
		}
	}
}

func (e *Etage) monstreEn(q Position) *Monstre {
	for _, m := range e.Monstres {
		if m.Position == q {
			return m
		}
	}
	return nil
}

func (e *Etage) retirerMonstre(m *Monstre) {
	for i, x := range e.Monstres {
		if x == m {
			e.Monstres = append(e.Monstres[:i], e.Monstres[i+1:]...)
			return
		}
	}
}

// quitterNiveau reproduit 0x20DD : les monstres reprennent leur vrai visage, sauf Sauron.
func (p *Partie) quitterNiveau() {
	for _, m := range p.Etage().Monstres {
		if m.Espece != EspeceSauron {
			m.Apparence, m.SymboleVu = m.Espece, m.Symbole
		}
	}
}

// nommer écrit le nom d'un monstre avec son article défini (0x499 avec défini = vrai) :
// « le Rat », « la Fée », « l'Orc », « Morgoth ».
func (p *Partie) nommer(m *Monstre) {
	p.texte(articleDefini(m.Apparence))
	p.texte(langue.Nom("monstre", m.Apparence))
}

// articleDefini reproduit la table des articles (unite_f98 0x10479) ; la forme élidée
// s'écrit collée au nom (l'original laissait une espace : « l' Orc »).
func articleDefini(i int) langue.Cle {
	f := especes[i]
	switch {
	case f.Unique:
		return "article.unique"
	case strings.ContainsRune("AEOUa₧", f.Symbole):
		return "article.elide"
	case strings.ContainsRune("CFs", f.Symbole):
		return "article.la"
	}
	return "article.le"
}

// messageMonstre reproduit 0x510 : msg(n), le nom du monstre et « . ».
func (p *Partie) messageMonstre(n int, m *Monstre) {
	p.msg(n)
	p.nommer(m)
	p.texte("ponctuation.point")
}

// Tues renvoie le nombre de monstres de l'espèce i tués par le joueur (tableau de chasse).
func (p *Partie) Tues(i int) int { return p.tues[i] }
