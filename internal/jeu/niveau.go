package jeu

import "github.com/Lelio88/moria/internal/hasard"

// Niveau est un étage du labyrinthe : son terrain et ses deux escaliers. Le niveau 15 a des
// coordonnées de descente tirées mais aucun escalier posé, comme l'original.
type Niveau struct {
	Numero   int
	Carte    Carte
	Montee   Position
	Descente Position
}

// AUneDescente dit si l'escalier de descente existe (tous les niveaux sauf le 15).
func (n *Niveau) AUneDescente() bool {
	return n.Numero < NiveauMax
}

// Occupation dit si une case porte déjà un objet ou un monstre. Le cœur la fournit quand il
// peuple le niveau ; nil veut dire « rien d'autre que le terrain ».
type Occupation func(Position) bool

// GenererNiveau creuse le labyrinthe puis pose le décor, dans l'ordre exact des tirages de
// l'original (regles/01 §2 : 0x3A12 puis 0x3B34). Les objets (0x40C0) viennent ensuite.
func GenererNiveau(g *hasard.Generateur, numero int) *Niveau {
	n := &Niveau{Numero: numero}
	n.Carte.gabarit()
	creuserLabyrinthe(&n.Carte, g)
	n.poserDecor(g)
	return n
}

// poserDecor reproduit 0x3B34 (regles/01 §2.2).
func (n *Niveau) poserDecor(g *hasard.Generateur) {
	n.Montee = n.tirerEscalier(g)
	n.Carte.Poser(n.Montee, Escalier)
	n.Descente = n.tirerEscalier(g)
	if n.AUneDescente() {
		n.Carte.Poser(n.Descente, Escalier)
	}
	if g.Reel() > float64(n.Numero)/NiveauMax {
		n.creuserGrandeSalle(g)
	}
	if g.Intn(3) == 1 {
		n.Carte.Poser(n.PositionLibre(g, nil), Eau)
	}
	if n.Numero == 1 {
		n.Carte.Poser(n.PositionLibre(g, nil), Magasin)
	}
	if n.Numero != NiveauMax && g.Intn(2) == 0 {
		n.poserPlusieurs(g, g.Intn(3)+1, TrappeCachee)
	}
	if n.Numero == 10 || n.Numero == NiveauMax {
		n.poserPlusieurs(g, nombreDePieges(g), PiegeCache)
	}
}

// tirerEscalier tire une salle libre parmi les 11 × 39 salles. Correction de regles/01 B8 :
// l'original tirait Random(10) et Random(38), si bien que la ligne 22 et la colonne 78 ne
// recevaient jamais d'escalier.
func (n *Niveau) tirerEscalier(g *hasard.Generateur) Position {
	for {
		p := Position{Y: g.Intn(lignesDeSalles)*2 + 2}
		p.X = g.Intn(sallesParLigne)*2 + 2
		if n.Carte.A(p) == Sol {
			return p
		}
	}
}

// nombreDePieges reproduit « répéter n := Random(2)+1 jusqu'à Random(3) ≠ 0 ».
func nombreDePieges(g *hasard.Generateur) int {
	for {
		nb := g.Intn(2) + 1
		if g.Intn(3) != 0 {
			return nb
		}
	}
}

func (n *Niveau) poserPlusieurs(g *hasard.Generateur, nb int, t Case) {
	for i := 0; i < nb; i++ {
		n.Carte.Poser(n.PositionLibre(g, nil), t)
	}
}

// creuserGrandeSalle reproduit la grande salle de 0x3B34 : un rectangle entièrement ouvert,
// dont le pourtour garde les passages du labyrinthe et dont les piliers deviennent renforcés.
func (n *Niveau) creuserGrandeSalle(g *hasard.Generateur) {
	w := g.Intn(16-n.Numero)*2 + 8
	h := g.Intn((19-n.Numero)/3)*2 + 4
	x0 := g.Intn(38-w/2)*2 + 3
	y0 := g.Intn(9-h/2)*2 + 3
	c := &n.Carte
	for k := 1; k <= w/2-1; k++ {
		c.Poser(Position{y0, x0 + 2*k}, PilierBas)
		c.Poser(Position{y0 + 1, x0 + 2*k}, Sol)
		c.Poser(Position{y0 + h, x0 + 2*k}, PilierHaut)
	}
	for k := 1; k <= h/2-1; k++ {
		c.Poser(Position{y0 + 2*k, x0}, PilierDroit)
		c.Poser(Position{y0 + 2*k, x0 + 1}, Sol)
		c.Poser(Position{y0 + 2*k, x0 + w}, PilierGauche)
	}
	for i := 1; i <= w/2-1; i++ {
		for j := 1; j <= h/2-1; j++ {
			c.Poser(Position{y0 + 2*j, x0 + 2*i}, Sol)
			c.Poser(Position{y0 + 2*j + 1, x0 + 2*i}, Sol)
			c.Poser(Position{y0 + 2*j, x0 + 2*i + 1}, Sol)
		}
	}
}

// PositionLibre reproduit 0x2363 : y = 2..22, x = 2..78, recommencer tant que la case n'est
// pas du sol libre ou qu'elle est occupée. Comme l'original, elle peut tomber dans un couloir
// ou un pilier évidé, pas seulement dans une salle.
func (n *Niveau) PositionLibre(g *hasard.Generateur, occupee Occupation) Position {
	for {
		p := Position{Y: g.Intn(21) + 2}
		p.X = g.Intn(77) + 2
		if n.Carte.A(p) == Sol && (occupee == nil || !occupee(p)) {
			return p
		}
	}
}
